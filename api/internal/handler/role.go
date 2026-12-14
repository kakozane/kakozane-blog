package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kakozane/kakozane-blog/api/internal/model"
	"github.com/kakozane/kakozane-blog/api/internal/repository"
	"github.com/kakozane/kakozane-blog/api/internal/service"
)

type RoleHandler struct {
	service *service.RoleService
}

func NewRoleHandler(roleService *service.RoleService) *RoleHandler {
	return &RoleHandler{service: roleService}
}

// Permissions godoc
// @Summary 获取可配置的后台菜单权限清单
// @Tags 角色权限
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 401,403 {object} map[string]string
// @Router /admin/permissions [get]
func (h *RoleHandler) Permissions(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"groups": h.service.PermissionCatalog()})
}

// List godoc
// @Summary 获取角色列表及其菜单权限
// @Tags 角色权限
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 401,403,503 {object} map[string]string
// @Router /admin/roles [get]
func (h *RoleHandler) List(c *gin.Context) {
	items, err := h.service.List(c.Request.Context())
	if err != nil {
		roleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

// Create godoc
// @Summary 创建角色
// @Tags 角色权限
// @Accept json
// @Produce json
// @Param body body model.RoleInput true "角色信息"
// @Success 201 {object} model.Role
// @Failure 400,401,403,409,503 {object} map[string]string
// @Router /admin/roles [post]
func (h *RoleHandler) Create(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 8192)
	var input model.RoleInput
	if err := c.ShouldBindJSON(&input); err != nil {
		roleError(c, service.ErrInvalidInput)
		return
	}
	role, err := h.service.Create(c.Request.Context(), input)
	if err != nil {
		roleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, role)
}

// Update godoc
// @Summary 更新角色与菜单权限
// @Tags 角色权限
// @Accept json
// @Produce json
// @Param id path int true "角色 ID"
// @Param body body model.RoleUpdate true "角色更新信息"
// @Success 200 {object} model.Role
// @Failure 400,401,403,404,409,503 {object} map[string]string
// @Router /admin/roles/{id} [put]
func (h *RoleHandler) Update(c *gin.Context) {
	id, ok := contentID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 8192)
	var input model.RoleUpdate
	if err := c.ShouldBindJSON(&input); err != nil {
		roleError(c, service.ErrInvalidInput)
		return
	}
	role, err := h.service.Update(c.Request.Context(), id, input)
	if err != nil {
		roleError(c, err)
		return
	}
	c.JSON(http.StatusOK, role)
}

// Delete godoc
// @Summary 删除角色
// @Tags 角色权限
// @Produce json
// @Param id path int true "角色 ID"
// @Success 204
// @Failure 400,401,403,404,409,503 {object} map[string]string
// @Router /admin/roles/{id} [delete]
func (h *RoleHandler) Delete(c *gin.Context) {
	id, ok := contentID(c)
	if !ok {
		return
	}
	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		roleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func roleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": "请检查角色标识、名称和权限配置"})
	case errors.Is(err, service.ErrConflict):
		c.JSON(http.StatusConflict, gin.H{"error": "角色标识已存在"})
	case errors.Is(err, repository.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "角色不存在"})
	case errors.Is(err, repository.ErrSystemRoleImmutable):
		c.JSON(http.StatusConflict, gin.H{"error": "系统内置角色的访问范围或默认权限不可修改或删除"})
	case errors.Is(err, repository.ErrRoleInUse):
		c.JSON(http.StatusConflict, gin.H{"error": "该角色下仍有用户，请先调整用户角色后再删除"})
	default:
		slog.Error("role request failed", "error", err)
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "服务暂不可用"})
	}
}
