package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"saas-go/internal/application/dto"
	"saas-go/internal/application/ports"
	"saas-go/internal/application/service/response"
	domainerrors "saas-go/internal/domain/errors"

	"github.com/gin-gonic/gin"
)

type Menu struct {
	mutations ports.MenuMutations
	queries   ports.MenuQueries
	log       *slog.Logger
}

func NewMenu(mutations ports.MenuMutations, queries ports.MenuQueries, log *slog.Logger) *Menu {
	return &Menu{mutations: mutations, queries: queries, log: log}
}

func (h *Menu) ListParents(c *gin.Context) {
	menus, err := h.queries.ListParents(c.Request.Context())
	h.writeList(c, menus, err)
}

func (h *Menu) ListSubs(c *gin.Context) {
	id, ok := parentMenuID(c)
	if !ok {
		return
	}
	menus, err := h.queries.ListSubs(c.Request.Context(), id)
	h.writeList(c, menus, err)
}

func (h *Menu) writeList(c *gin.Context, menus []dto.MenuResult, err error) {
	switch {
	case err == nil:
		response.Data(c, http.StatusOK, menus)
	case errors.Is(err, domainerrors.ErrParentMenuNotFound):
		response.Error(c, http.StatusNotFound, "PARENT_MENU_NOT_FOUND", err.Error())
	default:
		h.log.ErrorContext(c.Request.Context(), "list menus failed", "error", err)
		response.Error(c, http.StatusInternalServerError, "MENU_LIST_FAILED", "internal server error")
	}
}

func (h *Menu) ListForUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("userID"), 10, 64)
	if err != nil || id == 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_USER_ID", "user ID must be a positive integer")
		return
	}
	ctx := c.Request.Context()
	menus, err := h.queries.ListForUser(ctx, id)
	switch {
	case err == nil:
		response.Data(c, http.StatusOK, menus)
	case errors.Is(err, domainerrors.ErrMenuUserNotFound):
		response.Error(c, http.StatusNotFound, "USER_NOT_FOUND", err.Error())
	default:
		h.log.ErrorContext(ctx, "list user menus failed", "error", err)
		response.Error(c, http.StatusInternalServerError, "MENU_LIST_FAILED", "internal server error")
	}
}

func (h *Menu) CreateParent(c *gin.Context) {
	var body dto.CreateMenuInput
	if !bindJSON(c, &body, "INVALID_MENU_BODY") {
		return
	}
	menu, err := h.mutations.CreateParent(c.Request.Context(), body)
	h.writeResult(c, menu, err)
}

func (h *Menu) CreateSub(c *gin.Context) {
	id, ok := parentMenuID(c)
	if !ok {
		return
	}
	var body dto.CreateSubMenuInput
	if !bindJSON(c, &body, "INVALID_MENU_BODY") {
		return
	}
	menu, err := h.mutations.CreateSub(c.Request.Context(), id, body)
	h.writeResult(c, menu, err)
}

func parentMenuID(c *gin.Context) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param("parentID"), 10, 64)
	if err != nil || id == 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_PARENT_MENU_ID", "parent menu ID must be a positive integer")
		return 0, false
	}
	return id, true
}

func bindJSON(c *gin.Context, body any, invalidBodyCode string) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
	if err := c.ShouldBindJSON(body); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			response.Error(c, http.StatusRequestEntityTooLarge, "BODY_TOO_LARGE", "request body exceeds 1 MiB")
		} else {
			response.Error(c, http.StatusBadRequest, invalidBodyCode, "send a valid JSON object")
		}
		return false
	}
	return true
}

func (h *Menu) writeResult(c *gin.Context, menu dto.MenuResult, err error) {
	switch {
	case err == nil:
		response.Data(c, http.StatusCreated, menu)
	case errors.Is(err, domainerrors.ErrInvalidMenuFields),
		errors.Is(err, domainerrors.ErrInvalidMenuIcon),
		errors.Is(err, domainerrors.ErrInvalidMenuPath):
		response.Error(c, http.StatusBadRequest, "INVALID_MENU_DATA", err.Error())
	case errors.Is(err, domainerrors.ErrParentMenuNotFound):
		response.Error(c, http.StatusNotFound, "PARENT_MENU_NOT_FOUND", err.Error())
	case errors.Is(err, domainerrors.ErrMenuCodeExists):
		response.Error(c, http.StatusConflict, "MENU_CODE_EXISTS", err.Error())
	default:
		h.log.ErrorContext(c.Request.Context(), "create menu failed", "error", err)
		response.Error(c, http.StatusInternalServerError, "MENU_CREATION_FAILED", "internal server error")
	}
}
