package model

import "time"

const (
	MENU_TYPE_MENU   = "C" // The leaf menu item
	MENU_TYPE_DIR    = "M" // The menu container
	MENU_TYPE_BUTTON = "F" // The button in menu

	MENU_COMPONENT_TYPE_LAYOUT      = "Layout"
	MENU_COMPONENT_TYPE_PARENT_VIEW = "ParentView"
	MENU_COMPONENT_TYPE_INNER_LINK  = "InnerLink"
)

// Menus represents a list of menus.
type Menus []*Menu

// Routers represents a list of routers.
type Routers []*Router

// Menu represents a menu record in the database.
type Menu struct {
	ID        int        `json:"id"`
	MenuID    int64      `json:"menu_id"`
	MenuName  string     `json:"menu_name"`
	ParentID  *int64     `json:"parent_id"`
	OrderNum  *int       `json:"order_num"`
	Path      *string    `json:"path"`
	Component *string    `json:"component"`
	Query     *string    `json:"query"`
	RouteName *string    `json:"route_name"`
	IsFrame   bool       `json:"is_frame"`
	IsCache   bool       `json:"is_cache"`
	MenuType  *string    `json:"menu_type"`
	Visible   *string    `json:"visible"`
	Status    *string    `json:"status"`
	Perms     *string    `json:"perms"`
	Icon      *string    `json:"icon"`
	CreateBy  string     `json:"create_by"`
	CreateAt  time.Time  `json:"create_at"`
	UpdateBy  *string    `json:"update_by"`
	UpdateAt  *time.Time `json:"update_at"`
	Remark    *string    `json:"remark"`
}

// MenuCreationRequest represents the request structure for creating a menu.
type MenuCreationRequest struct {
	MenuID    int64      `json:"menu_id"`
	MenuName  string     `json:"menu_name"`
	ParentID  int64      `json:"parent_id"`
	OrderNum  int        `json:"order_num"`
	Path      string     `json:"path"`
	Component string     `json:"component"`
	Query     string     `json:"query"`
	RouteName string     `json:"route_name"`
	IsFrame   bool       `json:"is_frame"`
	IsCache   bool       `json:"is_cache"`
	MenuType  string     `json:"menu_type"`
	Visible   string     `json:"visible"`
	Status    string     `json:"status"`
	Perms     string     `json:"perms"`
	Icon      string     `json:"icon"`
	CreateBy  string     `json:"create_by"`
	CreateAt  *time.Time `json:"create_at"`
	UpdateBy  string     `json:"update_by"`
	UpdateAt  *time.Time `json:"update_at"`
	Remark    string     `json:"remark"`
}

// MenuModificationRequest represents the request structure for partially updating a menu.
type MenuModificationRequest struct {
	ID        *int       `json:"id"`
	MenuID    *int64     `json:"menu_id"`
	MenuName  *string    `json:"menu_name"`
	ParentID  *int64     `json:"parent_id"`
	OrderNum  *int       `json:"order_num"`
	Path      *string    `json:"path"`
	Component *string    `json:"component"`
	Query     *string    `json:"query"`
	RouteName *string    `json:"route_name"`
	IsFrame   *bool      `json:"is_frame"`
	IsCache   *bool      `json:"is_cache"`
	MenuType  *string    `json:"menu_type"`
	Visible   *string    `json:"visible"`
	Status    *string    `json:"status"`
	Perms     *string    `json:"perms"`
	Icon      *string    `json:"icon"`
	CreateBy  *string    `json:"create_by"`
	CreateAt  *time.Time `json:"create_at"`
	UpdateBy  *string    `json:"update_by"`
	UpdateAt  *time.Time `json:"update_at"`
	Remark    *string    `json:"remark"`
}

// Router represents the value object of menu returned to frontend.
type Router struct {
	Name       string  `json:"name"`
	Path       string  `json:"path"`
	Hidden     bool    `json:"hidden"`
	Redirect   string  `json:"redirect"`
	Component  string  `json:"component"`
	Query      string  `json:"query"`
	AlwaysShow bool    `json:"alwaysShow"`
	Meta       *Meta   `json:"meta"`
	Children   Routers `json:"children"`
}

// Meta represents the extra info of menu returned to frontend.
type Meta struct {
	Title   string `json:"title"`
	Icon    string `json:"icon"`
	NoCache bool   `json:"noCache"`
	Link    string `json:"link"`
}
