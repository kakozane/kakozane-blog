package repository

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/kakozane/kakozane-blog/api/internal/model"
	"github.com/redis/go-redis/v9"
)

const visitorCardQueueKey = "queue:visitor_cards"

type VisitorCardFileRecord struct {
	UserID       int64
	Username     string
	DisplayName  string
	Status       string
	PNGPath      string
	PDFPath      string
	ErrorMessage string
}

type VisitorCardRepository struct {
	db        *sql.DB
	redis     *redis.Client
	mediaDir  string
	cardsDir  string
}

func NewVisitorCardRepository(db *sql.DB, redisClient *redis.Client, mediaDir string) (*VisitorCardRepository, error) {
	cardsDir := filepath.Join(mediaDir, "visitor-cards")
	if err := os.MkdirAll(cardsDir, 0755); err != nil {
		return nil, err
	}
	return &VisitorCardRepository{
		db:       db,
		redis:    redisClient,
		mediaDir: mediaDir,
		cardsDir: cardsDir,
	}, nil
}

func (r *VisitorCardRepository) GetTemplate(ctx context.Context) (model.VisitorCardTemplate, error) {
	var item model.VisitorCardTemplate
	err := r.db.QueryRowContext(ctx, `
		SELECT id, title_template, message, signature, theme, watermark_text, background_url, version, updated_at
		FROM visitor_card_templates
		WHERE id = 1`).
		Scan(&item.ID, &item.TitleTemplate, &item.Message, &item.Signature, &item.Theme, &item.WatermarkText, &item.BackgroundURL, &item.Version, &item.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return model.VisitorCardTemplate{}, ErrNotFound
	}
	return item, err
}

func (r *VisitorCardRepository) SaveTemplate(ctx context.Context, input model.VisitorCardTemplateInput, updatedBy int64) (model.VisitorCardTemplate, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE visitor_card_templates
		SET title_template = ?, message = ?, signature = ?, theme = ?, watermark_text = ?, background_url = ?, version = version + 1, updated_by = ?
		WHERE id = 1`,
		input.TitleTemplate, input.Message, input.Signature, input.Theme, input.WatermarkText, input.BackgroundURL, updatedBy)
	if err := affected(res, err); err != nil {
		return model.VisitorCardTemplate{}, err
	}
	return r.GetTemplate(ctx)
}

func (r *VisitorCardRepository) ListUsersWithCards(ctx context.Context, page, pageSize int, query string) ([]model.VisitorCard, int64, error) {
	where := " WHERE 1 = 1"
	args := []any{}
	if query != "" {
		where += " AND (u.username LIKE ? OR u.display_name LIKE ?)"
		like := "%" + query + "%"
		args = append(args, like, like)
	}
	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM users u"+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT COALESCE(vc.id, 0), u.id, u.username, u.display_name,
		       COALESCE(vc.template_version, 0), COALESCE(vc.card_no, ''),
		       COALESCE(vc.display_name_snapshot, ''), COALESCE(vc.status, 'unissued'),
		       COALESCE(vc.png_path, ''), COALESCE(vc.pdf_path, ''),
		       COALESCE(vc.error_message, ''), vc.generated_at, vc.updated_at
		FROM users u
		LEFT JOIN visitor_cards vc ON vc.user_id = u.id`+where+`
		ORDER BY u.id DESC
		LIMIT ? OFFSET ?`, append(args, pageSize, (page-1)*pageSize)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []model.VisitorCard{}
	for rows.Next() {
		var item model.VisitorCard
		var pngPath, pdfPath string
		var genAt, updAt sql.NullTime
		if err := rows.Scan(
			&item.ID, &item.UserID, &item.Username, &item.DisplayName,
			&item.TemplateVersion, &item.CardNo,
			&item.DisplayNameSnapshot, &item.Status,
			&pngPath, &pdfPath, &item.ErrorMessage, &genAt, &updAt,
		); err != nil {
			return nil, 0, err
		}
		item.HasPNG = pngPath != ""
		item.HasPDF = pdfPath != ""
		if genAt.Valid {
			t := genAt.Time
			item.GeneratedAt = &t
		}
		if updAt.Valid {
			t := updAt.Time
			item.UpdatedAt = &t
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (r *VisitorCardRepository) ByUserID(ctx context.Context, userID int64) (model.VisitorCard, error) {
	var item model.VisitorCard
	var pngPath, pdfPath string
	var genAt, updAt sql.NullTime
	err := r.db.QueryRowContext(ctx, `
		SELECT vc.id, vc.user_id, u.username, u.display_name,
		       vc.template_version, vc.card_no, vc.display_name_snapshot,
		       vc.status, vc.png_path, vc.pdf_path, vc.error_message,
		       vc.generated_at, vc.updated_at
		FROM visitor_cards vc
		JOIN users u ON u.id = vc.user_id
		WHERE vc.user_id = ?`, userID).
		Scan(
			&item.ID, &item.UserID, &item.Username, &item.DisplayName,
			&item.TemplateVersion, &item.CardNo, &item.DisplayNameSnapshot,
			&item.Status, &pngPath, &pdfPath, &item.ErrorMessage,
			&genAt, &updAt,
		)
	if errors.Is(err, sql.ErrNoRows) {
		return model.VisitorCard{}, ErrNotFound
	}
	if err != nil {
		return model.VisitorCard{}, err
	}
	item.HasPNG = pngPath != ""
	item.HasPDF = pdfPath != ""
	if genAt.Valid {
		t := genAt.Time
		item.GeneratedAt = &t
	}
	if updAt.Valid {
		t := updAt.Time
		item.UpdatedAt = &t
	}
	return item, nil
}

func (r *VisitorCardRepository) FileRecordByUserID(ctx context.Context, userID int64) (VisitorCardFileRecord, error) {
	var rec VisitorCardFileRecord
	err := r.db.QueryRowContext(ctx, `
		SELECT vc.user_id, u.username, u.display_name, vc.status, vc.png_path, vc.pdf_path, vc.error_message
		FROM visitor_cards vc
		JOIN users u ON u.id = vc.user_id
		WHERE vc.user_id = ?`, userID).
		Scan(&rec.UserID, &rec.Username, &rec.DisplayName, &rec.Status, &rec.PNGPath, &rec.PDFPath, &rec.ErrorMessage)
	if errors.Is(err, sql.ErrNoRows) {
		return VisitorCardFileRecord{}, ErrNotFound
	}
	return rec, err
}

func (r *VisitorCardRepository) MarkPending(ctx context.Context, userID int64, displayName string, templateVersion int) (string, error) {
	cardNo := fmt.Sprintf("WIN-%06d", userID)
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO visitor_cards (user_id, template_version, card_no, display_name_snapshot, status, error_message)
		VALUES (?, ?, ?, ?, 'pending', '')
		ON DUPLICATE KEY UPDATE
			template_version = VALUES(template_version),
			display_name_snapshot = VALUES(display_name_snapshot),
			status = 'pending',
			error_message = ''`,
		userID, templateVersion, cardNo, displayName)
	return cardNo, err
}

func (r *VisitorCardRepository) MarkDone(ctx context.Context, userID int64, templateVersion int, displayName, pngName, pdfName string) error {
	var oldPNG, oldPDF string
	_ = r.db.QueryRowContext(ctx, "SELECT png_path, pdf_path FROM visitor_cards WHERE user_id = ?", userID).Scan(&oldPNG, &oldPDF)

	res, err := r.db.ExecContext(ctx, `
		UPDATE visitor_cards
		SET template_version = ?, display_name_snapshot = ?, status = 'done',
		    png_path = ?, pdf_path = ?, error_message = '', generated_at = CURRENT_TIMESTAMP
		WHERE user_id = ?`,
		templateVersion, displayName, pngName, pdfName, userID)
	if err := affected(res, err); err != nil {
		return err
	}
	if oldPNG != "" && oldPNG != pngName {
		r.removeCardFile(oldPNG)
	}
	if oldPDF != "" && oldPDF != pdfName {
		r.removeCardFile(oldPDF)
	}
	return nil
}

func (r *VisitorCardRepository) MarkFailed(ctx context.Context, userID int64, errMsg string) error {
	runes := []rune(strings.TrimSpace(errMsg))
	if len(runes) > 250 {
		errMsg = string(runes[:250])
	}
	_, err := r.db.ExecContext(ctx, `
		UPDATE visitor_cards SET status = 'failed', error_message = ? WHERE user_id = ?`,
		errMsg, userID)
	return err
}

func (r *VisitorCardRepository) PendingUserIDs(ctx context.Context) ([]int64, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT user_id FROM visitor_cards WHERE status = 'pending' ORDER BY id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (r *VisitorCardRepository) ActiveUserIDs(ctx context.Context) ([]int64, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id FROM users WHERE status = 'active' ORDER BY id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (r *VisitorCardRepository) EnqueueJob(ctx context.Context, userID int64) error {
	if r.redis == nil {
		return errors.New("redis unavailable")
	}
	return r.redis.LPush(ctx, visitorCardQueueKey, userID).Err()
}

func (r *VisitorCardRepository) PopJob(ctx context.Context, timeout time.Duration) (int64, error) {
	if r.redis == nil {
		return 0, redis.Nil
	}
	result, err := r.redis.BRPop(ctx, timeout, visitorCardQueueKey).Result()
	if err != nil {
		return 0, err
	}
	if len(result) < 2 {
		return 0, redis.Nil
	}
	var userID int64
	_, err = fmt.Sscanf(result[1], "%d", &userID)
	if err != nil {
		return 0, err
	}
	return userID, nil
}

func (r *VisitorCardRepository) SaveCardFiles(userID int64, version int, pngBytes, pdfBytes []byte) (string, string, error) {
	token := make([]byte, 6)
	if _, err := rand.Read(token); err != nil {
		return "", "", err
	}
	suffix := hex.EncodeToString(token)
	pngName := fmt.Sprintf("card_%d_v%d_%s.png", userID, version, suffix)
	pdfName := fmt.Sprintf("card_%d_v%d_%s.pdf", userID, version, suffix)

	if err := os.WriteFile(filepath.Join(r.cardsDir, pngName), pngBytes, 0644); err != nil {
		return "", "", err
	}
	if err := os.WriteFile(filepath.Join(r.cardsDir, pdfName), pdfBytes, 0644); err != nil {
		_ = os.Remove(filepath.Join(r.cardsDir, pngName))
		return "", "", err
	}
	return pngName, pdfName, nil
}

func (r *VisitorCardRepository) CardFilePath(filename string) (string, error) {
	if filename == "" || filepath.Base(filename) != filename {
		return "", ErrNotFound
	}
	return filepath.Join(r.cardsDir, filename), nil
}

func (r *VisitorCardRepository) ReadUploadAsDataURI(uploadURL string) (string, error) {
	if !strings.HasPrefix(uploadURL, "/uploads/") {
		return "", nil
	}
	name := strings.TrimPrefix(uploadURL, "/uploads/")
	if name == "" || filepath.Base(name) != name {
		return "", errors.New("invalid upload filename")
	}
	data, err := os.ReadFile(filepath.Join(r.mediaDir, name))
	if err != nil {
		return "", err
	}
	mime := "image/png"
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".jpeg":
		mime = "image/jpeg"
	case ".webp":
		mime = "image/webp"
	case ".gif":
		mime = "image/gif"
	}
	return fmt.Sprintf("data:%s;base64,%s", mime, base64.StdEncoding.EncodeToString(data)), nil
}

func (r *VisitorCardRepository) removeCardFile(filename string) {
	if filename == "" || filepath.Base(filename) != filename {
		return
	}
	if err := os.Remove(filepath.Join(r.cardsDir, filename)); err != nil && !errors.Is(err, os.ErrNotExist) {
		slog.Warn("remove superseded visitor card file", "filename", filename, "error", err)
	}
}
