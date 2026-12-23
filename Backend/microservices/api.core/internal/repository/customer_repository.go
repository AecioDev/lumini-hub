package repository

import (
	"errors"
	"lumini-hub/api.core/internal/domain"
	commonrepo "lumini-hub/common/repository"
	"lumini-hub/common/utils"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// CustomerRepository define as operações de acesso a dados para clientes
type CustomerRepository interface {
	commonrepo.Repository[domain.Customer]
	FindByID(id uint) (*domain.Customer, error) // Sobrescreve para incluir preloads
	LockByID(id uint) error
	FindByDocument(document string) (*domain.Customer, error)
	FindByFilter(filter domain.CustomerFilterRequest, pagination *utils.Pagination) ([]domain.Customer, error)
	ExistsByDocument(document string) (bool, error)
	ExistsByDocumentExcept(document string, id uint) (bool, error)
}

// GormCustomerRepository implementa CustomerRepository usando GORM e Generics
type GormCustomerRepository struct {
	*commonrepo.GormRepository[domain.Customer]
}

// NewCustomerRepository cria um novo repository de clientes
func NewCustomerRepository(db *gorm.DB) CustomerRepository {
	return &GormCustomerRepository{
		GormRepository: commonrepo.NewGormRepository[domain.Customer](db),
	}
}

// FindByID busca um cliente pelo ID pré-carregando endereços e contatos
func (r *GormCustomerRepository) FindByID(id uint) (*domain.Customer, error) {
	var customer domain.Customer
	err := preloadCustomerLists(r.GetDB()).First(&customer, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &customer, nil
}

// preloadCustomerLists carrega contatos e endereços sempre na ordem de cadastro (sem ORDER BY, o
// Postgres muda a ordem a cada UPDATE).
func preloadCustomerLists(db *gorm.DB) *gorm.DB {
	byID := func(db *gorm.DB) *gorm.DB { return db.Order("id") }
	return db.Preload("Addresses", byID).Preload("Addresses.City.State").Preload("Contacts", byID)
}

// Create grava só a linha do cliente: contatos e endereços são gravados pelos próprios repositórios.
func (r *GormCustomerRepository) Create(customer *domain.Customer) error {
	return r.GetDB().Omit(clause.Associations).Create(customer).Error
}

// Update grava só a linha do cliente. Sem o Omit, o Save regravaria os contatos e endereços que o
// FindByID deixou carregados.
func (r *GormCustomerRepository) Update(customer *domain.Customer) error {
	return r.GetDB().Omit(clause.Associations).Save(customer).Error
}

// LockByID trava a linha do cliente até o fim da transação, para duas edições simultâneas do mesmo
// cliente não misturarem as listas de contatos e endereços.
func (r *GormCustomerRepository) LockByID(id uint) error {
	var ids []uint
	return r.GetDB().Model(&domain.Customer{}).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).Pluck("id", &ids).Error
}

// FindByDocument busca um cliente pelo documento
func (r *GormCustomerRepository) FindByDocument(document string) (*domain.Customer, error) {
	var customer domain.Customer
	err := r.GetDB().Where("document_number = ?", document).First(&customer).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &customer, nil
}

// FindByFilter busca clientes aplicando filtros dinâmicos e paginação
func (r *GormCustomerRepository) FindByFilter(filter domain.CustomerFilterRequest, pagination *utils.Pagination) ([]domain.Customer, error) {
	var customers []domain.Customer

	query := r.GetDB().Model(&domain.Customer{})

	if condition, args := customerSearchCondition(filter.Search); condition != "" {
		query = query.Where(condition, args...)
	}

	// Aplicar filtros dinâmicos se estiverem preenchidos
	if filter.ID != nil && *filter.ID > 0 {
		query = query.Where("id = ?", *filter.ID)
	}
	if filter.FirstName != "" {
		query = query.Where("first_name ILIKE ?", "%"+filter.FirstName+"%")
	}
	if filter.LastName != "" {
		query = query.Where("last_name ILIKE ?", "%"+filter.LastName+"%")
	}
	if filter.PersonType != "" {
		query = query.Where("person_type = ?", filter.PersonType)
	}
	if filter.DocumentNumber != "" {
		query = query.Where("document_number = ?", filter.DocumentNumber)
	}
	if filter.CompanyName != "" {
		query = query.Where("company_name ILIKE ?", "%"+filter.CompanyName+"%")
	}
	if filter.IsActive != nil {
		query = query.Where("is_active = ?", *filter.IsActive)
	}

	// Executar paginação e contagem usando o helper comum
	query, err := utils.Paginate(&domain.Customer{}, pagination, query)
	if err != nil {
		return nil, err
	}

	// Buscar registros com os relacionamentos pré-carregados
	err = preloadCustomerLists(query).Find(&customers).Error
	if err != nil {
		return nil, err
	}

	return customers, nil
}

// likeEscaper faz %, _ e \ do texto digitado valerem como caracteres comuns no ILIKE.
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// customerSearchCondition monta a busca livre: o texto pode estar no nome completo, na razão social, no
// documento ou num contato. O SQL é sempre fixo; o texto digitado só entra como parâmetro. Termo vazio
// não filtra nada.
func customerSearchCondition(search string) (string, []any) {
	term := strings.TrimSpace(search)
	if term == "" {
		return "", nil
	}
	like := func(value string) string { return "%" + likeEscaper.Replace(value) + "%" }

	conditions := []string{
		"concat_ws(' ', first_name, last_name) ILIKE ?",
		"company_name ILIKE ?",
	}
	args := []any{like(term), like(term)}

	document := utils.NormalizeDocument(term)
	if document != "" {
		conditions = append(conditions, "document_number LIKE ?")
		args = append(args, like(document))
	}

	contact := "contact.contact ILIKE ?"
	args = append(args, like(term))
	// Telefone: compara só os dígitos. Um termo com letras ("Loja 1") não é telefone, e comparar só o
	// "1" dele traria quase todos os clientes.
	if digits := utils.RemoveMask(term); utils.IsDigits(digits) {
		contact = "(" + contact + " OR (contact.type IN ('PHONE', 'MOBILE') AND contact.contact LIKE ?))"
		args = append(args, like(digits))
	}
	// EXISTS (e não JOIN) para não repetir o cliente que tem vários contatos.
	conditions = append(conditions, "EXISTS (SELECT 1 FROM contact WHERE contact.customer_id = customers.id AND contact.deleted_at IS NULL AND "+contact+")")

	return "(" + strings.Join(conditions, " OR ") + ")", args
}

// ExistsByDocument verifica se existe um cliente com o documento especificado
func (r *GormCustomerRepository) ExistsByDocument(document string) (bool, error) {
	var count int64
	err := r.GetDB().Model(&domain.Customer{}).Where("document_number = ?", document).Count(&count).Error
	return count > 0, err
}

// ExistsByDocumentExcept verifica se existe um cliente com o documento especificado, exceto o de ID informado
func (r *GormCustomerRepository) ExistsByDocumentExcept(document string, id uint) (bool, error) {
	var count int64
	err := r.GetDB().Model(&domain.Customer{}).Where("document_number = ? AND id != ?", document, id).Count(&count).Error
	return count > 0, err
}
