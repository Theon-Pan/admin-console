package utils // import "admin-console/internal/utils"
import (
	"admin-console/internal/model"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	MENU_TREE_MAX_DEPTH uint = 10
)

func ConvertToRouters(menuList model.Menus, level uint, parentID int64) (model.Routers, error) {
	if len(menuList) <= 0 {
		return model.Routers{}, fmt.Errorf("No menus defined")
	}

	menuListByParent := make(map[int64]model.Menus)
	for _, menu := range menuList {
		menuListByParent[menu.ParentID] = append(menuListByParent[menu.ParentID], menu)
	}

	var build func(uint, int64) (model.Routers, error)
	build = func(level uint, parentID int64) (model.Routers, error) {
		routerList := make(model.Routers, 0)

		for _, menu := range menuListByParent[parentID] {
			if level >= MENU_TREE_MAX_DEPTH {
				return routerList, fmt.Errorf("Exceeding the max menu tree depth %d, or there is cycle in the menu tree.", MENU_TREE_MAX_DEPTH)
			}
			router := menuToRouter(menu)

			children, err := build(level+1, menu.MenuID)
			if err != nil {
				return routerList, err
			}

			path := ""
			if menu.Path != nil {
				path = *menu.Path
			}
			component := ""
			if menu.Component != nil {
				component = *menu.Component
			}
			icon := ""
			if menu.Icon != nil {
				icon = *menu.Icon
			}
			if len(children) > 0 && menu.MenuType != nil && *menu.MenuType == model.MENU_TYPE_DIR {
				router.AlwaysShow = true
				router.Redirect = "noRedirect"
				router.Children = children
			} else if isMenuFrame(menu) {
				router.Meta = nil

				children := model.Routers{
					{
						Path:      path,
						Component: component,
						Name:      getRouterName(menu),
						Meta: &model.Meta{
							Title:   menu.MenuName,
							Icon:    icon,
							NoCache: !menu.IsCache,
							Link:    path,
						},
					},
				}

				router.Children = children
			} else if menu.ParentID == 0 && isInnerLink(menu) {
				router.Meta = &model.Meta{
					Title: menu.MenuName,
					Icon:  icon,
				}

				children := model.Routers{
					{
						Path:      innerLinkReplaceEach(path),
						Component: model.MENU_COMPONENT_TYPE_INNER_LINK,
						Name:      getRouterName(menu),
						Meta: &model.Meta{
							Title: menu.MenuName,
							Icon:  icon,
							Link:  path,
						},
					},
				}

				router.Children = children
			}
			routerList = append(routerList, router)
		}

		return routerList, nil
	}

	return build(level, parentID)
}

func menuToRouter(menu *model.Menu) *model.Router {
	icon := ""
	if menu.Icon != nil {
		icon = *menu.Icon
	}
	path := ""
	if menu.Path != nil {
		path = *menu.Path
	}

	query := ""
	if menu.Query != nil {
		query = *menu.Query
	}
	isVisible := false
	if menu.Visible != nil {
		if *menu.Visible == "0" {
			isVisible = true
		}
	}
	router := model.Router{
		Name:      getRouterName(menu),
		Hidden:    !isVisible,
		Path:      getRouterPath(menu),
		Component: getComponent(menu),
		Query:     query,
		Meta: &model.Meta{
			Title:   menu.MenuName,
			Icon:    icon,
			NoCache: !menu.IsCache,
			Link:    path,
		},
	}
	return &router
}

func getRouterName(menu *model.Menu) string {
	routerName := ""
	if isMenuFrame(menu) {
		return routerName
	}

	if menu.RouteName != nil && *menu.RouteName != "" {
		routerName = *menu.RouteName
	} else if menu.Path != nil {
		routerName = *menu.Path
	}

	if routerName == "" {
		return routerName
	}
	first, size := utf8.DecodeRuneInString(routerName)
	if first == utf8.RuneError && size == 1 {
		return routerName
	}
	return string(unicode.ToTitle(first)) + routerName[size:]
}

func getRouterPath(menu *model.Menu) string {
	routerPath := ""
	if menu.Path != nil {
		routerPath = *menu.Path
	}

	if menu.ParentID != 0 && isInnerLink(menu) {
		routerPath = innerLinkReplaceEach(routerPath)
	}

	if menu.Path != nil && menu.ParentID == 0 && menu.MenuType != nil && *menu.MenuType == model.MENU_TYPE_DIR && !menu.IsFrame {
		routerPath = "/" + *menu.Path
	} else if isMenuFrame(menu) {
		routerPath = "/"
	}

	return routerPath
}

func innerLinkReplaceEach(path string) string {
	replacer := strings.NewReplacer(
		"http://", "",
		"https://", "",
		"www.", "",
		".", "/",
		":", "/",
	)
	return replacer.Replace(path)
}

func isMenuFrame(menu *model.Menu) bool {
	return (menu.ParentID == 0 && model.MENU_TYPE_MENU == *menu.MenuType && menu.IsFrame == false)
}

func isHttpUrl(path *string) bool {
	return path != nil && (strings.HasPrefix(*path, "http://") || strings.HasPrefix(*path, "https://"))
}
func isInnerLink(menu *model.Menu) bool {
	return !menu.IsFrame && isHttpUrl(menu.Path)
}

func isParentView(menu *model.Menu) bool {
	return menu.ParentID != 0 && menu.MenuType != nil && *menu.MenuType == model.MENU_TYPE_DIR
}
func getComponent(menu *model.Menu) string {
	componentType := model.MENU_COMPONENT_TYPE_LAYOUT
	if menu.Component != nil && *menu.Component != "" && !isMenuFrame(menu) {
		componentType = *menu.Component
	} else if menu.Component != nil && *menu.Component != "" && menu.ParentID != 0 && isInnerLink(menu) {
		componentType = model.MENU_COMPONENT_TYPE_INNER_LINK
	} else if menu.Component != nil && *menu.Component != "" && isParentView(menu) {
		componentType = model.MENU_COMPONENT_TYPE_PARENT_VIEW
	}

	return componentType
}
