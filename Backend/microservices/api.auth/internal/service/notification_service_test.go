package service

import (
	"errors"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"lumini-hub/api.auth/internal/domain"
	"lumini-hub/api.auth/internal/repository"
	"lumini-hub/common/utils"
)

// Notificações sem banco: repositórios falsos, só com o que cada teste usa.

type repoDeNotificacaoFalso struct {
	repository.NotificationRepository
	criadas []domain.Notification
	err     error
}

func (r *repoDeNotificacaoFalso) Create(n *domain.Notification) error {
	if r.err != nil {
		return r.err
	}
	r.criadas = append(r.criadas, *n)
	return nil
}

type repoDeUsuarioFalso struct {
	repository.UserRepository
	user domain.User
}

func (r repoDeUsuarioFalso) FindByID(uint) (*domain.User, error) { return &r.user, nil }

type roleSemDevelop struct{ repository.RoleRepository }

func (roleSemDevelop) FindByName(string) (*domain.Role, error) { return nil, nil }

type conviteFalso struct {
	mailErr, err error
}

func (c conviteFalso) IssueInvite(_ domain.User, _ string, onFailure func(error)) error {
	if c.err == nil && c.mailErr != nil {
		onFailure(c.mailErr)
	}
	return c.err
}

func (c conviteFalso) SendWelcome(_ domain.User, _ string, _ bool, onFailure func(error)) {
	if c.mailErr != nil {
		onFailure(c.mailErr)
	}
}

func TestNotify_CortaOsTextosERecusaNivelELinkInvalidos(t *testing.T) {
	repo := &repoDeNotificacaoFalso{}
	svc := NewNotificationService(repo)
	valida := domain.NewNotification{UserID: 1, Type: strings.Repeat("t", 60), Level: "info",
		Title: strings.Repeat("ã", 200), Message: strings.Repeat("é", 600), Link: "/settings/users"}
	if err := svc.Notify(valida); err != nil {
		t.Fatal(err)
	}
	n := repo.criadas[0]
	if utf8.RuneCountInString(n.Type) != 50 || utf8.RuneCountInString(n.Title) != 150 ||
		utf8.RuneCountInString(n.Message) != 500 || n.ReadAt != nil {
		t.Errorf("cortes inesperados: %+v", n)
	}

	for nome, muda := range map[string]func(*domain.NewNotification){
		"sem destinatário":   func(n *domain.NewNotification) { n.UserID = 0 },
		"sem assunto":        func(n *domain.NewNotification) { n.Type = " " },
		"sem título":         func(n *domain.NewNotification) { n.Title = "" },
		"nível":              func(n *domain.NewNotification) { n.Level = "urgente" },
		"link externo":       func(n *domain.NewNotification) { n.Link = "https://exemplo.com" },
		"link sem barra":     func(n *domain.NewNotification) { n.Link = "settings" },
		"link com duas":      func(n *domain.NewNotification) { n.Link = "//exemplo.com" },
		"link com contra":    func(n *domain.NewNotification) { n.Link = `/\exemplo.com` },
		"link com tabulação": func(n *domain.NewNotification) { n.Link = "/\t/exemplo.com" },
		"link grande":        func(n *domain.NewNotification) { n.Link = "/" + strings.Repeat("a", 255) },
	} {
		pedido := valida
		muda(&pedido)
		if err := svc.Notify(pedido); !errors.Is(err, ErrInvalidNotification) {
			t.Errorf("%s: deveria recusar, veio %v", nome, err)
		}
	}
	if len(repo.criadas) != 1 {
		t.Errorf("pedido recusado não grava: %d", len(repo.criadas))
	}
}

func TestMotivoDoEmail_NaoCarregaSenhaTokenNemEndereco(t *testing.T) {
	motivo := safeEmailFailureReason("recusado: senha Segredo#123, token "+strings.Repeat("Ab1_", 11)+
		" em https://erp.exemplo.com/reset-password?token=abc", "Segredo#123")
	for _, proibido := range []string{"Segredo#123", "Ab1_Ab1_", "http", "token=abc"} {
		if strings.Contains(motivo, proibido) {
			t.Errorf("o motivo não pode conter %q: %s", proibido, motivo)
		}
	}
	if got := safeEmailFailureReason("O e-mail do sistema não está configurado.", ""); got != "o e-mail do sistema não está configurado" {
		t.Errorf("motivo inesperado: %s", got)
	}
}

func TestReenvio_AvisaSoQuemPediuQuandoOEmailFalha(t *testing.T) {
	user := domain.User{Name: strings.Repeat("N", 100), IsActive: true}
	casos := []struct {
		nome    string
		mailer  conviteFalso
		avisos  int
		repoErr error
	}{
		{"e-mail enviado", conviteFalso{}, 0, nil},
		{"e-mail recusado", conviteFalso{mailErr: errors.New("recusado: " + strings.Repeat("x ", 400))}, 1, nil},
		{"link não gerado", conviteFalso{err: errors.New("ERRO (SQLSTATE 08006)")}, 1, nil},
		{"a notificação também falha", conviteFalso{mailErr: errors.New("falhou")}, 0, errors.New("sem tabela")},
	}
	for _, tc := range casos {
		repo := &repoDeNotificacaoFalso{err: tc.repoErr}
		svc := NewUserService(repoDeUsuarioFalso{user: user}, roleSemDevelop{}, nil, tc.mailer, NewNotificationService(repo))
		err := svc.ResendInvite(5, "ADMIN", "admin", 42)

		// A falha do envio não volta na resposta (é em segundo plano); só a de gerar o link.
		if !errors.Is(err, tc.mailer.err) {
			t.Errorf("%s: a resposta não muda por causa do aviso: %v", tc.nome, err)
		}
		if len(repo.criadas) != tc.avisos {
			t.Fatalf("%s: %d avisos, esperava %d", tc.nome, len(repo.criadas), tc.avisos)
		}
		if tc.avisos == 0 {
			continue
		}
		n := repo.criadas[0]
		if n.UserID != 42 || n.Type != "user_email_failed" || n.Level != "warning" || n.Title != "E-mail não enviado" ||
			n.Link != "/settings/users" || !strings.Contains(n.Message, user.Name) ||
			!strings.HasSuffix(n.Message, `Use "Reenviar convite" na tela de Usuários.`) || strings.Contains(n.Message, "SQLSTATE") {
			t.Errorf("%s: aviso inesperado: %+v", tc.nome, n)
		}
	}
}

func TestLista_AOrdemEhFixaEVazioNaoViraNull(t *testing.T) {
	repo := &repoDeListaFalso{}
	list, err := NewNotificationService(repo).List(7, utils.Pagination{Page: 1, Limit: 20, Sort: "title", Order: "asc"})
	if err != nil {
		t.Fatal(err)
	}
	if repo.userID != 7 || repo.pagination.Sort != "id" || repo.pagination.Order != "desc" || list.Notifications == nil {
		t.Errorf("inesperado: %+v %+v", repo, list)
	}
}

type repoDeListaFalso struct {
	repository.NotificationRepository
	userID     uint
	pagination utils.Pagination
}

func (r *repoDeListaFalso) FindByUser(userID uint, p *utils.Pagination) ([]domain.Notification, error) {
	r.userID, r.pagination = userID, *p
	return []domain.Notification{{ID: 1, CreatedAt: time.Now()}}[:0], nil
}

// Com banco: quem cadastra é avisado quando o e-mail do novo usuário não sai, e ninguém mais.
func TestCadastro_FalhaNoEmailAvisaSoQuemCadastrou(t *testing.T) {
	svc, _, mailer, db, role := novoServicoDeUsuario(t)

	ok := pedidoDeUsuario(role)
	ok.SendInvite = true
	if _, err := svc.CreateUser(ok, "ADMIN", "admin", solicitante); err != nil {
		t.Fatal(err)
	}
	var count int64
	db.Model(&domain.Notification{}).Count(&count)
	if count != 0 {
		t.Fatalf("e-mail enviado não gera aviso (%d)", count)
	}

	mailer.err = errors.New("não configurado: senha-inicial-9")
	req := domain.CreateUserRequest{Username: "outro", Name: "Outro", Email: "outro@exemplo.com", RoleID: role.ID, Password: "senha-inicial-9"}
	if _, err := svc.CreateUser(req, "ADMIN", "admin", solicitante); err != nil {
		t.Fatal(err)
	}
	var avisos []domain.Notification
	db.Find(&avisos)
	if len(avisos) != 1 || avisos[0].UserID != solicitante || strings.Contains(avisos[0].Message, "senha-inicial-9") {
		t.Errorf("avisos inesperados: %+v", avisos)
	}
}

func TestCadastro_NotificacaoComFalhaNaoImpedeOUsuario(t *testing.T) {
	svc, _, mailer, db, role := novoServicoDeUsuario(t)
	if err := db.Migrator().DropTable(&domain.Notification{}); err != nil {
		t.Fatal(err)
	}
	mailer.err = errors.New("falhou")
	req := pedidoDeUsuario(role)
	req.SendInvite = true
	created, err := svc.CreateUser(req, "ADMIN", "admin", solicitante)
	if err != nil || created.ID == 0 {
		t.Fatalf("o cadastro não depende do aviso: %+v %v", created, err)
	}
}
