package handlers

import (
	"encoding/json"
	"errors"
	"net/http/httptest"
	"testing"

	"lumini-hub/api.core/internal/service"
	"lumini-hub/common/mail"
	"lumini-hub/common/utils"

	"github.com/gin-gonic/gin"
)

// O motivo da falha de rede chega inteiro à resposta, sem virar o texto de erro de banco e sem o detalhe técnico.
func TestEmail_MotivoDeRedeNaResposta(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const reason = "não foi possível conectar ao servidor de e-mail smtp.exemplo.com:587"

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	replyMailError(c, "Erro ao enviar", &service.MailSendError{Err: &mail.NetworkError{
		Reason: reason, Cause: errors.New("dial tcp 10.0.0.1:587: connection refused"),
	}})

	var resp utils.Response
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if w.Code != 502 || resp.Error != reason {
		t.Errorf("%d %q", w.Code, resp.Error)
	}
}
