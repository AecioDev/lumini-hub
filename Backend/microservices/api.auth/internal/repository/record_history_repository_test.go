package repository

import (
	"fmt"
	"testing"

	"lumini-hub/api.auth/internal/domain"
	"lumini-hub/common/database"
	"lumini-hub/common/testutil"
	"lumini-hub/common/utils"
)

// Precisam de Postgres: sem TEST_DATABASE_URL são ignorados.
func TestAuditLogHistoricoDeUmRegistro(t *testing.T) {
	db := testutil.OpenTestDB(t)
	if err := db.AutoMigrate(&domain.Permission{}, &domain.Role{}, &domain.User{}, &database.SystemLog{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	after := func(id int) database.JSONB { return database.JSONB{"after": map[string]any{"id": id}} }
	logs := []database.SystemLog{
		{Action: "POST /api/customers", EntityType: "customers", Details: after(1)},                // antigo, sem entity_id
		{Action: "POST /api/customers", EntityType: "customers", Details: after(12)},               // outro registro
		{Action: "POST /api/suppliers", EntityType: "suppliers", Details: after(1)},                // outro tipo
		{Action: "PUT /api/customers/:id", EntityType: "customers", EntityID: "1"},                 //
		{Action: "PUT /api/customers/:id", EntityType: "customers", EntityID: "12"},                //
		{Action: "DELETE /api/customers/:id", EntityType: "customers", EntityID: "1"},              //
		{Action: "POST /api/customers", EntityType: "customers", EntityID: "3", Details: after(3)}, // novo
		{Action: "POST /api/customers/algo/test", EntityType: "customers", Details: after(1)},      // não é cadastro
	}
	for i := range logs {
		if err := db.Create(&logs[i]).Error; err != nil {
			t.Fatalf("log: %v", err)
		}
	}

	repo := NewAuditLogRepository(db)
	for id, quer := range map[string][]uint{
		"1": {logs[5].ID, logs[3].ID, logs[0].ID},
		"3": {logs[6].ID},
	} {
		pagination := utils.PaginationFromFilter(nil, nil, "", nil, "id")
		got, err := repo.FindAllFiltered(&pagination, domain.InGetAuditLogsFilters{EntityType: "customers", EntityID: id}, "DEVELOP")
		if err != nil {
			t.Fatalf("FindAllFiltered: %v", err)
		}
		var ids []uint
		for _, entry := range got {
			ids = append(ids, entry.ID)
		}
		if fmt.Sprint(ids) != fmt.Sprint(quer) {
			t.Errorf("registro %s: %v, quer %v", id, ids, quer)
		}
	}
}

func TestUserFindNamesByIDs(t *testing.T) {
	db := testutil.OpenTestDB(t)
	if err := db.AutoMigrate(&domain.Permission{}, &domain.Role{}, &domain.User{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	admin, develop := domain.Role{Name: "ADMIN"}, domain.Role{Name: utils.RoleDeveloper}
	for _, role := range []*domain.Role{&admin, &develop} {
		if err := db.Create(role).Error; err != nil {
			t.Fatalf("role: %v", err)
		}
	}
	ana := domain.User{Username: "ana", Name: "Ana", Email: "ana@x.com", RoleID: admin.ID}
	dev := domain.User{Username: "dev", Name: "Dev", Email: "dev@x.com", RoleID: develop.ID}
	for _, u := range []*domain.User{&ana, &dev} {
		if err := db.Create(u).Error; err != nil {
			t.Fatalf("user: %v", err)
		}
	}
	repo := NewUserRepository(db)
	if err := repo.Delete(ana.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}

	got, err := repo.FindNamesByIDs([]uint{ana.ID, dev.ID, 9999}, utils.RoleDeveloper)
	if err != nil {
		t.Fatalf("FindNamesByIDs: %v", err)
	}
	quer := []domain.UserNameRecord{{ID: ana.ID, Name: "Ana", Deleted: true}, {ID: dev.ID, Name: "Dev", IsDeveloper: true}}
	if fmt.Sprint(got) != fmt.Sprint(quer) {
		t.Errorf("= %+v, quer %+v", got, quer)
	}
}
