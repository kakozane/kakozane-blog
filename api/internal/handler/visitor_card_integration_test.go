package handler

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kakozane/kakozane-blog/api/internal/model"
	"github.com/kakozane/kakozane-blog/api/internal/password"
	"github.com/kakozane/kakozane-blog/api/internal/repository"
	"github.com/kakozane/kakozane-blog/api/internal/service"
	"github.com/kakozane/kakozane-blog/api/migrations"
	"github.com/redis/go-redis/v9"
)

func TestVisitorCardEndToEndWorkerAndRBAC(t *testing.T) {
	dsn := os.Getenv("BLOG_MONITOR_TEST_DSN")
	address := os.Getenv("BLOG_TEST_REDIS")
	if dsn == "" || address == "" {
		t.Skip("set BLOG_MONITOR_TEST_DSN and BLOG_TEST_REDIS to run visitor card integration test")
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

	// Clean any stale jobs from earlier runs on DB 3 before starting workers
	_ = client.Del(ctx, "queue:visitor_cards").Err()

	hash, err := password.Hash("vc-test-password")
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`INSERT INTO users (username, display_name, password_hash, role, role_id)
		VALUES ('vc_super', '卡片管理员', ?, 'admin', (SELECT id FROM roles WHERE code='super_admin' LIMIT 1))
		ON DUPLICATE KEY UPDATE password_hash=VALUES(password_hash), role='admin', role_id=VALUES(role_id), status='active'`, hash)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`INSERT INTO users (username, display_name, password_hash, role, role_id)
		VALUES ('vc_reader', '冬雪访客', ?, 'reader', (SELECT id FROM roles WHERE code='reader' LIMIT 1))
		ON DUPLICATE KEY UPDATE display_name=VALUES(display_name), password_hash=VALUES(password_hash), role='reader', role_id=VALUES(role_id), status='active'`, hash)
	if err != nil {
		t.Fatal(err)
	}
	var readerID int64
	if err := db.QueryRow("SELECT id FROM users WHERE username = 'vc_reader'").Scan(&readerID); err != nil {
		t.Fatal(err)
	}

	mediaDir := t.TempDir()
	authRepo := repository.NewAuthRepository(db, client)
	userRepo := repository.NewUserRepository(db, client)
	vcRepo, err := repository.NewVisitorCardRepository(db, client, mediaDir)
	if err != nil {
		t.Fatal(err)
	}

	var originalTpl model.VisitorCardTemplate
	originalTpl, err = vcRepo.GetTemplate(ctx)
	if err != nil {
		t.Fatal(err)
	}

	wantPNG := []byte("\x89PNG\r\n\x1a\nworker-png")
	wantPDF := []byte("%PDF-1.4\nworker-pdf")
	mockRenderer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			HTML string `json:"html"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if !strings.Contains(body.HTML, "冬雪访客") {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]any{"code": 1, "message": "missing user display name"})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"code":    0,
			"message": "ok",
			"data": map[string]any{
				"png_base64": base64.StdEncoding.EncodeToString(wantPNG),
				"pdf_base64": base64.StdEncoding.EncodeToString(wantPDF),
				"cost_ms":    18,
			},
		})
	}))
	defer mockRenderer.Close()

	authSvc := service.NewAuthService(authRepo)
	vcSvc := service.NewVisitorCardService(vcRepo, userRepo, mockRenderer.URL)
	authHandler := NewAuthHandler(authSvc, nil)
	vcHandler := NewVisitorCardHandler(vcSvc)

	workerCtx, stopWorkers := context.WithCancel(context.Background())
	workerDone := vcSvc.StartWorkers(workerCtx, 1)
	t.Cleanup(func() {
		stopWorkers()
		<-workerDone
		_, _ = vcRepo.SaveTemplate(context.Background(), model.VisitorCardTemplateInput{
			TitleTemplate: originalTpl.TitleTemplate,
			Message:       originalTpl.Message,
			Signature:     originalTpl.Signature,
			Theme:         originalTpl.Theme,
			WatermarkText: originalTpl.WatermarkText,
			BackgroundURL: originalTpl.BackgroundURL,
		}, 1)
		_, _ = db.Exec("DELETE FROM visitor_cards WHERE user_id = ?", readerID)
		_, _ = db.Exec("DELETE FROM users WHERE username IN ('vc_super', 'vc_reader')")
	})

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/api/v1/admin/auth/login", authHandler.AdminLogin)
	r.POST("/api/v1/auth/login", authHandler.FrontLogin)
	front := r.Group("/api/v1/auth", authHandler.RequireFront)
	front.GET("/visitor-card", vcHandler.MyCard)
	front.POST("/visitor-card/generate", vcHandler.GenerateMyCard)
	front.GET("/visitor-card/file", vcHandler.DownloadMyCard)
	admin := r.Group("/api/v1/admin", authHandler.RequireAdmin)
	admin.GET("/visitor-card/template", authHandler.RequirePermission(model.PermMenuVisitorCard), vcHandler.GetTemplate)
	admin.PUT("/visitor-card/template", authHandler.RequirePermission(model.PermMenuVisitorCard), vcHandler.SaveTemplate)
	admin.GET("/visitor-cards", authHandler.RequirePermission(model.PermMenuVisitorCard), vcHandler.ListCards)
	admin.POST("/visitor-cards/generate", authHandler.RequirePermission(model.PermMenuVisitorCard), vcHandler.AdminGenerate)
	admin.GET("/visitor-cards/:id/file", authHandler.RequirePermission(model.PermMenuVisitorCard), vcHandler.AdminDownloadFile)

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

	adminLogin := do("POST", "/api/v1/admin/auth/login", map[string]string{"username": "vc_super", "password": "vc-test-password"}, nil)
	if adminLogin.Code != 200 {
		t.Fatalf("admin login failed: %d %s", adminLogin.Code, adminLogin.Body.String())
	}
	adminCookie := adminLogin.Result().Cookies()[0]

	saveRes := do("PUT", "/api/v1/admin/visitor-card/template", map[string]string{
		"titleTemplate": "欢迎回家，{{name}}",
		"message":       "冬雪落满屋檐，炉火正暖。",
		"signature":     "集成测试签章",
		"theme":         "night",
		"watermarkText": "VERIFY · {{cardNo}} · {{name}}",
	}, adminCookie)
	if saveRes.Code != 200 {
		t.Fatalf("save template failed: %d %s", saveRes.Code, saveRes.Body.String())
	}

	genRes := do("POST", "/api/v1/admin/visitor-cards/generate", map[string]any{"userId": readerID}, adminCookie)
	if genRes.Code != http.StatusAccepted {
		t.Fatalf("admin generate failed: %d %s", genRes.Code, genRes.Body.String())
	}

	readerLogin := do("POST", "/api/v1/auth/login", map[string]string{"username": "vc_reader", "password": "vc-test-password"}, nil)
	if readerLogin.Code != 200 {
		t.Fatalf("reader login failed: %d %s", readerLogin.Code, readerLogin.Body.String())
	}
	readerCookie := readerLogin.Result().Cookies()[0]

	deadline := time.Now().Add(5 * time.Second)
	ready := false
	for time.Now().Before(deadline) {
		my := do("GET", "/api/v1/auth/visitor-card", nil, readerCookie)
		if my.Code == 200 {
			var payload struct {
				Issued bool               `json:"issued"`
				Card   *model.VisitorCard `json:"card"`
			}
			_ = json.Unmarshal(my.Body.Bytes(), &payload)
			if payload.Issued && payload.Card != nil && payload.Card.Status == "done" {
				ready = true
				break
			}
		}
		time.Sleep(40 * time.Millisecond)
	}
	if !ready {
		t.Fatal("timed out waiting for visitor card worker to complete")
	}

	pngRes := do("GET", "/api/v1/auth/visitor-card/file?format=png", nil, readerCookie)
	if pngRes.Code != 200 || !bytes.Equal(pngRes.Body.Bytes(), wantPNG) {
		t.Fatalf("front png mismatch: status=%d body=%q", pngRes.Code, pngRes.Body.String())
	}
	pdfRes := do("GET", "/api/v1/auth/visitor-card/file?format=pdf&download=1", nil, readerCookie)
	if pdfRes.Code != 200 || !bytes.Equal(pdfRes.Body.Bytes(), wantPDF) {
		t.Fatalf("front pdf mismatch: status=%d body=%q", pdfRes.Code, pdfRes.Body.String())
	}
	if disp := pdfRes.Header().Get("Content-Disposition"); !strings.Contains(disp, "attachment") {
		t.Fatalf("expected attachment disposition, got %q", disp)
	}
	adminFile := do("GET", "/api/v1/admin/visitor-cards/"+strconv.FormatInt(readerID, 10)+"/file?format=pdf", nil, adminCookie)
	if adminFile.Code != 200 || !bytes.Equal(adminFile.Body.Bytes(), wantPDF) {
		t.Fatalf("admin download pdf failed: %d", adminFile.Code)
	}
}
