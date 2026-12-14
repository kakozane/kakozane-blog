package handler

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/kakozane/kakozane-blog/api/internal/service"
)

func TestVisitorCardHandlerValidationAndRendererUnavailable(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := service.NewVisitorCardService(nil, nil, "")
	h := NewVisitorCardHandler(svc)

	r := gin.New()
	r.POST("/proof", h.RenderProof)
	r.POST("/preview-html", h.PreviewHTML)
	r.GET("/cards", h.ListCards)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/proof", bytes.NewBufferString(`{"titleTemplate":"欢迎，{{name}}","message":"冬安","signature":"Blog","theme":"night"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("proof without renderer status = %d, want 503", w.Code)
	}

	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/preview-html", bytes.NewBufferString(`{"titleTemplate":"缺少占位符","message":"冬安","signature":"Blog","theme":"night"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("invalid template status = %d, want 400", w.Code)
	}

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/cards?page=0", nil))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("invalid page status = %d, want 400", w.Code)
	}
}
