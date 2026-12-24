package service

import (
	"fmt"

	"lumini-hub/api.core/internal/domain"
	"lumini-hub/api.core/internal/repository"
	"lumini-hub/api.core/internal/validator"
	"lumini-hub/common/utils"
)

// CityService gerencia a lista e o cadastro à mão de cidades
type CityService struct {
	uow repository.UnitOfWork
}

// NewCityService cria um novo serviço de cidades recebendo o Unit of Work
func NewCityService(uow repository.UnitOfWork) *CityService {
	return &CityService{uow: uow}
}

// GetCitiesByFilter busca cidades por parte do nome e por UF, paginadas e em ordem de nome
func (s *CityService) GetCitiesByFilter(filter domain.CityFilterRequest) (*domain.ApiCityListPaginated, error) {
	pagination := utils.PaginationFromFilter(filter.PageNo, filter.PageSize, "name", nil, "name")
	cities, err := s.uow.Geography().FindCitiesByFilter(filter, &pagination)
	if err != nil {
		return nil, err
	}
	dtos := make([]domain.ApiCity, 0, len(cities))
	for _, city := range cities {
		dtos = append(dtos, domain.ApiCityFromModel(city))
	}
	return &domain.ApiCityListPaginated{City: dtos, Pagination: *utils.ApiPaginationFromModel(&pagination)}, nil
}

// CreateCity cadastra uma cidade, com o estado e o país se faltarem. Se já houver uma cidade com o mesmo
// nome no estado, devolve a existente (created = false), completando o código IBGE se ela não tiver.
func (s *CityService) CreateCity(req domain.CreateCityRequest) (dto *domain.ApiCity, created bool, err error) {
	req = validator.NormalizeCityRequest(req)
	if err := validator.ValidateCity(req); err != nil {
		return nil, false, err
	}

	var city *domain.City
	err = s.uow.Execute(func(uow repository.UnitOfWork) error {
		geography := uow.Geography()
		state, err := ensureBrazilianState(uow, req.UF)
		if err != nil {
			return err
		}
		if err := geography.LockState(state.ID); err != nil {
			return err
		}

		owner, err := geography.FindCityByIBGECode(req.IBGECode)
		if err != nil {
			return err
		}
		if err := validator.ValidateCityCodeOwner(req, owner); err != nil {
			return err
		}

		city, err = geography.FindCityByName(state.ID, req.Name)
		if err != nil {
			return err
		}
		if city == nil {
			created = true
			city = &domain.City{Name: req.Name, IBGECode: req.IBGECode, StateID: state.ID, State: *state}
			return geography.CreateCity(city)
		}
		if city.IBGECode == "" && req.IBGECode != "" {
			city.IBGECode = req.IBGECode
			return geography.UpdateCity(city)
		}
		return nil
	})
	if err != nil {
		return nil, false, err
	}

	result := domain.ApiCityFromModel(*city)
	return &result, created, nil
}

// ensureBrazilianState devolve o estado da sigla informada, criando-o (e o país) se ainda não existir
func ensureBrazilianState(uow repository.UnitOfWork, uf string) (*domain.State, error) {
	state, ok := domain.FindBrazilianState(uf)
	if !ok {
		return nil, fmt.Errorf("UF desconhecida: %q", uf)
	}
	country, err := uow.Geography().EnsureCountry(domain.Country{Name: "Brasil", BacenCode: "1058", PhoneCode: "55"})
	if err != nil {
		return nil, err
	}
	return uow.Geography().EnsureState(domain.State{Name: state.Name, UF: state.UF, IBGECode: state.IBGECode, CountryID: country.ID})
}
