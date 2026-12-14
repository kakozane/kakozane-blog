package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/kakozane/kakozane-blog/api/internal/model"
)

var (
	ErrSystemRoleImmutable = errors.New("system role cannot be modified or deleted")
	ErrRoleInUse           = errors.New("role is assigned to users")
)

type RoleRepository struct {
	db *sql.DB
}

func NewRoleRepository(db *sql.DB) *RoleRepository {
	return &RoleRepository{db: db}
}

func (r *RoleRepository) List(ctx context.Context) ([]model.Role, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id, code, name, description, can_access_admin, is_system, created_at, updated_at FROM roles ORDER BY id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	roles := []model.Role{}
	index := map[int64]int{}
	var superID, readerID int64
	for rows.Next() {
		var item model.Role
		if err := rows.Scan(&item.ID, &item.Code, &item.Name, &item.Description, &item.CanAccessAdmin, &item.IsSystem, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		item.Permissions = []string{}
		index[item.ID] = len(roles)
		if item.Code == model.RoleSuperAdmin {
			superID = item.ID
		} else if item.Code == model.RoleReader {
			readerID = item.ID
		}
		roles = append(roles, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	permRows, err := r.db.QueryContext(ctx, "SELECT role_id, permission FROM role_permissions ORDER BY permission ASC")
	if err != nil {
		return nil, err
	}
	defer permRows.Close()
	for permRows.Next() {
		var roleID int64
		var perm string
		if err := permRows.Scan(&roleID, &perm); err != nil {
			return nil, err
		}
		if idx, ok := index[roleID]; ok {
			roles[idx].Permissions = append(roles[idx].Permissions, perm)
		}
	}
	if err := permRows.Err(); err != nil {
		return nil, err
	}

	countRows, err := r.db.QueryContext(ctx, "SELECT COALESCE(role_id, 0), role, COUNT(*) FROM users GROUP BY COALESCE(role_id, 0), role")
	if err != nil {
		return nil, err
	}
	defer countRows.Close()
	for countRows.Next() {
		var roleID, count int64
		var legacyRole string
		if err := countRows.Scan(&roleID, &legacyRole, &count); err != nil {
			return nil, err
		}
		if roleID == 0 {
			if legacyRole == "admin" {
				roleID = superID
			} else {
				roleID = readerID
			}
		}
		if idx, ok := index[roleID]; ok {
			roles[idx].UserCount += count
		}
	}
	if err := countRows.Err(); err != nil {
		return nil, err
	}

	for i := range roles {
		if roles[i].Code == model.RoleSuperAdmin {
			roles[i].Permissions = model.AllPermissions()
		}
	}
	return roles, nil
}

func (r *RoleRepository) ByID(ctx context.Context, id int64) (model.Role, error) {
	return r.findOne(ctx, "id = ?", id)
}

func (r *RoleRepository) ByCode(ctx context.Context, code string) (model.Role, error) {
	return r.findOne(ctx, "code = ?", code)
}

func (r *RoleRepository) findOne(ctx context.Context, where string, arg any) (model.Role, error) {
	var item model.Role
	err := r.db.QueryRowContext(ctx, "SELECT id, code, name, description, can_access_admin, is_system, created_at, updated_at FROM roles WHERE "+where, arg).
		Scan(&item.ID, &item.Code, &item.Name, &item.Description, &item.CanAccessAdmin, &item.IsSystem, &item.CreatedAt, &item.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Role{}, ErrNotFound
	}
	if err != nil {
		return model.Role{}, err
	}
	if item.Code == model.RoleSuperAdmin {
		item.Permissions = model.AllPermissions()
	} else {
		perms, err := loadRolePermissions(ctx, r.db, item.ID)
		if err != nil {
			return model.Role{}, err
		}
		item.Permissions = perms
	}
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM users WHERE role_id = ?", item.ID).Scan(&item.UserCount); err != nil {
		return model.Role{}, err
	}
	return item, nil
}

func (r *RoleRepository) Create(ctx context.Context, input model.RoleInput, permissions []string) (model.Role, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return model.Role{}, err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, "INSERT INTO roles (code, name, description, can_access_admin, is_system) VALUES (?, ?, ?, ?, 0)", input.Code, input.Name, input.Description, input.CanAccessAdmin)
	if err != nil {
		return model.Role{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return model.Role{}, err
	}
	if err := replaceRolePermissions(ctx, tx, id, permissions); err != nil {
		return model.Role{}, err
	}
	if err := tx.Commit(); err != nil {
		return model.Role{}, err
	}
	return r.ByID(ctx, id)
}

func (r *RoleRepository) Update(ctx context.Context, id int64, input model.RoleUpdate, permissions []string) (model.Role, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return model.Role{}, err
	}
	defer tx.Rollback()

	var code string
	var currentCanAccess, isSystem bool
	err = tx.QueryRowContext(ctx, "SELECT code, can_access_admin, is_system FROM roles WHERE id = ? FOR UPDATE", id).
		Scan(&code, &currentCanAccess, &isSystem)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Role{}, ErrNotFound
	}
	if err != nil {
		return model.Role{}, err
	}

	if code == model.RoleSuperAdmin {
		if !input.CanAccessAdmin || len(permissions) != len(model.AllPermissions()) {
			return model.Role{}, ErrSystemRoleImmutable
		}
		if _, err := tx.ExecContext(ctx, "UPDATE roles SET name = ?, description = ? WHERE id = ?", input.Name, input.Description, id); err != nil {
			return model.Role{}, err
		}
		if err := tx.Commit(); err != nil {
			return model.Role{}, err
		}
		return r.ByID(ctx, id)
	}

	if code == model.RoleReader {
		if input.CanAccessAdmin || len(permissions) > 0 {
			return model.Role{}, ErrSystemRoleImmutable
		}
		if _, err := tx.ExecContext(ctx, "UPDATE roles SET name = ?, description = ? WHERE id = ?", input.Name, input.Description, id); err != nil {
			return model.Role{}, err
		}
		if err := tx.Commit(); err != nil {
			return model.Role{}, err
		}
		return r.ByID(ctx, id)
	}

	if _, err := tx.ExecContext(ctx, "UPDATE roles SET name = ?, description = ?, can_access_admin = ? WHERE id = ?", input.Name, input.Description, input.CanAccessAdmin, id); err != nil {
		return model.Role{}, err
	}
	if err := replaceRolePermissions(ctx, tx, id, permissions); err != nil {
		return model.Role{}, err
	}
	if currentCanAccess != input.CanAccessAdmin {
		legacyRole := "reader"
		if input.CanAccessAdmin {
			legacyRole = "admin"
		}
		if _, err := tx.ExecContext(ctx, "UPDATE users SET role = ?, session_version = session_version + 1 WHERE role_id = ?", legacyRole, id); err != nil {
			return model.Role{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return model.Role{}, err
	}
	return r.ByID(ctx, id)
}

func (r *RoleRepository) Delete(ctx context.Context, id int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var isSystem bool
	err = tx.QueryRowContext(ctx, "SELECT is_system FROM roles WHERE id = ? FOR UPDATE", id).Scan(&isSystem)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if isSystem {
		return ErrSystemRoleImmutable
	}

	var inUse bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE role_id = ?)", id).Scan(&inUse); err != nil {
		return err
	}
	if inUse {
		return ErrRoleInUse
	}
	res, err := tx.ExecContext(ctx, "DELETE FROM roles WHERE id = ?", id)
	if err := affected(res, err); err != nil {
		return err
	}
	return tx.Commit()
}

func loadRolePermissions(ctx context.Context, db *sql.DB, roleID int64) ([]string, error) {
	rows, err := db.QueryContext(ctx, "SELECT permission FROM role_permissions WHERE role_id = ? ORDER BY permission ASC", roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	perms := []string{}
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		perms = append(perms, p)
	}
	return perms, rows.Err()
}

func replaceRolePermissions(ctx context.Context, tx *sql.Tx, roleID int64, permissions []string) error {
	if _, err := tx.ExecContext(ctx, "DELETE FROM role_permissions WHERE role_id = ?", roleID); err != nil {
		return err
	}
	for _, perm := range permissions {
		if _, err := tx.ExecContext(ctx, "INSERT INTO role_permissions (role_id, permission) VALUES (?, ?)", roleID, perm); err != nil {
			return err
		}
	}
	return nil
}
