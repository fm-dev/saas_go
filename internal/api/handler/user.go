package handler

import (
	"errors"
	"log/slog"
	"math"
	"net/http"

	"saas-go/internal/application/dto"
	"saas-go/internal/application/ports"
	"saas-go/internal/application/service/request"
	"saas-go/internal/application/service/response"
	userresponse "saas-go/internal/application/service/response/user"
	domainerrors "saas-go/internal/domain/errors"

	"github.com/gin-gonic/gin"
)

type User struct {
	queries   ports.UserQueries
	mutations ports.UserMutations
	log       *slog.Logger
}

func (h *User) Register(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
	var body request.RegisterUserBody
	if err := c.ShouldBindJSON(&body); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			response.Error(c, http.StatusRequestEntityTooLarge, userresponse.CodeBodyTooLarge, "request body exceeds 1 MiB")
			return
		}
		response.Error(c, http.StatusBadRequest, userresponse.CodeInvalidRegistrationBody, "send a JSON object with username, full_name, email, and password")
		return
	}

	ctx := c.Request.Context()
	user, err := h.mutations.Register(ctx, body.Input())
	switch {
	case err == nil:
		response.Data(c, http.StatusCreated, userresponse.FromSummary(user))
	case errors.Is(err, domainerrors.ErrUserExists):
		response.Error(c, http.StatusConflict, userresponse.CodeUserAlreadyExists, err.Error())
	case errors.Is(err, domainerrors.ErrInvalidUsername),
		errors.Is(err, domainerrors.ErrInvalidFullName),
		errors.Is(err, domainerrors.ErrInvalidEmail),
		errors.Is(err, domainerrors.ErrInvalidPassword):
		response.Error(c, http.StatusBadRequest, userresponse.CodeInvalidRegistrationData, err.Error())
	default:
		h.log.ErrorContext(ctx, "register user failed", "error", err)
		response.Error(c, http.StatusInternalServerError, userresponse.CodeRegistrationFailed, "internal server error")
	}
}

func NewUser(queries ports.UserQueries, mutations ports.UserMutations, log *slog.Logger) *User {
	return &User{queries: queries, mutations: mutations, log: log}
}

func (h *User) List(c *gin.Context) {
	var query request.UserListQuery
	if err := c.ShouldBindQuery(&query); err != nil || query.Page-1 > math.MaxInt/query.PageSize {
		response.Error(c, http.StatusBadRequest, userresponse.CodeInvalidListQuery,
			"provide page (at least 1) and pageSize (1 to 100), with optional boolean status and filter up to 150 characters")
		return
	}
	ctx := c.Request.Context()
	result, err := h.queries.GetAllUserData(ctx, dto.UserListInput(query))
	if err != nil {
		h.log.ErrorContext(ctx, "list users failed", "error", err)
		response.Error(c, http.StatusInternalServerError, userresponse.CodeListFailed, "internal server error")
		return
	}
	response.List(c, userresponse.FromList(result.Items), response.Pagination{
		Page: query.Page, PageSize: query.PageSize, Total: result.Total,
	})
}
