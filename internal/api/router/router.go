package router

import (
	"context"
	"database/sql"
	"log/slog"
	"net/http"
	"time"

	"saas-go/internal/api/handler"
	"saas-go/internal/api/middleware"
	"saas-go/internal/application/service/response"

	"github.com/gin-gonic/gin"
)

func New(users *handler.User, menus *handler.Menu, roles *handler.Role, db *sql.DB, log *slog.Logger, accessLog gin.HandlerFunc) *gin.Engine {
	router := gin.New()
	router.HandleMethodNotAllowed = true
	router.Use(accessLog, middleware.Recovery(log))

	router.NoRoute(func(c *gin.Context) {
		response.Error(c, http.StatusNotFound, "ROUTE_NOT_FOUND", "route not found")
	})
	router.NoMethod(func(c *gin.Context) {
		response.Error(c, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
	})
	router.GET("/health", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), time.Second)
		defer cancel()
		if err := db.PingContext(ctx); err != nil {
			response.Error(c, http.StatusServiceUnavailable, "DATABASE_UNAVAILABLE", "database unavailable")
			return
		}
		response.Data(c, http.StatusOK, gin.H{"status": "ok"})
	})

	api := router.Group("/api/v1")
	api.GET("/users", users.List)
	api.POST("/users/register", users.Register)
	api.GET("/users/:userID/menus", menus.ListForUser)
	api.GET("/parent-menus", menus.ListParents)
	api.GET("/parent-menus/:parentID/sub-menus", menus.ListSubs)
	api.POST("/parent-menus", menus.CreateParent)
	api.POST("/parent-menus/:parentID/sub-menus", menus.CreateSub)
	api.POST("/roles", roles.Create)
	api.POST("/role-parent-menus", roles.GrantParentMenu)
	return router
}
