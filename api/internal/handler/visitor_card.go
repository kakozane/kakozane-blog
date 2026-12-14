package handler

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/kakozane/kakozane-blog/api/internal/model"
	"github.com/kakozane/kakozane-blog/api/internal/repository"
	"github.com/kakozane/kakozane-blog/api/internal/service"
)

type VisitorCardHandler struct {
	service *service.VisitorCardService
}

func NewVisitorCardHandler(vcService *service.VisitorCardService) *VisitorCardHandler {
	return &VisitorCardHandler{service: vcService}
}

// GetTemplate godoc
// @Summary 获取访客卡片服务端模板
// @Tags 访客卡片
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 401,403,503 {object} map[string]string
// @Router /admin/visitor-card/template [get]
func (h *VisitorCardHandler) GetTemplate(c *gin.Context) {
	tpl, err := h.service.GetTemplate(c.Request.Context())
	if err != nil {
		visitorCardError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"template":      tpl,
		"rendererReady": h.service.RendererConfigured(),
	})
}

// SaveTemplate godoc
// @Summary 保存并发布访客卡片模板
// @Tags 访客卡片
// @Accept json
// @Produce json
// @Param body body model.VisitorCardTemplateInput true "模板配置"
// @Success 200 {object} map[string]interface{}
// @Failure 400,401,403,503 {object} map[string]string
// @Router /admin/visitor-card/template [put]
func (h *VisitorCardHandler) SaveTemplate(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16384)
	var input model.VisitorCardTemplateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		visitorCardError(c, service.ErrInvalidInput)
		return
	}
	tpl, err := h.service.SaveTemplate(c.Request.Context(), input, c.GetInt64("userID"))
	if err != nil {
		visitorCardError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"template":      tpl,
		"rendererReady": h.service.RendererConfigured(),
	})
}

// PreviewHTML godoc
// @Summary 获取访客卡片实时预览 HTML（与服务端同一套模板）
// @Tags 访客卡片
// @Accept json
// @Produce json
// @Param body body model.VisitorCardProofInput true "预览参数"
// @Success 200 {object} map[string]string
// @Failure 400,401,403,503 {object} map[string]string
// @Router /admin/visitor-card/preview-html [post]
func (h *VisitorCardHandler) PreviewHTML(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16384)
	var input model.VisitorCardProofInput
	if err := c.ShouldBindJSON(&input); err != nil {
		visitorCardError(c, service.ErrInvalidInput)
		return
	}
	html, err := h.service.PreviewHTML(c.Request.Context(), input)
	if err != nil {
		visitorCardError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"html": html})
}

// RenderProof godoc
// @Summary 调用 Node 渲染服务生成真实校对图与 PDF
// @Tags 访客卡片
// @Accept json
// @Produce json
// @Param body body model.VisitorCardProofInput true "校对参数"
// @Success 200 {object} model.VisitorCardProofResult
// @Failure 400,401,403,502,503 {object} map[string]string
// @Router /admin/visitor-card/proof [post]
func (h *VisitorCardHandler) RenderProof(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16384)
	var input model.VisitorCardProofInput
	if err := c.ShouldBindJSON(&input); err != nil {
		visitorCardError(c, service.ErrInvalidInput)
		return
	}
	res, err := h.service.RenderProof(c.Request.Context(), input)
	if err != nil {
		visitorCardError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// ListCards godoc
// @Summary 分页查看用户访客卡片生成状态
// @Tags 访客卡片
// @Produce json
// @Param page query int false "页码"
// @Param pageSize query int false "每页数量"
// @Param q query string false "用户名或昵称关键字"
// @Success 200 {object} map[string]interface{}
// @Failure 400,401,403,503 {object} map[string]string
// @Router /admin/visitor-cards [get]
func (h *VisitorCardHandler) ListCards(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		visitorCardError(c, service.ErrInvalidInput)
		return
	}
	pageSize, err := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	if err != nil || pageSize < 1 || pageSize > 50 {
		visitorCardError(c, service.ErrInvalidInput)
		return
	}
	items, total, err := h.service.ListCards(c.Request.Context(), page, pageSize, c.Query("q"))
	if err != nil {
		visitorCardError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"items":    items,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}

// AdminGenerate godoc
// @Summary 为指定用户或全部启用用户入队生成访客卡片
// @Tags 访客卡片
// @Accept json
// @Produce json
// @Param body body map[string]interface{} true "生成目标（userId 或 all）"
// @Success 202 {object} map[string]interface{}
// @Failure 400,401,403,404,503 {object} map[string]string
// @Router /admin/visitor-cards/generate [post]
func (h *VisitorCardHandler) AdminGenerate(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	var input struct {
		UserID int64 `json:"userId"`
		All    bool  `json:"all"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		visitorCardError(c, service.ErrInvalidInput)
		return
	}
	if input.All {
		count, err := h.service.EnqueueAllActive(c.Request.Context())
		if err != nil {
			visitorCardError(c, err)
			return
		}
		c.JSON(http.StatusAccepted, gin.H{"queuedCount": count})
		return
	}
	if input.UserID < 1 {
		visitorCardError(c, service.ErrInvalidInput)
		return
	}
	card, err := h.service.EnqueueUser(c.Request.Context(), input.UserID)
	if err != nil {
		visitorCardError(c, err)
		return
	}
	c.JSON(http.StatusAccepted, gin.H{
		"queuedCount": 1,
		"item":        card,
	})
}

// AdminDownloadFile godoc
// @Summary 后台查看或下载指定用户的访客卡片 PNG / PDF
// @Tags 访客卡片
// @Produce octet-stream
// @Param id path int true "用户 ID"
// @Param format query string false "png 或 pdf"
// @Param download query string false "传 1 时以附件下载"
// @Success 200 {file} file
// @Failure 400,401,403,404,503 {object} map[string]string
// @Router /admin/visitor-cards/{id}/file [get]
func (h *VisitorCardHandler) AdminDownloadFile(c *gin.Context) {
	userID, ok := contentID(c)
	if !ok {
		return
	}
	h.serveCardFile(c, userID)
}

// MyCard godoc
// @Summary 前台当前登录用户查询自己的冬日访客卡片状态
// @Tags 访客卡片
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 401,503 {object} map[string]string
// @Router /auth/visitor-card [get]
func (h *VisitorCardHandler) MyCard(c *gin.Context) {
	userID := c.GetInt64("userID")
	ctx := c.Request.Context()
	tpl, err := h.service.GetTemplate(ctx)
	if err != nil {
		visitorCardError(c, err)
		return
	}
	card, err := h.service.GetByUserID(ctx, userID)
	c.Header("Cache-Control", "no-store")
	if errors.Is(err, repository.ErrNotFound) {
		c.JSON(http.StatusOK, gin.H{
			"issued":                false,
			"latestTemplateVersion": tpl.Version,
			"needsRefresh":          false,
			"card":                  nil,
		})
		return
	}
	if err != nil {
		visitorCardError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"issued":                true,
		"latestTemplateVersion": tpl.Version,
		"needsRefresh":          card.TemplateVersion < tpl.Version,
		"card":                  card,
	})
}

// GenerateMyCard godoc
// @Summary 前台当前用户触发生成或更新自己的访客卡片
// @Tags 访客卡片
// @Produce json
// @Success 202 {object} map[string]interface{}
// @Failure 400,401,503 {object} map[string]string
// @Router /auth/visitor-card/generate [post]
func (h *VisitorCardHandler) GenerateMyCard(c *gin.Context) {
	userID := c.GetInt64("userID")
	ctx := c.Request.Context()
	card, err := h.service.EnqueueUser(ctx, userID)
	if err != nil {
		visitorCardError(c, err)
		return
	}
	tpl, err := h.service.GetTemplate(ctx)
	latestVersion := card.TemplateVersion
	if err == nil {
		latestVersion = tpl.Version
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusAccepted, gin.H{
		"issued":                true,
		"latestTemplateVersion": latestVersion,
		"needsRefresh":          false,
		"card":                  card,
	})
}

// DownloadMyCard godoc
// @Summary 前台当前用户查看或下载自己的访客卡片 PNG / PDF
// @Tags 访客卡片
// @Produce octet-stream
// @Param format query string false "png 或 pdf"
// @Param download query string false "传 1 时以附件下载"
// @Success 200 {file} file
// @Failure 400,401,404,503 {object} map[string]string
// @Router /auth/visitor-card/file [get]
func (h *VisitorCardHandler) DownloadMyCard(c *gin.Context) {
	h.serveCardFile(c, c.GetInt64("userID"))
}

func (h *VisitorCardHandler) serveCardFile(c *gin.Context, userID int64) {
	file, err := h.service.ReadCardFile(c.Request.Context(), userID, c.DefaultQuery("format", "png"))
	if err != nil {
		visitorCardError(c, err)
		return
	}
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "no-store")
	if c.Query("download") == "1" || c.Query("download") == "true" {
		c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, file.DownloadAs))
	} else {
		c.Header("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, file.DownloadAs))
	}
	c.Header("Content-Type", file.ContentType)
	c.File(file.Path)
}

func visitorCardError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": "请检查访客卡片参数，标题模板必须包含 {{name}}，主题仅支持 night / dawn"})
	case errors.Is(err, repository.ErrNotFound), errors.Is(err, service.ErrCardNotReady):
		c.JSON(http.StatusNotFound, gin.H{"error": "访客卡片尚未生成完成"})
	case errors.Is(err, service.ErrRendererUnavailable):
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Node 渲染服务未配置或暂不可达"})
	case errors.Is(err, service.ErrRendererFailed):
		c.JSON(http.StatusBadGateway, gin.H{"error": "Node 渲染卡片失败"})
	default:
		slog.Error("visitor card request failed", "error", err)
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "访客卡片服务暂不可用"})
	}
}
