package routes

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"lumini-hub/api.auth/internal/domain"
	"lumini-hub/common/config"
	"lumini-hub/common/database"
	"lumini-hub/common/middlewares"
	"lumini-hub/common/testutil"
	"lumini-hub/common/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Entrar, falhar e sair pelas rotas reais (precisa de Postgres: sem TEST_DATABASE_URL o teste é ignorado).
func sessionAuditSetup(t *testing.T) (*gorm.DB, *gin.Engine) {
	t.Helper()
	db := testutil.OpenTestDB(t)
	if err := db.AutoMigrate(&domain.Permission{}, &domain.Role{}, &domain.User{}, &domain.MenuItem{},
		&domain.UserMenuFavorite{}, &database.SystemLog{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	// A tabela é do api.core: aqui só o que o login consulta.
	if err := db.Exec(`CREATE TABLE companies (id serial PRIMARY KEY, parent_id int, trade_name text,
		legal_name text, logo_file bytea, is_active boolean DEFAULT true, deleted_at timestamptz)`).Error; err != nil {
		t.Fatal(err)
	}
	role := domain.Role{Name: "ADMIN"}
	if err := db.Create(&role).Error; err != nil {
		t.Fatal(err)
	}
	hash, err := utils.HashPassword("senha-correta")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"ana", "bia"} {
		user := domain.User{Username: name, Name: name, Email: name + "@exemplo.com", RoleID: role.ID, IsActive: true, PasswordHash: hash}
		if err := db.Create(&user).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Model(&domain.User{}).Where("username = ?", "bia").Update("is_active", false).Error; err != nil {
		t.Fatal(err)
	}

	cfg := &config.Config{}
	cfg.JWT.Secret = "segredo-de-teste"
	cfg.JWT.AccessTokenExp = time.Hour
	cfg.JWT.RefreshTokenExp = time.Hour

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(middlewares.LoggerMiddleware(db, router))
	SetupRoutes(router.Group("/api"), db, cfg)
	return db, router
}

func post(router *gin.Engine, path, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

// waitLogs espera a gravação em segundo plano e um pouco mais, para pegar registro a mais.
func waitLogs(t *testing.T, db *gorm.DB, want int) []database.SystemLog {
	t.Helper()
	var logs []database.SystemLog
	for i := 0; i < 100; i++ {
		if err := db.Order("id").Find(&logs).Error; err != nil {
			t.Fatal(err)
		}
		if len(logs) >= want {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	time.Sleep(200 * time.Millisecond)
	if err := db.Order("id").Find(&logs).Error; err != nil {
		t.Fatal(err)
	}
	if len(logs) != want {
		t.Fatalf("esperava %d registros, veio %d: %+v", want, len(logs), logs)
	}
	return logs
}

func TestAuditoriaDeSessao(t *testing.T) {
	db, router := sessionAuditSetup(t)
	written := 0
	check := func(action, username, reason string) {
		t.Helper()
		written++
		entry := waitLogs(t, db, written)[written-1]
		details, _ := json.Marshal(entry.Details)
		got, _ := entry.Details["username"].(string)
		gotReason, _ := entry.Details["reason"].(string)
		if entry.Action != action || entry.EntityType != "auth" || entry.EntityID != "" || got != username ||
			gotReason != reason || (entry.UserID != nil) != (username != "") {
			t.Errorf("%s: %+v %s", action, entry, details)
		}
		for _, typed := range []string{"senha-", "digitado", "@exemplo.com"} {
			if strings.Contains(string(details), typed) {
				t.Errorf("%s: texto digitado no registro: %s", action, details)
			}
		}
	}
	login := func(user, password string) *httptest.ResponseRecorder {
		return post(router, "/api/auth/login", `{"username":"`+user+`","password":"`+password+`"}`)
	}

	w := login("ana", "senha-correta")
	if w.Code != http.StatusOK {
		t.Fatalf("login: %d %s", w.Code, w.Body)
	}
	cookies := w.Result().Cookies()
	check("LOGIN /api/auth/login", "ana", "")

	login("ANA@exemplo.com", "senha-correta")
	check("LOGIN /api/auth/login", "ana", "")
	login("ana", "senha-errada")
	check("LOGIN_FAILED /api/auth/login", "ana", "invalid_password")
	login("digitado", "senha-errada")
	check("LOGIN_FAILED /api/auth/login", "", "unknown_user")
	login("bia", "senha-correta")
	check("LOGIN_FAILED /api/auth/login", "bia", "inactive_user")

	if w := post(router, "/api/auth/logout", "", cookies...); w.Code != http.StatusOK {
		t.Fatalf("logout: %d %s", w.Code, w.Body)
	}
	check("LOGOUT /api/auth/logout", "ana", "")

	// Nada disto gera registro.
	post(router, "/api/auth/login", `{"username":"ana"}`)
	post(router, "/api/auth/logout", "")
	post(router, "/api/auth/refresh-token", "", cookies...)
	waitLogs(t, db, written)
}

func TestAuditoriaDeSessao_FalhaAoGravarNaoImpede(t *testing.T) {
	db, router := sessionAuditSetup(t)
	if err := db.Migrator().DropTable(&database.SystemLog{}); err != nil {
		t.Fatal(err)
	}
	w := post(router, "/api/auth/login", `{"username":"ana","password":"senha-correta"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("login: %d %s", w.Code, w.Body)
	}
	if out := post(router, "/api/auth/logout", "", w.Result().Cookies()...); out.Code != http.StatusOK {
		t.Errorf("logout: %d %s", out.Code, out.Body)
	}
	time.Sleep(200 * time.Millisecond) // deixa as gravações falharem antes de o schema ser apagado
}
