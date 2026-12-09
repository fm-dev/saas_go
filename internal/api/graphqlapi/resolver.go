package graphqlapi

import (
	"context"
	"errors"
	"log/slog"
	"math"
	"strconv"
	"time"
	"unicode/utf8"

	"saas-go/internal/application/dto"
	"saas-go/internal/application/ports"
	domainerrors "saas-go/internal/domain/errors"

	gql "github.com/graph-gophers/graphql-go"
)

type Resolver struct {
	UserQueries   ports.UserQueries
	UserMutations ports.UserMutations
	MenuQueries   ports.MenuQueries
	MenuMutations ports.MenuMutations
	RoleMutations ports.RoleMutations
	Log           *slog.Logger
}

type user struct {
	ID       gql.ID
	Username string
	FullName string
	RoleCode *string
}

type userListItem struct {
	user
	CreatedAt string
	UpdatedAt *string
}

type userPage struct {
	Items    []userListItem
	Page     int32
	PageSize int32
	Total    string
}

type menu struct {
	ID           gql.ID
	MenuCode     string
	MenuName     string
	Icon         *string
	SortOrder    int32
	IsActive     bool
	ParentMenuID *gql.ID
	Path         *string
	SubMenus     []menu
}

type role struct {
	ID          gql.ID
	RoleCode    string
	RoleName    string
	Description *string
	IsActive    bool
}

type roleParentMenu struct {
	ID           gql.ID
	RoleID       gql.ID
	ParentMenuID gql.ID
}

func (r *Resolver) User(ctx context.Context, args struct{ ID gql.ID }) (user, error) {
	id, err := parseID(args.ID, "id")
	if err != nil {
		return user{}, err
	}
	result, err := r.UserQueries.GetByID(ctx, id)
	return mapUser(result), r.resolveError(ctx, "user", err)
}

func (r *Resolver) Users(ctx context.Context, args struct {
	Page, PageSize int32
	Status         *bool
	Filter         *string
}) (userPage, error) {
	page, size := int(args.Page), int(args.PageSize)
	filter := ""
	if args.Filter != nil {
		filter = *args.Filter
	}
	if page < 1 || size < 1 || size > 100 || page-1 > math.MaxInt/size || utf8.RuneCountInString(filter) > 150 {
		return userPage{}, apiError{Message: "provide page (at least 1) and pageSize (1 to 100), with optional filter up to 150 characters", Code: "BAD_USER_INPUT"}
	}
	result, err := r.UserQueries.GetAllUserData(ctx, dto.UserListInput{
		Page: page, PageSize: size, Status: args.Status, Filter: filter,
	})
	if err != nil {
		return userPage{}, r.resolveError(ctx, "users", err)
	}
	items := make([]userListItem, 0, len(result.Items))
	for _, row := range result.Items {
		item := userListItem{user: mapUser(row.UserSummary), CreatedAt: row.CreatedAt.Format(time.RFC3339Nano)}
		if row.UpdatedAt != nil {
			date := row.UpdatedAt.Format(time.RFC3339Nano)
			item.UpdatedAt = &date
		}
		items = append(items, item)
	}
	return userPage{Items: items, Page: args.Page, PageSize: args.PageSize, Total: strconv.FormatInt(result.Total, 10)}, nil
}

func (r *Resolver) UserMenus(ctx context.Context, args struct{ UserID gql.ID }) ([]menu, error) {
	id, err := parseID(args.UserID, "userId")
	if err != nil {
		return nil, err
	}
	rows, err := r.MenuQueries.ListForUser(ctx, id)
	if err != nil {
		return nil, r.resolveError(ctx, "userMenus", err)
	}
	menus := make([]menu, 0, len(rows))
	for _, row := range rows {
		item := mapMenu(row.MenuResult)
		item.SubMenus = mapMenus(row.SubMenus)
		menus = append(menus, item)
	}
	return menus, nil
}

func (r *Resolver) ParentMenus(ctx context.Context) ([]menu, error) {
	rows, err := r.MenuQueries.ListParents(ctx)
	if err != nil {
		return nil, r.resolveError(ctx, "parentMenus", err)
	}
	return mapMenus(rows), nil
}

func (r *Resolver) SubMenus(ctx context.Context, args struct{ ParentMenuID gql.ID }) ([]menu, error) {
	id, err := parseID(args.ParentMenuID, "parentMenuId")
	if err != nil {
		return nil, err
	}
	rows, err := r.MenuQueries.ListSubs(ctx, id)
	if err != nil {
		return nil, r.resolveError(ctx, "subMenus", err)
	}
	return mapMenus(rows), nil
}

func (r *Resolver) Login(ctx context.Context, args struct{ Input dto.LoginInput }) (user, error) {
	result, err := r.UserMutations.Login(ctx, args.Input)
	return mapUser(result), r.resolveError(ctx, "login", err)
}

func (r *Resolver) RegisterUser(ctx context.Context, args struct{ Input dto.RegisterUserInput }) (user, error) {
	result, err := r.UserMutations.Register(ctx, args.Input)
	return mapUser(result), r.resolveError(ctx, "registerUser", err)
}

func (r *Resolver) UpdateUserRole(ctx context.Context, args struct {
	UserID   gql.ID
	RoleCode string
}) (user, error) {
	id, err := parseID(args.UserID, "userId")
	if err != nil {
		return user{}, err
	}
	result, err := r.UserMutations.UpdateRole(ctx, id, args.RoleCode)
	return mapUser(result), r.resolveError(ctx, "updateUserRole", err)
}

type menuInput struct {
	MenuCode  string
	MenuName  string
	Icon      *string
	SortOrder *int32
	IsActive  *bool
}

func (input menuInput) dto() dto.CreateMenuInput {
	value := dto.CreateMenuInput{MenuCode: input.MenuCode, MenuName: input.MenuName, Icon: input.Icon, IsActive: input.IsActive}
	if input.SortOrder != nil {
		value.SortOrder = *input.SortOrder
	}
	return value
}

func (r *Resolver) CreateParentMenu(ctx context.Context, args struct{ Input menuInput }) (menu, error) {
	result, err := r.MenuMutations.CreateParent(ctx, args.Input.dto())
	return mapMenu(result), r.resolveError(ctx, "createParentMenu", err)
}

func (r *Resolver) CreateSubMenu(ctx context.Context, args struct {
	ParentMenuID gql.ID
	Input        struct {
		menuInput
		Path string
	}
}) (menu, error) {
	id, err := parseID(args.ParentMenuID, "parentMenuId")
	if err != nil {
		return menu{}, err
	}
	result, err := r.MenuMutations.CreateSub(ctx, id, dto.CreateSubMenuInput{
		CreateMenuInput: args.Input.menuInput.dto(), Path: args.Input.Path,
	})
	return mapMenu(result), r.resolveError(ctx, "createSubMenu", err)
}

func (r *Resolver) CreateRole(ctx context.Context, args struct{ Input dto.CreateRoleInput }) (role, error) {
	result, err := r.RoleMutations.Create(ctx, args.Input)
	return role{
		ID: toID(result.ID), RoleCode: result.RoleCode, RoleName: result.RoleName,
		Description: result.Description, IsActive: result.IsActive,
	}, r.resolveError(ctx, "createRole", err)
}

func (r *Resolver) GrantParentMenu(ctx context.Context, args struct{ RoleID, ParentMenuID gql.ID }) (roleParentMenu, error) {
	roleID, err := parseID(args.RoleID, "roleId")
	if err != nil {
		return roleParentMenu{}, err
	}
	parentID, err := parseID(args.ParentMenuID, "parentMenuId")
	if err != nil {
		return roleParentMenu{}, err
	}
	result, err := r.RoleMutations.GrantParentMenu(ctx, dto.GrantParentMenuInput{RoleID: roleID, ParentMenuID: parentID})
	return roleParentMenu{ID: toID(result.ID), RoleID: toID(result.RoleID), ParentMenuID: toID(result.ParentMenuID)},
		r.resolveError(ctx, "grantParentMenu", err)
}

func mapUser(row dto.UserSummary) user {
	return user{ID: toID(row.ID), Username: row.Username, FullName: row.FullName, RoleCode: row.RoleCode}
}

func mapMenus(rows []dto.MenuResult) []menu {
	menus := make([]menu, 0, len(rows))
	for _, row := range rows {
		menus = append(menus, mapMenu(row))
	}
	return menus
}

func mapMenu(row dto.MenuResult) menu {
	item := menu{
		ID: toID(row.ID), MenuCode: row.MenuCode, MenuName: row.MenuName, Icon: row.Icon,
		SortOrder: row.SortOrder, IsActive: row.IsActive, SubMenus: []menu{},
	}
	if row.ParentMenuID != 0 {
		id := toID(row.ParentMenuID)
		item.ParentMenuID = &id
		item.Path = &row.Path
	}
	return item
}

func toID(id uint64) gql.ID {
	return gql.ID(strconv.FormatUint(id, 10))
}

func parseID(id gql.ID, field string) (uint64, error) {
	value, err := strconv.ParseUint(string(id), 10, 64)
	if err != nil || value == 0 {
		return 0, apiError{Message: field + " must be a positive integer ID", Code: "BAD_USER_INPUT"}
	}
	return value, nil
}

type apiError struct {
	Message string
	Code    string
}

func (e apiError) Error() string { return e.Message }

func (e apiError) Extensions() map[string]any { return map[string]any{"code": e.Code} }

func (r *Resolver) resolveError(ctx context.Context, operation string, err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, domainerrors.ErrInvalidCredentials):
		return apiError{Message: err.Error(), Code: "UNAUTHENTICATED"}
	case errors.Is(err, domainerrors.ErrInvalidUsername), errors.Is(err, domainerrors.ErrInvalidFullName),
		errors.Is(err, domainerrors.ErrInvalidEmail), errors.Is(err, domainerrors.ErrInvalidPassword),
		errors.Is(err, domainerrors.ErrInvalidMenuFields), errors.Is(err, domainerrors.ErrInvalidMenuIcon),
		errors.Is(err, domainerrors.ErrInvalidMenuPath), errors.Is(err, domainerrors.ErrInvalidRoleFields),
		errors.Is(err, domainerrors.ErrInvalidRoleDescription), errors.Is(err, domainerrors.ErrInvalidRoleGrant),
		errors.Is(err, domainerrors.ErrInvalidRoleCode):
		return apiError{Message: err.Error(), Code: "BAD_USER_INPUT"}
	case errors.Is(err, domainerrors.ErrUserExists):
		return apiError{Message: err.Error(), Code: "USER_ALREADY_EXISTS"}
	case errors.Is(err, domainerrors.ErrMenuCodeExists):
		return apiError{Message: err.Error(), Code: "MENU_CODE_EXISTS"}
	case errors.Is(err, domainerrors.ErrRoleCodeExists):
		return apiError{Message: err.Error(), Code: "ROLE_CODE_EXISTS"}
	case errors.Is(err, domainerrors.ErrRoleGrantExists):
		return apiError{Message: err.Error(), Code: "ROLE_GRANT_EXISTS"}
	case errors.Is(err, domainerrors.ErrMenuUserNotFound), errors.Is(err, domainerrors.ErrUserNotFound):
		return apiError{Message: err.Error(), Code: "USER_NOT_FOUND"}
	case errors.Is(err, domainerrors.ErrParentMenuNotFound):
		return apiError{Message: err.Error(), Code: "PARENT_MENU_NOT_FOUND"}
	case errors.Is(err, domainerrors.ErrRoleNotFound):
		return apiError{Message: err.Error(), Code: "ROLE_NOT_FOUND"}
	default:
		r.Log.ErrorContext(ctx, "GraphQL resolver failed", "operation", operation, "error", err)
		return apiError{Message: "internal server error", Code: "INTERNAL_SERVER_ERROR"}
	}
}
