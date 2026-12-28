package domain

import (
	"testing"

	"github.com/gin-gonic/gin/binding"
)

// O filtro method aceita as escritas e os eventos de sessão; o resto dá 400.
func TestAuditLogFilterRequest_Method(t *testing.T) {
	for _, method := range []string{"", "POST", "PUT", "PATCH", "DELETE", "LOGIN", "LOGIN_FAILED", "LOGOUT"} {
		if err := binding.Validator.ValidateStruct(AuditLogFilterRequest{Method: method}); err != nil {
			t.Errorf("%q deveria ser aceito: %v", method, err)
		}
	}
	for _, method := range []string{"GET", "login", "LOGIN%", "OUTRO"} {
		if err := binding.Validator.ValidateStruct(AuditLogFilterRequest{Method: method}); err == nil {
			t.Errorf("%q deveria ser recusado", method)
		}
	}
}
