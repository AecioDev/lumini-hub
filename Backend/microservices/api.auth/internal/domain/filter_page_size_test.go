package domain

import (
	"testing"

	"github.com/gin-gonic/gin/binding"
)

// O binding dos filtros não recusa tamanho de página: quem ajusta é o utils.Paginate (CFG-073).
func TestFilterRequests_PageSizeForaDoLimiteNaoEhRecusado(t *testing.T) {
	for _, size := range []int{-1, 0, 100, 101, 1000} {
		for _, filter := range []any{
			UserFilterRequest{PageSize: &size},
			PermissionFilterRequest{PageSize: &size},
			AuditLogFilterRequest{PageSize: &size},
		} {
			if err := binding.Validator.ValidateStruct(filter); err != nil {
				t.Errorf("%T com page_size=%d: %v", filter, size, err)
			}
		}
	}
}
