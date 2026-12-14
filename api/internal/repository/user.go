package repository

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/kakozane/kakozane-blog/api/internal/model"
	"github.com/redis/go-redis/v9"
)

var ErrLastAdmin = errors.New("cannot disable last admin")

type UserRepository struct {
	db    *sql.DB
	redis *redis.Client
}

func NewUserRepository(db *sql.DB, redisClient *redis.Client) *UserRepository {
	return &UserRepository{db: db, redis: redisClient}
}

func (r *UserRepository) RegistrationAttempts(ctx context.Context, ip string) (int64, error) {
	hash := sha256.Sum256([]byte(ip))
	key := "register:ip:" + hex.EncodeToString(hash[:])
	pipe := r.redis.TxPipeline()
	count := pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, time.Hour)
	if _, err := pipe.Exec(ctx); err != nil {
		return 0, err
	}
	return count.Val(), nil
}

func (r *UserRepository) List(ctx context.Context, page, pageSize int, query string) ([]model.User, int64, error) {
	where := " WHERE 1 = 1"
	args := []any{}
	if query != "" {
		where += " AND (username LIKE ? OR display_name LIKE ?)"
		value := "%" + query + "%"
		args = append(args, value, value)
	}
	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM users"+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT u.id, u.username, u.display_name, u.role, COALESCE(u.role_id, 0), COALESCE(r.code, ''), COALESCE(r.name, ''), u.status, u.created_at, u.updated_at
		FROM users u
		LEFT JOIN roles r ON r.id = u.role_id`+where+" ORDER BY u.id DESC LIMIT ? OFFSET ?", append(args, pageSize, (page-1)*pageSize)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := []model.User{}
	for rows.Next() {
		var item model.User
		if err := rows.Scan(&item.ID, &item.Username, &item.DisplayName, &item.Role, &item.RoleID, &item.RoleCode, &item.RoleName, &item.Status, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, 0, err
		}
		fillFallbackRole(&item)
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (r *UserRepository) ByID(ctx context.Context, id int64) (model.User, error) {
	var item model.User
	err := r.db.QueryRowContext(ctx, `
		SELECT u.id, u.username, u.display_name, u.role, COALESCE(u.role_id, 0), COALESCE(r.code, ''), COALESCE(r.name, ''), u.status, u.created_at, u.updated_at
		FROM users u
		LEFT JOIN roles r ON r.id = u.role_id
		WHERE u.id = ?`, id).
		Scan(&item.ID, &item.Username, &item.DisplayName, &item.Role, &item.RoleID, &item.RoleCode, &item.RoleName, &item.Status, &item.CreatedAt, &item.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return model.User{}, ErrNotFound
	}
	if err != nil {
		return model.User{}, err
	}
	fillFallbackRole(&item)
	return item, nil
}

func (r *UserRepository) Create(ctx context.Context, input model.UserInput, hash string) (model.User, error) {
	return r.create(ctx, input, hash, nil)
}

func (r *UserRepository) CreateRegistered(ctx context.Context, input model.UserInput, hash, email string) (model.User, error) {
	return r.create(ctx, input, hash, email)
}

func (r *UserRepository) create(ctx context.Context, input model.UserInput, hash string, email any) (model.User, error) {
	var roleID any
	if input.RoleID > 0 {
		roleID = input.RoleID
	} else {
		var resolved int64
		targetCode := model.RoleReader
		if input.Role == "admin" {
			targetCode = model.RoleSuperAdmin
		}
		if err := r.db.QueryRowContext(ctx, "SELECT id FROM roles WHERE code = ? LIMIT 1", targetCode).Scan(&resolved); err == nil {
			roleID = resolved
		} else if !errors.Is(err, sql.ErrNoRows) {
			return model.User{}, err
		}
	}
	result, err := r.db.ExecContext(ctx, "INSERT INTO users (username, display_name, password_hash, role, role_id, email, email_verified_at) VALUES (?, ?, ?, ?, ?, ?, IF(? IS NULL, NULL, CURRENT_TIMESTAMP))", input.Username, input.DisplayName, hash, input.Role, roleID, email, email)
	if err != nil {
		return model.User{}, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return model.User{}, err
	}
	return r.ByID(ctx, id)
}

func (r *UserRepository) Update(ctx context.Context, id int64, input model.UserUpdate, targetRoleCode string) (model.User, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return model.User{}, err
	}
	defer tx.Rollback()
	activeAdmins, err := lockActiveAdmins(ctx, tx)
	if err != nil {
		return model.User{}, err
	}
	if activeAdmins[id] && len(activeAdmins) == 1 && (targetRoleCode != model.RoleSuperAdmin || input.Status != "active") {
		return model.User{}, ErrLastAdmin
	}
	var currentRoleID int64
	var currentRole, currentStatus string
	if err := tx.QueryRowContext(ctx, "SELECT COALESCE(role_id, 0), role, status FROM users WHERE id = ? FOR UPDATE", id).Scan(&currentRoleID, &currentRole, &currentStatus); errors.Is(err, sql.ErrNoRows) {
		return model.User{}, ErrNotFound
	} else if err != nil {
		return model.User{}, err
	}
	bump := 0
	if currentRoleID != input.RoleID || currentRole != input.Role || currentStatus != input.Status {
		bump = 1
	}
	var roleID any
	if input.RoleID > 0 {
		roleID = input.RoleID
	}
	result, err := tx.ExecContext(ctx, "UPDATE users SET display_name = ?, role = ?, role_id = ?, status = ?, session_version = session_version + ? WHERE id = ?", input.DisplayName, input.Role, roleID, input.Status, bump, id)
	if err := affected(result, err); err != nil {
		return model.User{}, err
	}
	if err := tx.Commit(); err != nil {
		return model.User{}, err
	}
	return r.ByID(ctx, id)
}

func (r *UserRepository) UpdateProfile(ctx context.Context, id int64, displayName string) (model.User, error) {
	result, err := r.db.ExecContext(ctx, "UPDATE users SET display_name = ? WHERE id = ?", strings.TrimSpace(displayName), id)
	if err := affected(result, err); err != nil {
		return model.User{}, err
	}
	return r.ByID(ctx, id)
}

func (r *UserRepository) PasswordHash(ctx context.Context, id int64) (string, error) {
	var hash string
	err := r.db.QueryRowContext(ctx, "SELECT password_hash FROM users WHERE id = ?", id).Scan(&hash)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return hash, err
}

func (r *UserRepository) SetPassword(ctx context.Context, id int64, hash string) error {
	result, err := r.db.ExecContext(ctx, "UPDATE users SET password_hash = ?, session_version = session_version + 1 WHERE id = ?", hash, id)
	return affected(result, err)
}

func (r *UserRepository) Delete(ctx context.Context, id int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	activeAdmins, err := lockActiveAdmins(ctx, tx)
	if err != nil {
		return err
	}
	var exists int64
	if err := tx.QueryRowContext(ctx, "SELECT id FROM users WHERE id = ? FOR UPDATE", id).Scan(&exists); errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	} else if err != nil {
		return err
	}
	if activeAdmins[id] && len(activeAdmins) == 1 {
		return ErrLastAdmin
	}
	result, err := tx.ExecContext(ctx, "DELETE FROM users WHERE id = ?", id)
	if err := affected(result, err); err != nil {
		return err
	}
	return tx.Commit()
}

func lockActiveAdmins(ctx context.Context, tx *sql.Tx) (map[int64]bool, error) {
	// 锁定所有活跃的超级管理员，防止并发操作误禁用或删除最后一个超级管理员。
	rows, err := tx.QueryContext(ctx, `
		SELECT u.id
		FROM users u
		LEFT JOIN roles r ON r.id = u.role_id
		WHERE u.status = 'active' AND (r.code = 'super_admin' OR (u.role_id IS NULL AND u.role = 'admin'))
		FOR UPDATE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := map[int64]bool{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids[id] = true
	}
	return ids, rows.Err()
}

func fillFallbackRole(item *model.User) {
	if item.RoleCode != "" {
		return
	}
	if item.Role == "admin" {
		item.RoleCode = model.RoleSuperAdmin
		item.RoleName = "超级管理员"
		return
	}
	item.RoleCode = model.RoleReader
	item.RoleName = "普通读者"
}
