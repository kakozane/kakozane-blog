package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/kakozane/kakozane-blog/api/internal/model"
	"github.com/kakozane/kakozane-blog/api/internal/repository"
	"github.com/kakozane/kakozane-blog/api/internal/service"
)

func TestRequirePermission(t *testing.T) {
	gin.SetMode(gin.TestMode)
	auth := NewAuthHandler(nil, nil)

	tests := []struct {
		name       string
		hasUser    bool
		user       repository.User
		required   []string
		wantStatus int
	}{
		{
			name:       "missing user returns 401",
			hasUser:    false,
			required:   []string{model.PermMenuPosts},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:    "super admin bypasses check",
			hasUser: true,
			user: repository.User{
				ID:           1,
				IsSuperAdmin: true,
			},
			required:   []string{model.PermMenuRoles},
			wantStatus: http.StatusOK,
		},
		{
			name:    "matching permission succeeds",
			hasUser: true,
			user: repository.User{
				ID:          2,
				Permissions: []string{model.PermMenuPosts, model.PermMenuMedia},
			},
			required:   []string{model.PermMenuPosts, model.PermMenuTrash},
			wantStatus: http.StatusOK,
		},
		{
			name:    "missing permission returns 403",
			hasUser: true,
			user: repository.User{
				ID:          3,
				Permissions: []string{model.PermMenuPosts},
			},
			required:   []string{model.PermMenuUsers},
			wantStatus: http.StatusForbidden,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := gin.New()
			r.GET("/test", func(c *gin.Context) {
				if tc.hasUser {
					c.Set("adminUser", tc.user)
				}
				c.Next()
			}, auth.RequirePermission(tc.required...), func(c *gin.Context) {
				c.Status(http.StatusOK)
			})
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/test", nil))
			if w.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", w.Code, tc.wantStatus)
			}
		})
	}
}

func TestRequireMonitorLogPermission(t *testing.T) {
	gin.SetMode(gin.TestMode)
	auth := NewAuthHandler(nil, nil)

	run := func(user repository.User, query string) int {
		r := gin.New()
		r.GET("/logs", func(c *gin.Context) {
			c.Set("adminUser", user)
			c.Next()
		}, auth.RequireMonitorLogPermission(), func(c *gin.Context) {
			c.Status(http.StatusOK)
		})
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/logs"+query, nil))
		return w.Code
	}

	loginOnly := repository.User{ID: 2, Permissions: []string{model.PermMenuMonitorLoginLogs}}
	if got := run(loginOnly, "?kind=login"); got != http.StatusOK {
		t.Fatalf("login log allowed status=%d", got)
	}
	if got := run(loginOnly, "?kind=operation"); got != http.StatusForbidden {
		t.Fatalf("operation log forbidden status=%d", got)
	}
	if got := run(loginOnly, "?kind=invalid"); got != http.StatusOK {
		t.Fatalf("invalid kind should fall through to handler when user has a log permission, got %d", got)
	}

	noLogs := repository.User{ID: 3, Permissions: []string{model.PermMenuPosts}}
	if got := run(noLogs, "?kind=invalid"); got != http.StatusForbidden {
		t.Fatalf("user with zero log permissions should get 403, got %d", got)
	}

	super := repository.User{ID: 1, IsSuperAdmin: true}
	if got := run(super, "?kind=request"); got != http.StatusOK {
		t.Fatalf("super admin status=%d", got)
	}
}

func TestProfileScopeIsolation(t *testing.T) {
	user := repository.User{
		ID:           7,
		Username:     "editor",
		DisplayName:  "编辑",
		RoleID:       2,
		RoleCode:     "editor",
		RoleName:     "内容编辑",
		IsSuperAdmin: false,
		Permissions:  []string{model.PermMenuPosts},
	}

	front := profile(user, service.ScopeFront)
	if _, hasPerms := front["permissions"]; hasPerms {
		t.Fatal("front profile must not expose admin permissions")
	}
	if _, hasRole := front["role"]; hasRole {
		t.Fatal("front profile must not expose admin role")
	}

	admin := profile(user, service.ScopeAdmin)
	if admin["role"] != "editor" || admin["roleName"] != "内容编辑" {
		t.Fatalf("unexpected admin profile role fields: %+v", admin)
	}
	perms, ok := admin["permissions"].([]string)
	if !ok || len(perms) != 1 || perms[0] != model.PermMenuPosts {
		t.Fatalf("unexpected admin permissions: %+v", admin["permissions"])
	}
}
