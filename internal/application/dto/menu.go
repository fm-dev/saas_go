package dto

type CreateMenuInput struct {
	MenuCode  string  `json:"menu_code"`
	MenuName  string  `json:"menu_name"`
	Icon      *string `json:"icon"`
	SortOrder int32   `json:"sort_order"`
	IsActive  *bool   `json:"is_active"`
}

type CreateSubMenuInput struct {
	CreateMenuInput
	Path string `json:"path"`
}

type MenuResult struct {
	ID           uint64  `json:"id"`
	MenuCode     string  `json:"menu_code"`
	MenuName     string  `json:"menu_name"`
	Icon         *string `json:"icon"`
	SortOrder    int32   `json:"sort_order"`
	IsActive     bool    `json:"is_active"`
	ParentMenuID uint64  `json:"parent_menu_id,omitempty"`
	Path         string  `json:"path,omitempty"`
}

type ParentMenuResult struct {
	MenuResult
	SubMenus []MenuResult `json:"sub_menus" gorm:"-"`
}
