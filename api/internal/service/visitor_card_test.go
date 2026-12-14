package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/kakozane/kakozane-blog/api/internal/model"
)

func TestValidateVisitorCardTemplateInput(t *testing.T) {
	svc := NewVisitorCardService(nil, nil, "")

	valid := model.VisitorCardTemplateInput{
		TitleTemplate: "欢迎来到我的博客，{{name}}",
		Message:       "愿每一段文字，都能陪你度过温暖安静的冬天。",
		Signature:     "冬日来客纪念卡",
		Theme:         "NIGHT",
		WatermarkText: "WINTER BLOG · {{name}}",
		BackgroundURL: "/uploads/winter-bg.jpg",
	}
	cleaned, err := svc.ValidateTemplateInput(valid)
	if err != nil {
		t.Fatalf("expected valid input, got %v", err)
	}
	if cleaned.Theme != "night" {
		t.Fatalf("theme = %q, want night", cleaned.Theme)
	}

	cases := []struct {
		name  string
		patch func(*model.VisitorCardTemplateInput)
	}{
		{"missing name placeholder", func(in *model.VisitorCardTemplateInput) { in.TitleTemplate = "欢迎来到我的博客" }},
		{"empty title", func(in *model.VisitorCardTemplateInput) { in.TitleTemplate = "   " }},
		{"invalid theme", func(in *model.VisitorCardTemplateInput) { in.Theme = "spring" }},
		{"empty message", func(in *model.VisitorCardTemplateInput) { in.Message = "  " }},
		{"empty signature", func(in *model.VisitorCardTemplateInput) { in.Signature = "" }},
		{"external background url", func(in *model.VisitorCardTemplateInput) { in.BackgroundURL = "https://example.com/a.png" }},
		{"path traversal background url", func(in *model.VisitorCardTemplateInput) { in.BackgroundURL = "/uploads/../secret.png" }},
		{"query background url", func(in *model.VisitorCardTemplateInput) { in.BackgroundURL = "/uploads/a.png?v=1" }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := valid
			tc.patch(&in)
			if _, err := svc.ValidateTemplateInput(in); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("expected ErrInvalidInput, got %v", err)
			}
		})
	}
}

func TestRenderVisitorCardHTMLSanitization(t *testing.T) {
	html, err := RenderVisitorCardHTML(VisitorCardRenderParams{
		CardNo:    "WIN-000042",
		Name:      `<script>alert("xss")</script>雪人`,
		TitleTpl:  "冬日问候，{{name}}！",
		Message:   "围炉夜话\n雪落无声",
		Signature: "Blog Admin",
		Date:      "2026.12.14",
		Theme:     "dawn",
		Watermark: "CARD {{cardNo}} · {{name}}",
	})
	if err != nil {
		t.Fatalf("render failed: %v", err)
	}
	if strings.Contains(html, `<script>alert("xss")</script>`) {
		t.Fatal("raw script tag was not escaped")
	}
	if !strings.Contains(html, "is-dawn") {
		t.Fatal("expected dawn theme class")
	}
	if !strings.Contains(html, "WIN-000042") || !strings.Contains(html, "冬日问候，") {
		t.Fatal("expected card number and title prefix in rendered html")
	}
}

func TestVisitorCardCallRenderer(t *testing.T) {
	wantPNG := []byte("\x89PNG\r\n\x1a\nfake-png")
	wantPDF := []byte("%PDF-1.4\nfake-pdf")

	var captured struct {
		HTML              string `json:"html"`
		Width             int    `json:"width"`
		Height            int    `json:"height"`
		DeviceScaleFactor int    `json:"deviceScaleFactor"`
		NeedPNG           bool   `json:"needPng"`
		NeedPDF           bool   `json:"needPdf"`
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/render-card" {
			http.NotFound(w, r)
			return
		}
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"code":    0,
			"message": "ok",
			"data": map[string]any{
				"png_base64": base64.StdEncoding.EncodeToString(wantPNG),
				"pdf_base64": base64.StdEncoding.EncodeToString(wantPDF),
				"cost_ms":    42,
			},
		})
	}))
	defer srv.Close()

	svc := NewVisitorCardService(nil, nil, srv.URL)
	svc.now = func() time.Time { return time.Date(2026, 12, 14, 12, 0, 0, 0, chinaZone) }

	res, err := svc.RenderProof(context.Background(), model.VisitorCardProofInput{
		VisitorCardTemplateInput: model.VisitorCardTemplateInput{
			TitleTemplate: "欢迎来到我的博客，{{name}}",
			Message:       "冬安。",
			Signature:     "卡卡",
			Theme:         "night",
			WatermarkText: "WINTER {{name}}",
		},
		SampleName: "阿雪",
	})
	if err != nil {
		t.Fatalf("RenderProof failed: %v", err)
	}
	if captured.Width != 1122 || captured.Height != 793 || captured.DeviceScaleFactor != 2 || !captured.NeedPNG || !captured.NeedPDF {
		t.Fatalf("unexpected renderer request payload: %+v", captured)
	}
	if !strings.Contains(captured.HTML, "阿雪") || !strings.Contains(captured.HTML, "2026.12.14") {
		t.Fatal("rendered html missing sample name or formatted date")
	}
	if res.CostMs != 42 {
		t.Fatalf("costMs = %d, want 42", res.CostMs)
	}
	if !strings.HasPrefix(res.PNGDataURL, "data:image/png;base64,") {
		t.Fatalf("unexpected PNGDataURL: %q", res.PNGDataURL)
	}
	gotPDF, err := base64.StdEncoding.DecodeString(res.PDFBase64)
	if err != nil || string(gotPDF) != string(wantPDF) {
		t.Fatalf("unexpected decoded pdf: %q (%v)", string(gotPDF), err)
	}

	unconfigured := NewVisitorCardService(nil, nil, "")
	if _, err := unconfigured.RenderProof(context.Background(), model.VisitorCardProofInput{
		VisitorCardTemplateInput: model.VisitorCardTemplateInput{
			TitleTemplate: "欢迎，{{name}}",
			Message:       "你好",
			Signature:     "署名",
			Theme:         "night",
		},
	}); !errors.Is(err, ErrRendererUnavailable) {
		t.Fatalf("expected ErrRendererUnavailable, got %v", err)
	}
}

func TestVisitorCardLiveRenderer(t *testing.T) {
	url := strings.TrimSpace(os.Getenv("BLOG_LIVE_RENDERER_URL"))
	if url == "" {
		t.Skip("set BLOG_LIVE_RENDERER_URL to test against live renderer")
	}
	svc := NewVisitorCardService(nil, nil, url)
	res, err := svc.RenderProof(context.Background(), model.VisitorCardProofInput{
		VisitorCardTemplateInput: model.VisitorCardTemplateInput{
			TitleTemplate: "欢迎来到我的博客，{{name}}",
			Message:       "愿每一段文字，都能陪你度过温暖安静的冬天。",
			Signature:     "冬日来客纪念卡",
			Theme:         "night",
			WatermarkText: "WINTER BLOG · {{name}} · {{cardNo}}",
		},
		SampleName: "林晚晴",
	})
	if err != nil {
		t.Fatalf("live RenderProof failed: %v", err)
	}
	pngRaw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(res.PNGDataURL, "data:image/png;base64,"))
	if err != nil {
		t.Fatalf("decode png failed: %v", err)
	}
	if !bytes.HasPrefix(pngRaw, []byte("\x89PNG\r\n\x1a\n")) || len(pngRaw) < 10000 {
		t.Fatalf("unexpected live PNG output: bytes=%d", len(pngRaw))
	}
	pdfRaw, err := base64.StdEncoding.DecodeString(res.PDFBase64)
	if err != nil {
		t.Fatalf("decode pdf failed: %v", err)
	}
	if !bytes.HasPrefix(pdfRaw, []byte("%PDF-")) || len(pdfRaw) < 2000 {
		t.Fatalf("unexpected live PDF output: bytes=%d", len(pdfRaw))
	}
	t.Logf("live renderer OK: costMs=%d pngBytes=%d pdfBytes=%d", res.CostMs, len(pngRaw), len(pdfRaw))
}
