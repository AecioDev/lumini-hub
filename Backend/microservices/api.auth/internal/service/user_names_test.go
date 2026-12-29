package service

import (
	"testing"

	"lumini-hub/api.auth/internal/domain"
	"lumini-hub/api.auth/internal/repository"
	"lumini-hub/common/utils"
)

type repoDeNomesFalso struct{ repository.UserRepository }

func (repoDeNomesFalso) FindNamesByIDs([]uint, string) ([]domain.UserNameRecord, error) {
	return []domain.UserNameRecord{
		{ID: 1, Name: "Ana", Deleted: true},
		{ID: 2, Name: "Dev da Silva", Deleted: true, IsDeveloper: true},
	}, nil
}

func TestGetUserNames_EscondeODevelop(t *testing.T) {
	s := &UserService{userRepo: repoDeNomesFalso{}}
	casos := map[string]domain.ApiUserName{
		"ADMIN":             {ID: 2, Name: "Suporte do sistema"},
		"":                  {ID: 2, Name: "Suporte do sistema"},
		utils.RoleDeveloper: {ID: 2, Name: "Dev da Silva", Deleted: true},
	}
	for role, quer := range casos {
		got, err := s.GetUserNames([]uint{1, 2}, role)
		if err != nil || len(got) != 2 {
			t.Fatalf("%q: %v %v", role, got, err)
		}
		if got[0] != (domain.ApiUserName{ID: 1, Name: "Ana", Deleted: true}) || got[1] != quer {
			t.Errorf("%q: %+v", role, got)
		}
	}
}
