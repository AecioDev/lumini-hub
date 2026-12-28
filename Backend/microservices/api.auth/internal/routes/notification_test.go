package routes

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"lumini-hub/api.auth/internal/domain"
	"lumini-hub/common/config"
	"lumini-hub/common/middlewares"
	"lumini-hub/common/testutil"
	"lumini-hub/common/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func notificationRouter(db *gorm.DB) (*gin.Engine, *config.Config) {
	cfg := &config.Config{}
	cfg.JWT.Secret = "segredo-de-teste"
	cfg.JWT.AccessTokenExp = time.Hour
	cfg.JWT.RefreshTokenExp = time.Hour
	gin.SetMode(gin.TestMode)
	router := gin.New()
	SetupRoutes(router.Group("/api"), db, cfg)
	return router, cfg
}

func TestNotificacoes_SemSessaoEh401(t *testing.T) {
	router, _ := notificationRouter(nil)
	for _, route := range []string{"GET /api/notifications", "GET /api/notifications/unread-count",
		"PUT /api/notifications/1/read", "PUT /api/notifications/read-all"} {
		var method, url string
		for i := range route {
			if route[i] == ' ' {
				method, url = route[:i], route[i+1:]
				break
			}
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(method, url, nil))
		if w.Code != http.StatusUnauthorized {
			t.Errorf("%s sem sessão: %d", route, w.Code)
		}
	}
}

// Precisa de Postgres: sem TEST_DATABASE_URL o teste é ignorado.
func TestNotificacoes_CadaUmSoEnxergaAsSuas(t *testing.T) {
	db := testutil.OpenTestDB(t)
	if err := db.AutoMigrate(&domain.Permission{}, &domain.Role{}, &domain.User{}, &domain.Notification{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	role := domain.Role{Name: "DEVELOP"}
	if err := db.Create(&role).Error; err != nil {
		t.Fatal(err)
	}
	users := []domain.User{}
	for _, name := range []string{"ana", "bia"} {
		user := domain.User{Username: name, Name: name, Email: name + "@exemplo.com", RoleID: role.ID, IsActive: true, PasswordHash: "x"}
		if err := db.Create(&user).Error; err != nil {
			t.Fatal(err)
		}
		users = append(users, user)
	}
	ana, bia := users[0], users[1]
	create := func(userID uint, title string) domain.Notification {
		n := domain.Notification{UserID: userID, Type: "teste", Level: "info", Title: title}
		if err := db.Create(&n).Error; err != nil {
			t.Fatal(err)
		}
		return n
	}
	antiga := create(ana.ID, "antiga")
	create(ana.ID, "nova")
	daBia := create(bia.ID, "da bia")

	middlewares.InitPermissionChecker(db)
	router, cfg := notificationRouter(db)
	token, err := utils.GenerateAccessToken(ana.ID, ana.Username, role.ID, role.Name, cfg)
	if err != nil {
		t.Fatal(err)
	}
	call := func(method, url string, status int, data any) {
		t.Helper()
		req := httptest.NewRequest(method, url, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("%s %s: %d %s", method, url, w.Code, w.Body.String())
		}
		if data != nil {
			if err := json.Unmarshal(w.Body.Bytes(), &struct {
				Data any `json:"data"`
			}{data}); err != nil {
				t.Fatal(err)
			}
		}
	}
	count := func() int64 {
		var c domain.ApiUnreadCount
		call("GET", "/api/notifications/unread-count", 200, &c)
		return c.Count
	}

	var list domain.ApiNotificationListPaginated
	call("GET", "/api/notifications?limit=500&sort=title&order=asc", 200, &list)
	if len(list.Notifications) != 2 || list.Notifications[0].Title != "nova" || list.Pagination.TotalRows != 2 || list.Pagination.Limit != utils.MaxPageSize {
		t.Fatalf("lista inesperada: %+v", list)
	}
	if count() != 2 {
		t.Fatal("deveria contar só as duas dela")
	}

	url := func(id uint) string { return "/api/notifications/" + strconv.Itoa(int(id)) + "/read" }
	call("PUT", url(daBia.ID), 404, nil)
	call("PUT", url(999999), 404, nil)
	call("PUT", url(antiga.ID), 200, nil)
	var first, second domain.Notification
	db.First(&first, antiga.ID)
	call("PUT", url(antiga.ID), 200, nil)
	db.First(&second, antiga.ID)
	if first.ReadAt == nil || !first.ReadAt.Equal(*second.ReadAt) || count() != 1 {
		t.Errorf("marcar de novo não muda a data: %v %v", first.ReadAt, second.ReadAt)
	}
	call("PUT", "/api/notifications/read-all", 200, nil)
	if count() != 0 {
		t.Error("deveria zerar")
	}
	var other domain.Notification
	db.First(&other, daBia.ID)
	if other.ReadAt != nil {
		t.Error("ler todas não alcança as de outro usuário")
	}
}
