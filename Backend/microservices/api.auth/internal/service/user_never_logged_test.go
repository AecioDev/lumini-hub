package service

import (
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"lumini-hub/api.auth/internal/domain"
	"lumini-hub/api.auth/internal/validator"
	"lumini-hub/common/config"
	"lumini-hub/common/utils"

	"gorm.io/gorm"
)

// CFG-088: corrigir ou excluir quem nunca entrou (precisa de Postgres: sem TEST_DATABASE_URL o teste é ignorado).

func criaConvidado(t *testing.T, svc *UserService, role domain.Role) *domain.ApiUser {
	t.Helper()
	req := pedidoDeUsuario(role)
	req.SendInvite = true
	created, err := svc.CreateUser(req, "ADMIN", "admin", solicitante)
	if err != nil {
		t.Fatalf("criar: %v", err)
	}
	return created
}

func TestUsername_SoMudaAntesDoPrimeiroAcesso(t *testing.T) {
	svc, reset, mailer, db, role := novoServicoDeUsuario(t)
	created := criaConvidado(t, svc, role)

	updated, err := svc.UpdateUser(created.ID, domain.UpdateUserRequest{Username: "Novo.Usuario"}, "ADMIN")
	if err != nil || updated.Username != "Novo.Usuario" {
		t.Fatalf("troca só de maiúsculas: %+v, %v", updated, err)
	}
	if err := reset.ResetPassword(mailer.convites[0].Token, "minha-senha-1"); err != nil {
		t.Errorf("trocar o nome não invalida o convite: %v", err)
	}
	if _, err := svc.UpdateUser(created.ID, domain.UpdateUserRequest{Username: "ab"}, "ADMIN"); err == nil {
		t.Error("menos de 3 caracteres deveria falhar")
	}

	db.Model(&domain.User{}).Where("id = ?", created.ID).Update("last_login", time.Now())
	_, err = svc.UpdateUser(created.ID, domain.UpdateUserRequest{Username: "outro"}, "ADMIN")
	if err == nil || !strings.Contains(err.Error(), "depois do primeiro acesso") {
		t.Errorf("quem já entrou não troca o nome: %v", err)
	}
	if _, err := svc.UpdateUser(created.ID, domain.UpdateUserRequest{Username: "Novo.Usuario", Name: "Outro Nome"}, "ADMIN"); err != nil {
		t.Errorf("o mesmo nome não é troca: %v", err)
	}
	var user domain.User
	db.First(&user, created.ID)
	if user.LastLogin == nil || user.Username != "Novo.Usuario" || user.Name != "Outro Nome" {
		t.Errorf("edição inesperada: %+v", user)
	}
}

func TestExclusao_SoDeQuemNuncaEntrouEPermiteRecadastrar(t *testing.T) {
	svc, reset, mailer, db, role := novoServicoDeUsuario(t)

	// Excluir e recadastrar o mesmo nome e e-mail, duas vezes seguidas.
	for i := 0; i < 2; i++ {
		created := criaConvidado(t, svc, role)
		if err := svc.DeleteUser(created.ID, "ADMIN"); err != nil {
			t.Fatalf("excluir %d: %v", i, err)
		}
		var open int64
		db.Model(&domain.PasswordResetToken{}).Where("user_id = ? AND used_at IS NULL", created.ID).Count(&open)
		if open != 0 {
			t.Errorf("links abertos de um excluído: %d", open)
		}
		if err := reset.ResetPassword(mailer.convites[len(mailer.convites)-1].Token, "minha-senha-1"); !errors.Is(err, ErrInvalidResetToken) {
			t.Errorf("o link de um excluído não funciona: %v", err)
		}
		if err := svc.DeleteUser(created.ID, "ADMIN"); !errors.Is(err, utils.ErrNotFound) {
			t.Errorf("excluir de novo: %v", err)
		}
	}

	created := criaConvidado(t, svc, role)
	db.Model(&domain.User{}).Where("id = ?", created.ID).Update("last_login", time.Now())
	if err := svc.DeleteUser(created.ID, "ADMIN"); !errors.Is(err, ErrUserHasLoggedIn) {
		t.Errorf("quem já entrou não é excluído: %v", err)
	}
}

func TestEmUso_IgnoraMaiusculas(t *testing.T) {
	svc, _, _, db, role := novoServicoDeUsuario(t)
	criaConvidado(t, svc, role)

	dup := domain.CreateUserRequest{Username: "NOVO.usuario", Name: "X", Email: "NOVO@exemplo.com", RoleID: role.ID, SendInvite: true}
	_, err := svc.CreateUser(dup, "ADMIN", "admin", solicitante)
	var errs validator.ValidationErrors
	if !errors.As(err, &errs) {
		t.Fatalf("cadastro em conflito: %v", err)
	}
	if fields := errs.FieldMessages(); fields["username"] != "nome de usuário já está em uso" || fields["email"] != "email já está em uso" {
		t.Fatalf("erros por campo: %v", fields)
	}

	// Conflito que já existia: editar outro campo continua possível.
	antigo := domain.User{Username: "Novo.Usuario", Name: "Antigo", Email: "Novo@exemplo.com", RoleID: role.ID, IsActive: true}
	if err := db.Create(&antigo).Error; err != nil {
		t.Fatal(err)
	}
	same := domain.UpdateUserRequest{Username: "Novo.Usuario", Email: "Novo@exemplo.com", Name: "Renomeado"}
	if _, err := svc.UpdateUser(antigo.ID, same, "ADMIN"); err != nil {
		t.Errorf("editar quem já está em conflito: %v", err)
	}
}

func TestSimultaneos_UmSoCadastroEUmSoLinkAberto(t *testing.T) {
	svc, _, _, db, role := novoServicoDeUsuario(t)
	svc.mailer.(*PasswordResetService).dispatch = func(func()) {}

	var wg sync.WaitGroup
	for _, name := range []string{"maria", "Maria", "MARIA", "mAria"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req := domain.CreateUserRequest{Username: name, Name: "Maria", Email: name + "@exemplo.com", RoleID: role.ID, SendInvite: true}
			_, _ = svc.CreateUser(req, "ADMIN", "admin", solicitante)
		}()
	}
	wg.Wait()
	var users []domain.User
	db.Find(&users)
	if len(users) != 1 {
		t.Fatalf("cadastros simultâneos: %d usuários", len(users))
	}

	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := svc.ResendInvite(users[0].ID, "ADMIN", "admin", solicitante); err != nil {
				t.Errorf("reenvio: %v", err)
			}
		}()
	}
	wg.Wait()
	var open int64
	db.Model(&domain.PasswordResetToken{}).Where("user_id = ? AND used_at IS NULL", users[0].ID).Count(&open)
	if open != 1 {
		t.Errorf("links abertos: %d", open)
	}
}

// A conta é excluída (ou renomeada) entre a conferência da senha e a gravação do último acesso.
func TestLogin_ContaMudadaNoMeioNaoEntra(t *testing.T) {
	for nome, sql := range map[string]string{
		"excluida":  "UPDATE users SET deleted_at = now() WHERE id = ?",
		"renomeada": "UPDATE users SET username = 'outro' WHERE id = ?",
	} {
		t.Run(nome, func(t *testing.T) {
			svc, _, _, db, role := novoServicoDeUsuario(t)
			req := pedidoDeUsuario(role)
			req.Password = "senha-inicial"
			created, err := svc.CreateUser(req, "ADMIN", "admin", solicitante)
			if err != nil {
				t.Fatal(err)
			}
			done := false
			err = db.Callback().Query().After("gorm:query").Register("test:muda_conta", func(tx *gorm.DB) {
				if done || tx.Statement.Table != "users" || tx.Error != nil {
					return
				}
				done = true
				if err := db.Exec(sql, created.ID).Error; err != nil {
					t.Error(err)
				}
			})
			if err != nil {
				t.Fatal(err)
			}

			response, err := NewAuthService(db, &config.Config{}).Login("novo.usuario", "senha-inicial")
			var failure *LoginFailure
			if response != nil || !errors.As(err, &failure) || !errors.Is(err, ErrInvalidCredentials) {
				t.Fatalf("o login deveria ser recusado: %v, %v", response, err)
			}
		})
	}
}

func TestRefresh_SessaoAnteriorAoCadastroNaoVale(t *testing.T) {
	svc, _, _, db, role := novoServicoDeUsuario(t)
	created := criaConvidado(t, svc, role)
	db.Model(&domain.User{}).Where("id = ?", created.ID).UpdateColumn("created_at", time.Now().Add(time.Hour))

	cfg := &config.Config{}
	cfg.JWT.Secret = "segredo-de-teste"
	cfg.JWT.RefreshTokenExp = time.Hour
	token, err := utils.GenerateRefreshToken(1, "novo.usuario", cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewAuthService(db, cfg).RefreshToken(token); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("sessão de um cadastro anterior com o mesmo nome: %v", err)
	}
}

// A sessão de um excluído não renova em quem recebeu o nome depois; quem entrou depois da exclusão continua renovando.
func TestRefresh_NomeDeExcluido(t *testing.T) {
	svc, _, _, db, role := novoServicoDeUsuario(t)
	if err := db.AutoMigrate(&domain.MenuItem{}, &domain.UserMenuFavorite{}); err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`CREATE TABLE companies (id serial, parent_id bigint, legal_name text, trade_name text,
		logo_file bytea, is_active boolean, deleted_at timestamptz)`).Error; err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{}
	cfg.JWT.Secret = "segredo-de-teste"
	cfg.JWT.AccessTokenExp = time.Hour
	cfg.JWT.RefreshTokenExp = time.Hour
	auth := NewAuthService(db, cfg)

	// Conta mais antiga que a sessão, que depois recebe o nome do excluído.
	antiga := domain.User{Username: "antiga", Name: "Antiga", Email: "antiga@exemplo.com", RoleID: role.ID, IsActive: true}
	if err := db.Create(&antiga).Error; err != nil {
		t.Fatal(err)
	}
	db.Model(&antiga).UpdateColumn("created_at", time.Now().Add(-time.Hour))
	excluido := criaConvidado(t, svc, role)
	sessao, err := utils.GenerateRefreshToken(excluido.ID, "novo.usuario", cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.DeleteUser(excluido.ID, "ADMIN"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UpdateUser(antiga.ID, domain.UpdateUserRequest{Username: "Novo.Usuario"}, "ADMIN"); err != nil {
		t.Fatal(err)
	}
	if _, err := auth.RefreshToken(sessao); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("a sessão do excluído não vale para a conta renomeada: %v", err)
	}

	// Sessão emitida depois da exclusão (o IssuedAt só tem segundos: por isso a exclusão é recuada).
	db.Unscoped().Model(&domain.User{}).Where("id = ?", excluido.ID).UpdateColumn("deleted_at", time.Now().Add(-time.Minute))
	nova, err := utils.GenerateRefreshToken(antiga.ID, "Novo.Usuario", cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := auth.RefreshToken(nova); err != nil {
		t.Errorf("quem recebeu o nome continua renovando: %v", err)
	}
}
