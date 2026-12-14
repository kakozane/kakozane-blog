package model

import "time"

type VisitorCardTemplate struct {
	ID            int64     `json:"id"`
	TitleTemplate string    `json:"titleTemplate"`
	Message       string    `json:"message"`
	Signature     string    `json:"signature"`
	Theme         string    `json:"theme"`
	WatermarkText string    `json:"watermarkText"`
	BackgroundURL string    `json:"backgroundUrl"`
	Version       int       `json:"version"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

type VisitorCardTemplateInput struct {
	TitleTemplate string `json:"titleTemplate"`
	Message       string `json:"message"`
	Signature     string `json:"signature"`
	Theme         string `json:"theme"`
	WatermarkText string `json:"watermarkText"`
	BackgroundURL string `json:"backgroundUrl"`
}

type VisitorCard struct {
	ID                  int64      `json:"id"`
	UserID              int64      `json:"userId"`
	Username            string     `json:"username"`
	DisplayName         string     `json:"displayName"`
	TemplateVersion     int        `json:"templateVersion"`
	CardNo              string     `json:"cardNo"`
	DisplayNameSnapshot string     `json:"displayNameSnapshot"`
	Status              string     `json:"status"`
	HasPNG              bool       `json:"hasPng"`
	HasPDF              bool       `json:"hasPdf"`
	ErrorMessage        string     `json:"errorMessage"`
	GeneratedAt         *time.Time `json:"generatedAt"`
	UpdatedAt           *time.Time `json:"updatedAt"`
}

type VisitorCardProofInput struct {
	VisitorCardTemplateInput
	SampleName string `json:"sampleName"`
}

type VisitorCardProofResult struct {
	PNGDataURL string `json:"pngDataUrl"`
	PDFBase64  string `json:"pdfBase64"`
	CostMs     int    `json:"costMs"`
}
