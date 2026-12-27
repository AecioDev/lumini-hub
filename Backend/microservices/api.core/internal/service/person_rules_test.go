package service

import (
	"testing"

	"lumini-hub/api.core/internal/domain"
)

// Regras iguais em clientes e fornecedores, conferidas nos dois cadastros. Precisam de Postgres.

func email(endereco string) domain.ContactRequest {
	return domain.ContactRequest{Type: domain.ContactTypeEmail, Contact: endereco}
}

func fixo(numero string) domain.ContactRequest {
	return domain.ContactRequest{Type: domain.ContactTypePhone, Contact: numero}
}

// VND-004: o e-mail não repete na lista do mesmo cadastro.
func TestContatos_EmailRepetidoNaLista(t *testing.T) {
	const repetido = "este e-mail está repetido na lista de contatos"
	uow := newTestUow(t)
	clientes, fornecedores := NewCustomerService(uow), NewSupplierService(uow)

	for nome, cadastro := range map[string]struct {
		criar  func([]domain.ContactRequest) (uint, *[]domain.ApiContact, error)
		editar func(uint, []domain.ContactRequest) (*[]domain.ApiContact, error)
	}{
		"cliente": {
			criar: func(contacts []domain.ContactRequest) (uint, *[]domain.ApiContact, error) {
				c, err := clientes.CreateCustomer(domain.CreateCustomerRequest{FirstName: "Ana", PersonType: "F", Contacts: contacts}, 1)
				if err != nil {
					return 0, nil, err
				}
				return c.ID, c.Contacts, nil
			},
			editar: func(id uint, contacts []domain.ContactRequest) (*[]domain.ApiContact, error) {
				c, err := clientes.UpdateCustomer(id, domain.UpdateCustomerRequest{FirstName: "Ana", PersonType: "F", Contacts: contacts}, 1)
				if err != nil {
					return nil, err
				}
				return c.Contacts, nil
			},
		},
		"fornecedor": {
			criar: func(contacts []domain.ContactRequest) (uint, *[]domain.ApiContact, error) {
				f, err := fornecedores.CreateSupplier(domain.CreateSupplierRequest{FirstName: "Ana", PersonType: "F", Contacts: contacts}, 1)
				if err != nil {
					return 0, nil, err
				}
				return f.ID, f.Contacts, nil
			},
			editar: func(id uint, contacts []domain.ContactRequest) (*[]domain.ApiContact, error) {
				f, err := fornecedores.UpdateSupplier(id, domain.UpdateSupplierRequest{FirstName: "Ana", PersonType: "F", Contacts: contacts}, 1)
				if err != nil {
					return nil, err
				}
				return f.Contacts, nil
			},
		},
	} {
		t.Run(nome, func(t *testing.T) {
			// aceitos: o mesmo e-mail em dois cadastros, o fixo repetido na lista e o e-mail como digitado
			lista := []domain.ContactRequest{email("Contato@x.com"), fixo("6733334444"), fixo("(67) 3333-4444")}
			if _, _, err := cadastro.criar(lista); err != nil {
				t.Fatalf("criar o primeiro: %v", err)
			}
			id, salvos, err := cadastro.criar(lista)
			if err != nil {
				t.Fatalf("mesmo e-mail em outro cadastro: %v", err)
			}
			if len(*salvos) != 3 || (*salvos)[0].Contact != "Contato@x.com" {
				t.Errorf("contatos = %+v, quer os 3, com o e-mail como digitado", *salvos)
			}

			// do segundo em diante, cada repetido recebe o seu erro; o primeiro, não
			duplicada := []domain.ContactRequest{email("Contato@x.com"), email(" contato@X.com "), celular("67999998888"), email("CONTATO@X.COM")}
			_, _, errCriar := cadastro.criar(duplicada)
			_, errEditar := cadastro.editar(id, duplicada)
			for _, err := range []error{errCriar, errEditar} {
				for _, campo := range []string{"contacts.1.contact", "contacts.3.contact"} {
					if msg := exigeErroNoCampo(t, err, campo); msg != repetido {
						t.Errorf("%s: mensagem = %q", campo, msg)
					}
				}
				if msg, ok := campoComErro(err, "contacts.0.contact"); ok {
					t.Errorf("o primeiro não pode ter erro: %q", msg)
				}
			}

			// inválido só recebe o erro de inválido, mesmo repetido
			_, _, err = cadastro.criar([]domain.ContactRequest{email("ruim"), email("ruim")})
			if msg := exigeErroNoCampo(t, err, "contacts.1.contact"); msg != "e-mail inválido" {
				t.Errorf("inválido repetido: mensagem = %q", msg)
			}

			// cadastro antigo com e-mail repetido: recusado como está, salva com o repetido trocado
			if err := uow.GetDB().Exec(`UPDATE contact SET type = 'EMAIL', contact = 'contato@x.com' WHERE id = ?`, (*salvos)[1].ID).Error; err != nil {
				t.Fatalf("preparar: %v", err)
			}
			antiga := make([]domain.ContactRequest, len(*salvos))
			for i, c := range *salvos {
				antiga[i] = domain.ContactRequest{ID: c.ID, Type: c.Type, Contact: c.Contact, IsPrimary: c.IsPrimary}
			}
			antiga[1].Type, antiga[1].Contact = domain.ContactTypeEmail, "contato@x.com"
			_, err = cadastro.editar(id, antiga)
			exigeErroNoCampo(t, err, "contacts.1.contact")
			antiga[1].Contact = "outro@x.com"
			editados, err := cadastro.editar(id, antiga)
			if err != nil {
				t.Fatalf("trocar o repetido: %v", err)
			}
			if len(*editados) != 3 || (*editados)[1].Contact != "outro@x.com" {
				t.Errorf("contatos editados = %+v", *editados)
			}
		})
	}
}
