package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/kakozane/kakozane-blog/api/internal/model"
	"github.com/kakozane/kakozane-blog/api/internal/repository"
	"github.com/redis/go-redis/v9"
)

var (
	ErrRendererUnavailable = errors.New("renderer service unavailable")
	ErrRendererFailed      = errors.New("renderer failed")
	ErrCardNotReady        = errors.New("visitor card file not ready")

	chinaZone            = time.FixedZone("CST", 8*3600)
	safeFilenameSanitize = regexp.MustCompile(`[^a-zA-Z0-9_-]+`)
)

type VisitorCardFile struct {
	Path        string
	DownloadAs  string
	ContentType string
}

type VisitorCardService struct {
	repo        *repository.VisitorCardRepository
	userRepo    *repository.UserRepository
	rendererURL string
	httpClient  *http.Client
	now         func() time.Time
}

func NewVisitorCardService(repo *repository.VisitorCardRepository, userRepo *repository.UserRepository, rendererURL string) *VisitorCardService {
	return &VisitorCardService{
		repo:        repo,
		userRepo:    userRepo,
		rendererURL: strings.TrimRight(strings.TrimSpace(rendererURL), "/"),
		httpClient:  &http.Client{Timeout: 60 * time.Second},
		now:         time.Now,
	}
}

func (s *VisitorCardService) RendererConfigured() bool {
	return s.rendererURL != ""
}

func (s *VisitorCardService) ValidateTemplateInput(input model.VisitorCardTemplateInput) (model.VisitorCardTemplateInput, error) {
	cleaned := model.VisitorCardTemplateInput{
		TitleTemplate: strings.TrimSpace(input.TitleTemplate),
		Message:       strings.TrimSpace(input.Message),
		Signature:     strings.TrimSpace(input.Signature),
		Theme:         strings.ToLower(strings.TrimSpace(input.Theme)),
		WatermarkText: strings.TrimSpace(input.WatermarkText),
		BackgroundURL: strings.TrimSpace(input.BackgroundURL),
	}
	if cleaned.Theme == "" {
		cleaned.Theme = "night"
	}
	if cleaned.Theme != "night" && cleaned.Theme != "dawn" {
		return model.VisitorCardTemplateInput{}, ErrInvalidInput
	}
	titleLen := utf8.RuneCountInString(cleaned.TitleTemplate)
	if titleLen == 0 || titleLen > 80 || !strings.Contains(cleaned.TitleTemplate, "{{name}}") {
		return model.VisitorCardTemplateInput{}, ErrInvalidInput
	}
	if cleaned.Message == "" || utf8.RuneCountInString(cleaned.Message) > 400 {
		return model.VisitorCardTemplateInput{}, ErrInvalidInput
	}
	if cleaned.Signature == "" || utf8.RuneCountInString(cleaned.Signature) > 64 {
		return model.VisitorCardTemplateInput{}, ErrInvalidInput
	}
	if utf8.RuneCountInString(cleaned.WatermarkText) > 80 {
		return model.VisitorCardTemplateInput{}, ErrInvalidInput
	}
	if cleaned.BackgroundURL != "" {
		if len(cleaned.BackgroundURL) > 255 || !strings.HasPrefix(cleaned.BackgroundURL, "/uploads/") {
			return model.VisitorCardTemplateInput{}, ErrInvalidInput
		}
		rest := strings.TrimPrefix(cleaned.BackgroundURL, "/uploads/")
		if rest == "" || rest == "." || rest == ".." || strings.ContainsAny(rest, "/\\?#") {
			return model.VisitorCardTemplateInput{}, ErrInvalidInput
		}
	}
	return cleaned, nil
}

func (s *VisitorCardService) GetTemplate(ctx context.Context) (model.VisitorCardTemplate, error) {
	return s.repo.GetTemplate(ctx)
}

func (s *VisitorCardService) SaveTemplate(ctx context.Context, input model.VisitorCardTemplateInput, updatedBy int64) (model.VisitorCardTemplate, error) {
	cleaned, err := s.ValidateTemplateInput(input)
	if err != nil {
		return model.VisitorCardTemplate{}, err
	}
	if cleaned.BackgroundURL != "" {
		if _, err := s.repo.ReadUploadAsDataURI(cleaned.BackgroundURL); err != nil {
			return model.VisitorCardTemplate{}, ErrInvalidInput
		}
	}
	return s.repo.SaveTemplate(ctx, cleaned, updatedBy)
}

func (s *VisitorCardService) PreviewHTML(ctx context.Context, input model.VisitorCardProofInput) (string, error) {
	cleaned, err := s.ValidateTemplateInput(input.VisitorCardTemplateInput)
	if err != nil {
		return "", err
	}
	return s.buildHTML(cleaned, "WIN-PREVIEW", normalizeSampleName(input.SampleName), true)
}

func (s *VisitorCardService) RenderProof(ctx context.Context, input model.VisitorCardProofInput) (model.VisitorCardProofResult, error) {
	if s.rendererURL == "" {
		return model.VisitorCardProofResult{}, ErrRendererUnavailable
	}
	cleaned, err := s.ValidateTemplateInput(input.VisitorCardTemplateInput)
	if err != nil {
		return model.VisitorCardProofResult{}, err
	}
	html, err := s.buildHTML(cleaned, "WIN-PREVIEW", normalizeSampleName(input.SampleName), true)
	if err != nil {
		return model.VisitorCardProofResult{}, err
	}
	pngBytes, pdfBytes, costMs, err := s.callRenderer(ctx, html)
	if err != nil {
		return model.VisitorCardProofResult{}, err
	}
	return model.VisitorCardProofResult{
		PNGDataURL: encodeDataURI("image/png", pngBytes),
		PDFBase64:  base64.StdEncoding.EncodeToString(pdfBytes),
		CostMs:     costMs,
	}, nil
}

func (s *VisitorCardService) ListCards(ctx context.Context, page, pageSize int, query string) ([]model.VisitorCard, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 20
	}
	return s.repo.ListUsersWithCards(ctx, page, pageSize, strings.TrimSpace(query))
}

func (s *VisitorCardService) GetByUserID(ctx context.Context, userID int64) (model.VisitorCard, error) {
	if userID < 1 {
		return model.VisitorCard{}, ErrInvalidInput
	}
	return s.repo.ByUserID(ctx, userID)
}

func (s *VisitorCardService) EnqueueUser(ctx context.Context, userID int64) (model.VisitorCard, error) {
	if userID < 1 {
		return model.VisitorCard{}, ErrInvalidInput
	}
	user, err := s.userRepo.ByID(ctx, userID)
	if err != nil {
		return model.VisitorCard{}, err
	}
	if user.Status != "active" {
		return model.VisitorCard{}, ErrInvalidInput
	}
	tpl, err := s.repo.GetTemplate(ctx)
	if err != nil {
		return model.VisitorCard{}, err
	}
	displayName := resolvedCardName(user)
	if _, err := s.repo.MarkPending(ctx, user.ID, displayName, tpl.Version); err != nil {
		return model.VisitorCard{}, err
	}
	if err := s.repo.EnqueueJob(ctx, user.ID); err != nil {
		_ = s.repo.MarkFailed(ctx, user.ID, "任务入队失败")
		return model.VisitorCard{}, err
	}
	return s.repo.ByUserID(ctx, user.ID)
}

func (s *VisitorCardService) EnqueueUserBestEffort(ctx context.Context, userID int64) {
	if s == nil {
		return
	}
	if _, err := s.EnqueueUser(ctx, userID); err != nil {
		slog.Warn("enqueue visitor card best-effort failed", "userId", userID, "error", err)
	}
}

func (s *VisitorCardService) RefreshExistingBestEffort(ctx context.Context, userID int64) {
	if s == nil {
		return
	}
	if _, err := s.repo.ByUserID(ctx, userID); err != nil {
		return
	}
	s.EnqueueUserBestEffort(ctx, userID)
}

func (s *VisitorCardService) EnqueueAllActive(ctx context.Context) (int, error) {
	ids, err := s.repo.ActiveUserIDs(ctx)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, id := range ids {
		if _, err := s.EnqueueUser(ctx, id); err != nil {
			if count == 0 {
				return 0, err
			}
			slog.Warn("enqueue visitor card in batch failed", "userId", id, "error", err)
			continue
		}
		count++
	}
	return count, nil
}

func (s *VisitorCardService) ReadCardFile(ctx context.Context, userID int64, format string) (VisitorCardFile, error) {
	format = strings.ToLower(strings.TrimSpace(format))
	if format != "png" && format != "pdf" {
		return VisitorCardFile{}, ErrInvalidInput
	}
	rec, err := s.repo.FileRecordByUserID(ctx, userID)
	if err != nil {
		return VisitorCardFile{}, err
	}
	var filename, contentType string
	if format == "png" {
		filename = rec.PNGPath
		contentType = "image/png"
	} else {
		filename = rec.PDFPath
		contentType = "application/pdf"
	}
	if filename == "" {
		return VisitorCardFile{}, ErrCardNotReady
	}
	fullPath, err := s.repo.CardFilePath(filename)
	if err != nil {
		return VisitorCardFile{}, err
	}
	if _, err := os.Stat(fullPath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return VisitorCardFile{}, ErrCardNotReady
		}
		return VisitorCardFile{}, err
	}
	slug := safeFilenameSanitize.ReplaceAllString(rec.Username, "-")
	slug = strings.Trim(slug, "-")
	if slug == "" {
		slug = fmt.Sprintf("user-%d", rec.UserID)
	}
	return VisitorCardFile{
		Path:        fullPath,
		DownloadAs:  fmt.Sprintf("winter-visitor-card-%s.%s", slug, format),
		ContentType: contentType,
	}, nil
}

func (s *VisitorCardService) ProcessUserCard(ctx context.Context, userID int64) error {
	user, err := s.userRepo.ByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil
		}
		return err
	}
	if user.Status != "active" {
		return nil
	}
	displayName := resolvedCardName(user)
	tpl, err := s.repo.GetTemplate(ctx)
	if err != nil {
		_ = s.repo.MarkFailed(ctx, userID, "读取模板配置失败")
		return err
	}
	cardNo := fmt.Sprintf("WIN-%06d", user.ID)
	tplInput := model.VisitorCardTemplateInput{
		TitleTemplate: tpl.TitleTemplate,
		Message:       tpl.Message,
		Signature:     tpl.Signature,
		Theme:         tpl.Theme,
		WatermarkText: tpl.WatermarkText,
		BackgroundURL: tpl.BackgroundURL,
	}
	html, err := s.buildHTML(tplInput, cardNo, displayName, true)
	if err != nil {
		_ = s.repo.MarkFailed(ctx, userID, "背景图片或模板渲染准备失败")
		return err
	}
	pngBytes, pdfBytes, _, err := s.callRenderer(ctx, html)
	if err != nil {
		msg := "Node 渲染服务暂不可用"
		if errors.Is(err, ErrRendererFailed) {
			msg = "Node 生成卡片失败"
		}
		_ = s.repo.MarkFailed(ctx, userID, msg)
		return err
	}
	pngName, pdfName, err := s.repo.SaveCardFiles(user.ID, tpl.Version, pngBytes, pdfBytes)
	if err != nil {
		_ = s.repo.MarkFailed(ctx, userID, "保存卡片文件失败")
		return err
	}
	return s.repo.MarkDone(ctx, user.ID, tpl.Version, displayName, pngName, pdfName)
}

func (s *VisitorCardService) StartWorkers(ctx context.Context, workers int) <-chan struct{} {
	if workers < 1 {
		workers = 1
	}
	if ids, err := s.repo.PendingUserIDs(ctx); err == nil {
		for _, id := range ids {
			if err := s.repo.EnqueueJob(ctx, id); err != nil {
				slog.Warn("re-enqueue pending visitor card failed", "userId", id, "error", err)
				break
			}
		}
	}

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(workerIndex int) {
			defer wg.Done()
			for {
				if ctx.Err() != nil {
					return
				}
				userID, err := s.repo.PopJob(ctx, 2*time.Second)
				if errors.Is(err, redis.Nil) {
					continue
				}
				if err != nil {
					if ctx.Err() != nil {
						return
					}
					slog.Warn("visitor card worker pop failed", "worker", workerIndex, "error", err)
					select {
					case <-ctx.Done():
						return
					case <-time.After(time.Second):
					}
					continue
				}
				jobCtx, cancel := context.WithTimeout(ctx, 75*time.Second)
				if err := s.ProcessUserCard(jobCtx, userID); err != nil {
					slog.Warn("visitor card job failed", "worker", workerIndex, "userId", userID, "error", err)
				}
				cancel()
			}
		}(i + 1)
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		wg.Wait()
	}()
	return done
}

func (s *VisitorCardService) buildHTML(tpl model.VisitorCardTemplateInput, cardNo, displayName string, inlineBackground bool) (string, error) {
	bgValue := ""
	if tpl.BackgroundURL != "" {
		if inlineBackground {
			uri, err := s.repo.ReadUploadAsDataURI(tpl.BackgroundURL)
			if err != nil {
				return "", err
			}
			bgValue = uri
		} else {
			bgValue = tpl.BackgroundURL
		}
	}
	return RenderVisitorCardHTML(VisitorCardRenderParams{
		CardNo:      cardNo,
		Name:        displayName,
		TitleTpl:    tpl.TitleTemplate,
		Message:     tpl.Message,
		Signature:   tpl.Signature,
		Date:        s.now().In(chinaZone).Format("2006.01.02"),
		Theme:       tpl.Theme,
		Watermark:   tpl.WatermarkText,
		Background:  bgValue,
		HasCustomBG: bgValue != "",
	})
}

func (s *VisitorCardService) callRenderer(ctx context.Context, html string) ([]byte, []byte, int, error) {
	if s.rendererURL == "" {
		return nil, nil, 0, ErrRendererUnavailable
	}
	payload, err := json.Marshal(struct {
		HTML              string `json:"html"`
		Width             int    `json:"width"`
		Height            int    `json:"height"`
		DeviceScaleFactor int    `json:"deviceScaleFactor"`
		NeedPNG           bool   `json:"needPng"`
		NeedPDF           bool   `json:"needPdf"`
	}{
		HTML:              html,
		Width:             1122,
		Height:            793,
		DeviceScaleFactor: 2,
		NeedPNG:           true,
		NeedPDF:           true,
	})
	if err != nil {
		return nil, nil, 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.rendererURL+"/render-card", bytes.NewReader(payload))
	if err != nil {
		return nil, nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, nil, 0, fmt.Errorf("%w: %v", ErrRendererUnavailable, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 24*1024*1024))
	if err != nil {
		return nil, nil, 0, fmt.Errorf("%w: %v", ErrRendererFailed, err)
	}
	var parsed struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			PNGBase64 string `json:"png_base64"`
			PDFBase64 string `json:"pdf_base64"`
			CostMs    int    `json:"cost_ms"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, nil, 0, fmt.Errorf("%w: invalid renderer json (%d)", ErrRendererFailed, resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK || parsed.Code != 0 {
		return nil, nil, 0, fmt.Errorf("%w: %s", ErrRendererFailed, parsed.Message)
	}
	pngBytes, err := base64.StdEncoding.DecodeString(parsed.Data.PNGBase64)
	if err != nil {
		return nil, nil, 0, fmt.Errorf("%w: decode png: %v", ErrRendererFailed, err)
	}
	pdfBytes, err := base64.StdEncoding.DecodeString(parsed.Data.PDFBase64)
	if err != nil {
		return nil, nil, 0, fmt.Errorf("%w: decode pdf: %v", ErrRendererFailed, err)
	}
	return pngBytes, pdfBytes, parsed.Data.CostMs, nil
}

func normalizeSampleName(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "冬日访客"
	}
	runes := []rune(trimmed)
	if len(runes) > 40 {
		return string(runes[:40])
	}
	return trimmed
}

func resolvedCardName(user model.User) string {
	name := strings.TrimSpace(user.DisplayName)
	if name != "" {
		return name
	}
	return user.Username
}
