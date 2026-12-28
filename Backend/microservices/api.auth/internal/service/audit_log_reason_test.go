package service

import (
	"testing"

	"lumini-hub/common/database"
)

// A API devolve o motivo da falha de login dentro de details.
func TestApiAuditLog_Reason(t *testing.T) {
	item := apiAuditLogFromModel(database.SystemLog{
		Action:  "LOGIN_FAILED /api/auth/login",
		Details: database.JSONB{"reason": "unknown_user", "status": float64(401), "user_agent": "teste"},
	})
	if len(item.Details) != 1 || item.Details["reason"] != "unknown_user" || item.Status != 401 || item.Username != "" {
		t.Errorf("veio %+v", item)
	}
}
