package repository

import (
	"strings"

	"lumini-hub/api.core/internal/domain"
	"lumini-hub/common/utils"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// GeographyRepository dá acesso a país, estado e cidade, criados sob demanda na consulta de CEP e no cadastro de cidades
type GeographyRepository interface {
	EnsureCountry(country domain.Country) (*domain.Country, error)
	EnsureState(state domain.State) (*domain.State, error)
	EnsureCity(city domain.City) (*domain.City, error)
	LockState(stateID uint) error
	FindCityByIBGECode(code string) (*domain.City, error)
	FindCityByName(stateID uint, name string) (*domain.City, error)
	FindCitiesByFilter(filter domain.CityFilterRequest, pagination *utils.Pagination) ([]domain.City, error)
	CreateCity(city *domain.City) error
	UpdateCity(city *domain.City) error
	FindExistingCityIDs(ids []uint) (map[uint]bool, error)
}

// GormGeographyRepository implementa GeographyRepository usando GORM
type GormGeographyRepository struct {
	db *gorm.DB
}

// NewGeographyRepository cria um novo repository de geografia
func NewGeographyRepository(db *gorm.DB) GeographyRepository {
	return &GormGeographyRepository{db: db}
}

// ensure devolve o registro com aquele código, criando-o se faltar. Duas consultas simultâneas não
// duplicam nem falham: quem perde a corrida não insere nada (ON CONFLICT DO NOTHING, que espera a outra
// transação terminar) e lê o registro criado pela outra.
func ensure[T any](db *gorm.DB, codeColumn clause.Column, code string, record *T) (*T, error) {
	byCode := clause.Eq{Column: codeColumn, Value: code}

	var found []T
	if err := db.Where(byCode).Limit(1).Find(&found).Error; err != nil {
		return nil, err
	}
	if len(found) > 0 {
		return &found[0], nil
	}
	if err := db.Omit(clause.Associations).Clauses(clause.OnConflict{DoNothing: true}).Create(record).Error; err != nil {
		return nil, err
	}
	var saved T
	if err := db.Where(byCode).First(&saved).Error; err != nil {
		return nil, err
	}
	return &saved, nil
}

// EnsureCountry devolve o país com o código Bacen informado, criando-o se ainda não existir
func (r *GormGeographyRepository) EnsureCountry(country domain.Country) (*domain.Country, error) {
	return ensure(r.db, clause.Column{Name: "bacen_code"}, country.BacenCode, &country)
}

// EnsureState devolve o estado com o código IBGE informado, criando-o se ainda não existir
func (r *GormGeographyRepository) EnsureState(state domain.State) (*domain.State, error) {
	return ensure(r.db, clause.Column{Name: "ibge_code"}, state.IBGECode, &state)
}

// EnsureCity devolve a cidade com o código IBGE e o nome informados por uma fonte oficial (a consulta de
// CEP), criando-a se ainda não existir. Uma cidade cadastrada à mão com o mesmo nome no estado recebe o
// código e o nome oficiais. Se o código estava numa cidade de outro nome (digitado errado), ela só o perde:
// nunca é renomeada, porque pode haver endereços ligados a ela. Precisa rodar numa transação.
func (r *GormGeographyRepository) EnsureCity(city domain.City) (*domain.City, error) {
	if err := r.LockState(city.StateID); err != nil {
		return nil, err
	}

	owner, err := r.FindCityByIBGECode(city.IBGECode)
	if err != nil {
		return nil, err
	}
	if owner != nil {
		if utils.FoldText(owner.Name) == utils.FoldText(city.Name) {
			return owner, nil
		}
		owner.IBGECode = ""
		if err := r.UpdateCity(owner); err != nil {
			return nil, err
		}
	}

	existing, err := r.FindCityByName(city.StateID, city.Name)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		existing.IBGECode = city.IBGECode
		existing.Name = city.Name
		return existing, r.UpdateCity(existing)
	}
	return &city, r.CreateCity(&city)
}

// LockState trava a linha do estado até o fim da transação. Toda criação de cidade passa por aqui antes de
// procurar pelo nome: a comparação sem acento é feita em Go, então não há índice único no banco para
// impedir que dois cadastros simultâneos dupliquem a cidade.
func (r *GormGeographyRepository) LockState(stateID uint) error {
	var ids []uint
	return r.db.Model(&domain.State{}).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", stateID).Pluck("id", &ids).Error
}

// FindCityByIBGECode busca uma cidade pelo código IBGE (nil se não existir)
func (r *GormGeographyRepository) FindCityByIBGECode(code string) (*domain.City, error) {
	if code == "" {
		return nil, nil
	}
	var found []domain.City
	if err := r.db.Preload("State").Where("ibge_code = ?", code).Limit(1).Find(&found).Error; err != nil || len(found) == 0 {
		return nil, err
	}
	return &found[0], nil
}

// FindCityByName busca uma cidade do estado pelo nome, sem diferenciar acentos, maiúsculas e espaços a
// mais (nil se não existir)
func (r *GormGeographyRepository) FindCityByName(stateID uint, name string) (*domain.City, error) {
	var cities []domain.City
	if err := r.db.Preload("State").Where("state_id = ?", stateID).Order("id").Find(&cities).Error; err != nil {
		return nil, err
	}
	wanted := utils.FoldText(name)
	for i := range cities {
		if utils.FoldText(cities[i].Name) == wanted {
			return &cities[i], nil
		}
	}
	return nil, nil
}

// cityNameSearch compara o nome sem acentos e em minúsculas, como o utils.FoldText. O translate vem antes
// do lower porque, conforme o idioma do banco, o lower não converte letras acentuadas.
const cityNameSearch = "lower(translate(name, " +
	"'ÁÀÂÃÄÉÈÊËÍÌÎÏÓÒÔÕÖÚÙÛÜÇÑáàâãäéèêëíìîïóòôõöúùûüçñ', " +
	"'AAAAAEEEEIIIIOOOOOUUUUCNaaaaaeeeeiiiiooooouuuucn')) LIKE ?"

// FindCitiesByFilter busca cidades por parte do nome e por UF, com paginação, em ordem de nome
func (r *GormGeographyRepository) FindCitiesByFilter(filter domain.CityFilterRequest, pagination *utils.Pagination) ([]domain.City, error) {
	query := r.db.Model(&domain.City{})
	if term := utils.FoldText(filter.Search); term != "" {
		query = query.Where(cityNameSearch, "%"+likeEscaper.Replace(term)+"%")
	}
	if uf := strings.ToUpper(strings.TrimSpace(filter.UF)); uf != "" {
		query = query.Where("state_id IN (SELECT id FROM state WHERE uf = ? AND deleted_at IS NULL)", uf)
	}

	query, err := utils.Paginate(&domain.City{}, pagination, query)
	if err != nil {
		return nil, err
	}
	var cities []domain.City
	// O id desempata cidades de mesmo nome em estados diferentes, para a paginação não repetir nem pular.
	err = query.Order("id").Preload("State").Find(&cities).Error
	return cities, err
}

// CreateCity grava uma cidade nova, sem tocar no estado associado
func (r *GormGeographyRepository) CreateCity(city *domain.City) error {
	return r.db.Omit(clause.Associations).Create(city).Error
}

// UpdateCity grava as alterações de uma cidade, sem tocar no estado associado
func (r *GormGeographyRepository) UpdateCity(city *domain.City) error {
	return r.db.Omit(clause.Associations).Save(city).Error
}

// FindExistingCityIDs diz quais dos IDs informados são de cidades cadastradas
func (r *GormGeographyRepository) FindExistingCityIDs(ids []uint) (map[uint]bool, error) {
	existing := map[uint]bool{}
	if len(ids) == 0 {
		return existing, nil
	}
	var found []uint
	if err := r.db.Model(&domain.City{}).Where("id IN ?", ids).Pluck("id", &found).Error; err != nil {
		return nil, err
	}
	for _, id := range found {
		existing[id] = true
	}
	return existing, nil
}
