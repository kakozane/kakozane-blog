package handler

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/kakozane/kakozane-blog/api/internal/model"
	"github.com/kakozane/kakozane-blog/api/internal/password"
	"github.com/kakozane/kakozane-blog/api/internal/repository"
	"github.com/kakozane/kakozane-blog/api/internal/service"
	"github.com/kakozane/kakozane-blog/api/migrations"
	"github.com/redis/go-redis/v9"
)

func TestRBACIntegration(t *testing.T) {
	dsn := os.Getenv("BLOG_MONITOR_TEST_DSN")
	address := os.Getenv("BLOG_TEST_REDIS")
	if dsn == "" || address == "" {
		t.Skip("set BLOG_MONITOR_TEST_DSN and BLOG_TEST_REDIS to run RBAC integration test")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	client := redis.NewClient(&redis.Options{Addr: address, DB: 3})
	defer client.Close()

	ctx := context.Background()
	if err := migrations.Apply(ctx, db); err != nil {
		t.Fatal(err)
	}

	hash, err := password.Hash("rbac-test-password")
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`INSERT INTO users (username, display_name, password_hash, role, role_id)
		VALUES ('rbac_super', 'Super', ?, 'admin', (SELECT id FROM roles WHERE code='super_admin' LIMIT 1))
		ON DUPLICATE KEY UPDATE password_hash=VALUES(password_hash), role='admin', role_id=VALUES(role_id), status='active'`, hash)
	if err != nil {
		t.Fatal(err)
	}

	authRepo := repository.NewAuthRepository(db, client)
	userRepo := repository.NewUserRepository(db, client)
	roleRepo := repository.NewRoleRepository(db)
	authSvc := service.NewAuthService(authRepo)
	userSvc := service.NewUserService(userRepo, roleRepo, nil)
	roleSvc := service.NewRoleService(roleRepo)

	authHandler := NewAuthHandler(authSvc, nil)
	userHandler := NewUserHandler(userSvc)
	roleHandler := NewRoleHandler(roleSvc)

	r := gin.New()
	r.POST("/api/v1/admin/auth/login", authHandler.AdminLogin)
	r.GET("/api/v1/admin/auth/me", authHandler.AdminMe)
	admin := r.Group("/api/v1/admin", authHandler.RequireAdmin)
	admin.GET("/permissions", authHandler.RequirePermission(model.PermMenuRoles), roleHandler.Permissions)
	admin.GET("/roles", authHandler.RequirePermission(model.PermMenuRoles, model.PermMenuUsers), roleHandler.List)
	admin.POST("/roles", authHandler.RequirePermission(model.PermMenuRoles), roleHandler.Create)
	admin.PUT("/roles/:id", authHandler.RequirePermission(model.PermMenuRoles), roleHandler.Update)
	admin.DELETE("/roles/:id", authHandler.RequirePermission(model.PermMenuRoles), roleHandler.Delete)
	admin.GET("/users", authHandler.RequirePermission(model.PermMenuUsers, model.PermMenuVisitorCard), userHandler.List)
	admin.POST("/users", authHandler.RequirePermission(model.PermMenuUsers), userHandler.Create)
	admin.GET("/posts", authHandler.RequirePermission(model.PermMenuPosts, model.PermMenuTrash), func(c *gin.Context) { c.Status(200) })

	do := func(method, path string, body any, cookie *http.Cookie) *httptest.ResponseRecorder {
		var raw []byte
		if body != nil {
			raw, _ = json.Marshal(body)
		}
		req := httptest.NewRequest(method, "https://blog.test"+path, bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "https://blog.test")
		if cookie != nil {
			req.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}

	login := do("POST", "/api/v1/admin/auth/login", map[string]string{"username": "rbac_super", "password": "rbac-test-password"}, nil)
	if login.Code != 200 {
		t.Fatalf("super login failed: %d %s", login.Code, login.Body.String())
	}
	superCookie := login.Result().Cookies()[0]

	createRole := do("POST", "/api/v1/admin/roles", map[string]any{
		"code":           "card_ops",
		"name":           "访客专员",
		"description":    "仅访客卡片",
		"canAccessAdmin": true,
		"permissions":    []string{model.PermMenuVisitorCard},
	}, superCookie)
	if createRole.Code != 201 {
		t.Fatalf("create role failed: %d %s", createRole.Code, createRole.Body.String())
	}
	var created model.Role
	_ = json.Unmarshal(createRole.Body.Bytes(), &created)

	createUser := do("POST", "/api/v1/admin/users", map[string]any{
		"username":    "rbac_card_user",
		"displayName": "卡片专员",
		"password":    "card-user-password",
		"roleId":      created.ID,
	}, superCookie)
	if createUser.Code != 201 {
		t.Fatalf("create user with custom role failed: %d %s", createUser.Code, createUser.Body.String())
	}

	var createdUser model.User
	_ = json.Unmarshal(createUser.Body.Bytes(), &createdUser)
	t.Cleanup(func() {
		_, _ = db.Exec("DELETE FROM users WHERE id = ?", createdUser.ID)
		_, _ = db.Exec("DELETE FROM roles WHERE id = ?", created.ID)
	})

	opsLogin := do("POST", "/api/v1/admin/auth/login", map[string]string{"username": "rbac_card_user", "password": "card-user-password"}, nil)
	if opsLogin.Code != 200 {
		t.Fatalf("custom role login failed: %d %s", opsLogin.Code, opsLogin.Body.String())
	}
	opsCookie := opsLogin.Result().Cookies()[0]

	if w := do("GET", "/api/v1/admin/users", nil, opsCookie); w.Code != 200 {
		t.Fatalf("visitor card role should read users, got %d", w.Code)
	}
	if w := do("GET", "/api/v1/admin/posts", nil, opsCookie); w.Code != 403 {
		t.Fatalf("visitor card role should get 403 on posts, got %d", w.Code)
	}
	if w := do("GET", "/api/v1/admin/roles", nil, opsCookie); w.Code != 403 {
		t.Fatalf("visitor card role should get 403 on roles, got %d", w.Code)
	}
	if w := do("DELETE", "/api/v1/admin/roles/"+strconv.FormatInt(created.ID, 10), nil, superCookie); w.Code != 409 {
		t.Fatalf("deleting role with assigned users should return 409, got %d", w.Code)
	}
}
