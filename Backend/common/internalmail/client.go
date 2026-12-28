// Package internalmail é o cliente das rotas internas de e-mail do api.core: quem precisa mandar e-mail
// (hoje, o api.auth na recuperação de senha) pede ao api.core, que tem a configuração SMTP e os templates.
// A chamada vai direto ao api.core (CORE_SERVICE_URL), sem passar pelo gateway, com um token de serviço.
package internalmail

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"time"

	"lumini-hub/common/config"
	"lumini-hub/common/utils"
)

// Sender pede o envio de e-mails ao api.core. Existe como interface para os testes trocarem a chamada de rede.
type Sender interface {
	SendPasswordReset(ctx context.Context, req PasswordResetRequest) error
	SendUserInvite(ctx context.Context, req UserInviteRequest) error
	SendUserWelcome(ctx context.Context, req UserWelcomeRequest) error
}

// UserWelcomeRequest é o pedido de envio do e-mail com os dados de acesso de um usuário cadastrado com senha
// inicial (sem convite). Password é a senha provisória em texto: só trafega neste pedido, direto entre os
// serviços, e nunca é gravada nem registrada em log.
type UserWelcomeRequest struct {
	To                 string `json:"to"`
	Name               string `json:"name"`
	Username           string `json:"username"`
	Password           string `json:"password"`
	CompanyID          *uint  `json:"company_id"`
	MustChangePassword bool   `json:"must_change_password"`
}

// UserInviteRequest é o pedido de envio do e-mail de convite de um novo usuário. Token é o valor puro (o link
// é montado pelo api.core). InvitedBy é o nome de quem cadastrou, para o texto do e-mail.
type UserInviteRequest struct {
	To          string `json:"to"`
	Name        string `json:"name"`
	Username    string `json:"username"`
	Token       string `json:"token"`
	CompanyID   *uint  `json:"company_id"`
	ExpiresDays int    `json:"expires_days"`
	InvitedBy   string `json:"invited_by"`
}

// PasswordResetRequest é o pedido de envio do e-mail de redefinição de senha. Token é o valor puro (o
// link é montado pelo api.core, que conhece o endereço do sistema).
type PasswordResetRequest struct {
	To             string `json:"to"`
	Name           string `json:"name"`
	Token          string `json:"token"`
	CompanyID      *uint  `json:"company_id"`
	ExpiresMinutes int    `json:"expires_minutes"`
}

// unavailableReason é o que o usuário lê quando não dá para falar com o serviço de e-mail.
const unavailableReason = "o serviço de e-mail está indisponível no momento"

// SendError é a falha de um envio: Error() traz só o motivo, para o usuário (sem nome de serviço, endereço interno
// nem código HTTP). O detalhe técnico vai para o log do servidor, gravado aqui pelo cliente.
type SendError struct {
	Reason string
	Cause  error // erro de rede, quando houver
}

func (e *SendError) Error() string { return e.Reason }
func (e *SendError) Unwrap() error { return e.Cause }

// Client é o Sender de verdade, por HTTP.
type Client struct {
	baseURL string
	caller  string
	cfg     *config.Config
	http    *http.Client
}

// NewClient cria o cliente. caller é o nome do serviço que chama (ex.: "api.auth").
func NewClient(caller string, cfg *config.Config) *Client {
	return &Client{
		baseURL: cfg.Services.CoreURL,
		caller:  caller,
		cfg:     cfg,
		// Maior que o limite de conexão SMTP do api.core (20 s): o erro de lá chega aqui em vez de estourar antes.
		http: &http.Client{Timeout: 30 * time.Second},
	}
}

// SendPasswordReset pede ao api.core o envio do e-mail de redefinição de senha.
func (c *Client) SendPasswordReset(ctx context.Context, req PasswordResetRequest) error {
	return c.post(ctx, "/api/internal/mail/password-reset", req)
}

// SendUserInvite pede ao api.core o envio do e-mail de convite de um novo usuário.
func (c *Client) SendUserInvite(ctx context.Context, req UserInviteRequest) error {
	return c.post(ctx, "/api/internal/mail/user-invite", req)
}

// SendUserWelcome pede ao api.core o envio do e-mail com os dados de acesso (usuário e senha provisória).
func (c *Client) SendUserWelcome(ctx context.Context, req UserWelcomeRequest) error {
	return c.post(ctx, "/api/internal/mail/user-welcome", req)
}

func (c *Client) post(ctx context.Context, path string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	token, err := utils.GenerateServiceToken(c.caller, c.cfg)
	if err != nil {
		return err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.http.Do(httpReq)
	if err != nil {
		log.Printf("[e-mail] %s: api.core indisponível: %v", path, err)
		return &SendError{Reason: unavailableReason, Cause: err}
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}

	var apiResp utils.Response
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	_ = json.Unmarshal(raw, &apiResp)
	log.Printf("[e-mail] %s: api.core recusou o envio (HTTP %d): %s: %s", path, resp.StatusCode, apiResp.Message, apiResp.Error)
	return &SendError{Reason: failureReason(resp.StatusCode, apiResp)}
}

// failureReason escolhe o texto para o usuário: o motivo (error) e, sem ele, a message da resposta. Credencial de
// serviço recusada, rota ausente ou resposta sem texto são problema nosso: para o usuário, serviço indisponível.
func failureReason(status int, resp utils.Response) string {
	switch status {
	case http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound:
		return unavailableReason
	}
	for _, reason := range []string{resp.Error, resp.Message} {
		if reason != "" {
			return reason
		}
	}
	return unavailableReason
}
