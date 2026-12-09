package router

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"saas-go/internal/api/handler"
	"saas-go/internal/application/dto"
	"saas-go/internal/application/service/mutations"
	"saas-go/internal/domain/entity"
	domainerrors "saas-go/internal/domain/errors"

	"github.com/gin-gonic/gin"
)

type menuTestRepository struct {
	parent entity.ParentMenu
	sub    entity.SubMenu
}

func (r *menuTestRepository) ListForUser(_ context.Context, userID uint64) ([]dto.ParentMenuResult, error) {
	if userID != 7 {
		return nil, domainerrors.ErrMenuUserNotFound
	}
	return []dto.ParentMenuResult{{
		MenuResult: dto.MenuResult{ID: 3, MenuCode: "settings"},
		SubMenus:   []dto.MenuResult{},
	}}, nil
}

func TestListUserMenus(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	menus := handler.NewMenu(nil, &menuTestRepository{}, log)
	engine := New(handler.NewUser(nil, nil, log), menus, nil, log, func(c *gin.Context) { c.Next() })
	for _, tc := range []struct {
		id     string
		status int
	}{
		{"7", http.StatusOK},
		{"8", http.StatusNotFound},
		{"0", http.StatusBadRequest},
	} {
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/users/"+tc.id+"/menus", nil))
		if rec.Code != tc.status {
			t.Fatalf("user %s: got %d, want %d: %s", tc.id, rec.Code, tc.status, rec.Body.String())
		}
		if tc.status == http.StatusOK && !strings.Contains(rec.Body.String(), `"sub_menus":[]`) {
			t.Fatalf("expected empty submenu array: %s", rec.Body.String())
		}
	}
}

func (r *menuTestRepository) CreateParent(_ context.Context, menu entity.ParentMenu) (uint64, error) {
	r.parent = menu
	return 7, nil
}

func (r *menuTestRepository) CreateSub(_ context.Context, menu entity.SubMenu) (uint64, error) {
	if menu.ParentMenuID != 7 {
		return 0, domainerrors.ErrParentMenuNotFound
	}
	r.sub = menu
	return 8, nil
}

func TestCreateMenus(t *testing.T) {
	repo := &menuTestRepository{}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	menus := handler.NewMenu(mutations.NewMenu(repo), nil, log)
	engine := New(handler.NewUser(nil, nil, log), menus, nil, log, func(c *gin.Context) { c.Next() })

	post := func(path, body string, wantStatus int) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		if rec.Code != wantStatus {
			t.Fatalf("POST %s returned %d, want %d: %s", path, rec.Code, wantStatus, rec.Body.String())
		}
	}

	post("/api/v1/parent-menus", `{"menu_code":"settings","menu_name":"Settings","is_active":false}`, http.StatusCreated)
	if repo.parent.MenuCode != "settings" || repo.parent.IsActive {
		t.Fatalf("unexpected parent sent to repository: %+v", repo.parent)
	}

	const subBody = `{"menu_code":"profiles","menu_name":"Profiles","path":"/settings/profiles"}`
	post("/api/v1/parent-menus/7/sub-menus", subBody, http.StatusCreated)
	if repo.sub.ParentMenuID != 7 || !repo.sub.IsActive || repo.sub.Path != "/settings/profiles" {
		t.Fatalf("unexpected submenu sent to repository: %+v", repo.sub)
	}
	post("/api/v1/parent-menus/9/sub-menus", subBody, http.StatusNotFound)
	post("/api/v1/parent-menus/0/sub-menus", subBody, http.StatusBadRequest)
}
