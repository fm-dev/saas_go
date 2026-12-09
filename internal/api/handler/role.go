package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"saas-go/internal/application/dto"
	"saas-go/internal/application/ports"
	"saas-go/internal/application/service/response"
	domainerrors "saas-go/internal/domain/errors"

	"github.com/gin-gonic/gin"
)

type Role struct {
	mutations ports.RoleMutations
	log       *slog.Logger
}

func NewRole(mutations ports.RoleMutations, log *slog.Logger) *Role {
	return &Role{mutations: mutations, log: log}
}

func (h *Role) Create(c *gin.Context) {
	var body dto.CreateRoleInput
	if !bindJSON(c, &body, "INVALID_ROLE_BODY") {
		return
	}
	role, err := h.mutations.Create(c.Request.Context(), body)
	h.writeResult(c, role, err)
}

func (h *Role) GrantParentMenu(c *gin.Context) {
	var body dto.GrantParentMenuInput
	if !bindJSON(c, &body, "INVALID_ROLE_GRANT_BODY") {
		return
	}
	grant, err := h.mutations.GrantParentMenu(c.Request.Context(), body)
	h.writeResult(c, grant, err)
}

func (h *Role) writeResult(c *gin.Context, data any, err error) {
	switch {
	case err == nil:
		response.Data(c, http.StatusCreated, data)
	case errors.Is(err, domainerrors.ErrInvalidRoleFields), errors.Is(err, domainerrors.ErrInvalidRoleDescription):
		response.Error(c, http.StatusBadRequest, "INVALID_ROLE_DATA", err.Error())
	case errors.Is(err, domainerrors.ErrInvalidRoleGrant):
		response.Error(c, http.StatusBadRequest, "INVALID_ROLE_GRANT", err.Error())
	case errors.Is(err, domainerrors.ErrRoleNotFound):
		response.Error(c, http.StatusNotFound, "ROLE_NOT_FOUND", err.Error())
	case errors.Is(err, domainerrors.ErrParentMenuNotFound):
		response.Error(c, http.StatusNotFound, "PARENT_MENU_NOT_FOUND", err.Error())
	case errors.Is(err, domainerrors.ErrRoleCodeExists):
		response.Error(c, http.StatusConflict, "ROLE_CODE_EXISTS", err.Error())
	case errors.Is(err, domainerrors.ErrRoleGrantExists):
		response.Error(c, http.StatusConflict, "ROLE_GRANT_EXISTS", err.Error())
	default:
		h.log.ErrorContext(c.Request.Context(), "role mutation failed", "error", err)
		response.Error(c, http.StatusInternalServerError, "ROLE_MUTATION_FAILED", "internal server error")
	}
}
