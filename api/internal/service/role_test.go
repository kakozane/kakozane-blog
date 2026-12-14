package service

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/kakozane/kakozane-blog/api/internal/model"
)

func TestRoleServiceInputValidation(t *testing.T) {
	svc := NewRoleService(nil)

	if _, err := svc.Create(context.Background(), model.RoleInput{Code: "admin", Name: "保留", CanAccessAdmin: true}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for reserved code admin, got %v", err)
	}
	if _, err := svc.Create(context.Background(), model.RoleInput{Code: "Invalid-Code", Name: "非法", CanAccessAdmin: true}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for uppercase/hyphen code, got %v", err)
	}
	if _, err := svc.Create(context.Background(), model.RoleInput{Code: "ops", Name: "   ", CanAccessAdmin: true}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for empty name, got %v", err)
	}
	if _, err := svc.Create(context.Background(), model.RoleInput{
		Code:           "ops",
		Name:           "运营",
		CanAccessAdmin: true,
		Permissions:    []string{"menu:unknown"},
	}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for invalid permission, got %v", err)
	}
	if _, err := svc.Update(context.Background(), 0, model.RoleUpdate{Name: "运营"}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for id=0, got %v", err)
	}
	if err := svc.Delete(context.Background(), 0); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for delete id=0, got %v", err)
	}
}

func TestNormalizePermissions(t *testing.T) {
	perms, ok := normalizePermissions(false, []string{model.PermMenuPosts, model.PermMenuUsers})
	if !ok || len(perms) != 0 {
		t.Fatalf("expected empty permissions when admin access disabled, got %v (ok=%v)", perms, ok)
	}

	perms, ok = normalizePermissions(true, []string{model.PermMenuUsers, model.PermMenuPosts, model.PermMenuUsers, " "})
	if !ok {
		t.Fatal("expected valid permissions")
	}
	want := []string{model.PermMenuPosts, model.PermMenuUsers}
	if !reflect.DeepEqual(perms, want) {
		t.Fatalf("got %v, want %v", perms, want)
	}

	if _, ok := normalizePermissions(true, []string{"menu:not_exist"}); ok {
		t.Fatal("expected invalid permission to be rejected")
	}
}

func TestPermissionCatalogValidity(t *testing.T) {
	groups := model.PermissionCatalog()
	if len(groups) < 4 {
		t.Fatalf("expected at least 4 permission groups, got %d", len(groups))
	}
	all := model.AllPermissions()
	seen := map[string]bool{}
	for _, perm := range all {
		if seen[perm] {
			t.Fatalf("duplicate permission key %s", perm)
		}
		seen[perm] = true
		if !model.ValidPermission(perm) {
			t.Fatalf("permission %s reported invalid", perm)
		}
	}
}
