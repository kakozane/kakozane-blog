package model

import "time"

const (
	RoleSuperAdmin = "super_admin"
	RoleReader     = "reader"
)

const (
	PermMenuPosts                = "menu:posts"
	PermMenuPages                = "menu:pages"
	PermMenuTrash                = "menu:trash"
	PermMenuCategories           = "menu:categories"
	PermMenuTags                 = "menu:tags"
	PermMenuComments             = "menu:comments"
	PermMenuUsers                = "menu:users"
	PermMenuRoles                = "menu:roles"
	PermMenuVisitorCard          = "menu:visitor_card"
	PermMenuMedia                = "menu:media"
	PermMenuFriends              = "menu:friends"
	PermMenuProjects             = "menu:projects"
	PermMenuSettings             = "menu:settings"
	PermMenuMonitor              = "menu:monitor"
	PermMenuMonitorLoginLogs     = "menu:monitor_login_logs"
	PermMenuMonitorOperationLogs = "menu:monitor_operation_logs"
	PermMenuMonitorRequestLogs   = "menu:monitor_request_logs"
)

type PermissionItem struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	Path string `json:"path"`
}

type PermissionGroup struct {
	Key   string           `json:"key"`
	Name  string           `json:"name"`
	Items []PermissionItem `json:"items"`
}

type Role struct {
	ID             int64     `json:"id"`
	Code           string    `json:"code"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	CanAccessAdmin bool      `json:"canAccessAdmin"`
	IsSystem       bool      `json:"isSystem"`
	UserCount      int64     `json:"userCount"`
	Permissions    []string  `json:"permissions"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

type RoleInput struct {
	Code           string   `json:"code"`
	Name           string   `json:"name"`
	Description    string   `json:"description"`
	CanAccessAdmin bool     `json:"canAccessAdmin"`
	Permissions    []string `json:"permissions"`
}

type RoleUpdate struct {
	Name           string   `json:"name"`
	Description    string   `json:"description"`
	CanAccessAdmin bool     `json:"canAccessAdmin"`
	Permissions    []string `json:"permissions"`
}

var permissionCatalog = []PermissionGroup{
	{
		Key:  "content",
		Name: "内容管理",
		Items: []PermissionItem{
			{Key: PermMenuPosts, Name: "文章管理", Path: "/posts"},
			{Key: PermMenuPages, Name: "自定义页面", Path: "/pages"},
			{Key: PermMenuTrash, Name: "回收站", Path: "/trash"},
			{Key: PermMenuCategories, Name: "分类管理", Path: "/categories"},
			{Key: PermMenuTags, Name: "标签管理", Path: "/tags"},
		},
	},
	{
		Key:  "community",
		Name: "读者互动",
		Items: []PermissionItem{
			{Key: PermMenuComments, Name: "评论审核", Path: "/comments"},
			{Key: PermMenuUsers, Name: "用户管理", Path: "/users"},
			{Key: PermMenuRoles, Name: "角色权限", Path: "/roles"},
			{Key: PermMenuVisitorCard, Name: "访客卡片", Path: "/visitor-card"},
		},
	},
	{
		Key:  "site",
		Name: "站点管理",
		Items: []PermissionItem{
			{Key: PermMenuMedia, Name: "媒体库", Path: "/media"},
			{Key: PermMenuFriends, Name: "友情链接", Path: "/friends"},
			{Key: PermMenuProjects, Name: "项目管理", Path: "/projects"},
			{Key: PermMenuSettings, Name: "站点设置", Path: "/settings"},
		},
	},
	{
		Key:  "monitor",
		Name: "系统监控",
		Items: []PermissionItem{
			{Key: PermMenuMonitor, Name: "运行监控", Path: "/monitor"},
			{Key: PermMenuMonitorLoginLogs, Name: "登录日志", Path: "/monitor/login-logs"},
			{Key: PermMenuMonitorOperationLogs, Name: "操作日志", Path: "/monitor/operation-logs"},
			{Key: PermMenuMonitorRequestLogs, Name: "异常与慢请求", Path: "/monitor/request-logs"},
		},
	},
}

var validPermissionSet = func() map[string]bool {
	set := make(map[string]bool)
	for _, group := range permissionCatalog {
		for _, item := range group.Items {
			set[item.Key] = true
		}
	}
	return set
}()

func PermissionCatalog() []PermissionGroup {
	out := make([]PermissionGroup, len(permissionCatalog))
	for i, group := range permissionCatalog {
		items := make([]PermissionItem, len(group.Items))
		copy(items, group.Items)
		out[i] = PermissionGroup{Key: group.Key, Name: group.Name, Items: items}
	}
	return out
}

func AllPermissions() []string {
	var all []string
	for _, group := range permissionCatalog {
		for _, item := range group.Items {
			all = append(all, item.Key)
		}
	}
	return all
}

func ValidPermission(key string) bool {
	return validPermissionSet[key]
}
