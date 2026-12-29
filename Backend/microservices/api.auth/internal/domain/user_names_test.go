package domain

import (
	"fmt"
	"strings"
	"testing"

	"github.com/gin-gonic/gin/binding"
)

func TestParseUserNameIDs(t *testing.T) {
	cem := make([]string, MaxUserNameIDs)
	for i := range cem {
		cem[i] = fmt.Sprint(i + 1)
	}
	lista := strings.Join(cem, ",")
	for raw, quer := range map[string]int{"3": 1, "3,5": 2, "3,5,3,3": 2, lista: 100, lista + ",1,100": 100} {
		ids, err := ParseUserNameIDs(raw)
		if err != nil || len(ids) != quer {
			t.Errorf("%.20q: %d ids, erro %v; quer %d", raw, len(ids), err, quer)
		}
	}
	for _, raw := range []string{"", "0", "-1", "+1", "1.5", "a", "3,", "3,,5", " 3", "99999999999999999999", lista + ",101"} {
		if _, err := ParseUserNameIDs(raw); err == nil {
			t.Errorf("%.20q deveria ser recusado", raw)
		}
	}
}

func TestAuditLogFilterRequest_EntityID(t *testing.T) {
	aceitos := []AuditLogFilterRequest{{}, {EntityType: "customers"}, {EntityType: "customers", EntityID: "1"},
		{EntityType: "customers", EntityID: strings.Repeat("9", 20)}}
	for _, req := range aceitos {
		if err := binding.Validator.ValidateStruct(req); err != nil {
			t.Errorf("%+v deveria ser aceito: %v", req, err)
		}
	}
	recusados := []AuditLogFilterRequest{{EntityID: "1"}}
	for _, id := range []string{"a", "-1", "+1", "1.5", "1 ", "1%", strings.Repeat("9", 21)} {
		recusados = append(recusados, AuditLogFilterRequest{EntityType: "customers", EntityID: id})
	}
	for _, req := range recusados {
		if err := binding.Validator.ValidateStruct(req); err == nil {
			t.Errorf("%+v deveria ser recusado", req)
		}
	}
}
