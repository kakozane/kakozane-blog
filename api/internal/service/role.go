package service

import (
	"context"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/kakozane/kakozane-blog/api/internal/model"
	"github.com/kakozane/kakozane-blog/api/internal/repository"
)

var roleCodePattern = regexp.MustCompile(`^[a-z0-9_]{2,64}$`)

type RoleService struct {
	repo *repository.RoleRepository
}

func NewRoleService(repo *repository.RoleRepository) *RoleService {
	return &RoleService{repo: repo}
}

func (s *RoleService) PermissionCatalog() []model.PermissionGroup {
	return model.PermissionCatalog()
}

func (s *RoleService) List(ctx context.Context) ([]model.Role, error) {
	return s.repo.List(ctx)
}

func (s *RoleService) Create(ctx context.Context, input model.RoleInput) (model.Role, error) {
	input.Code = strings.ToLower(strings.TrimSpace(input.Code))
	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)
	if !roleCodePattern.MatchString(input.Code) || input.Code == "admin" || !validRoleName(input.Name) || utf8.RuneCountInString(input.Description) > 255 {
		return model.Role{}, ErrInvalidInput
	}
	perms, ok := normalizePermissions(input.CanAccessAdmin, input.Permissions)
	if !ok {
		return model.Role{}, ErrInvalidInput
	}
	role, err := s.repo.Create(ctx, input, perms)
	return role, contentWriteError(err)
}

func (s *RoleService) Update(ctx context.Context, id int64, input model.RoleUpdate) (model.Role, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)
	if id < 1 || !validRoleName(input.Name) || utf8.RuneCountInString(input.Description) > 255 {
		return model.Role{}, ErrInvalidInput
	}
	perms, ok := normalizePermissions(input.CanAccessAdmin, input.Permissions)
	if !ok {
		return model.Role{}, ErrInvalidInput
	}
	role, err := s.repo.Update(ctx, id, input, perms)
	return role, contentWriteError(err)
}

func (s *RoleService) Delete(ctx context.Context, id int64) error {
	if id < 1 {
		return ErrInvalidInput
	}
	return s.repo.Delete(ctx, id)
}

func validRoleName(name string) bool {
	count := utf8.RuneCountInString(name)
	return count >= 1 && count <= 64
}

func normalizePermissions(canAccessAdmin bool, input []string) ([]string, bool) {
	if !canAccessAdmin {
		return []string{}, true
	}
	seen := make(map[string]bool, len(input))
	out := make([]string, 0, len(input))
	for _, item := range input {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if !model.ValidPermission(item) {
			return nil, false
		}
		if !seen[item] {
			seen[item] = true
			out = append(out, item)
		}
	}
	sort.Strings(out)
	return out, true
}
