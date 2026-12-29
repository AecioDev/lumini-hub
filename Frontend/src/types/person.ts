import type { ApiPagination, RecordAuthor } from "./common";
import type { Address, AddressRequest, Contact, ContactRequest } from "./address-contact";

// O que clientes e fornecedores têm em comum (no backend, as duas entidades têm os mesmos campos: ver
// Backend/microservices/api.core/internal/domain/person.go)

export type PersonType = "F" | "J";

export interface ApiPerson {
  id: number;
  first_name: string;
  last_name: string;
  person_type: PersonType;
  document_number: string;
  company_name: string;
  is_active: boolean;
  created_at: string;
  updated_at: string;
  // Lista vazia não vem no JSON.
  addresses?: Address[];
  contacts?: Contact[];
}

export interface ApiPersonDetail extends ApiPerson {
  notes: string;
  created_by?: RecordAuthor;
  updated_by?: RecordAuthor;
}

// Criar e editar enviam os mesmos campos. Na edição, as listas enviadas substituem as atuais: o que não for
// enviado é excluído.
export interface PersonRequest {
  first_name: string;
  last_name: string;
  person_type: PersonType;
  document_number: string;
  company_name: string;
  is_active: boolean;
  notes: string;
  contacts: ContactRequest[];
  addresses: AddressRequest[];
}

export interface PersonFilterRequest {
  /** Texto livre: nome, razão social, documento ou contato, com ou sem máscara. */
  search?: string;
  id?: number;
  first_name?: string;
  last_name?: string;
  person_type?: PersonType;
  document_number?: string;
  company_name?: string;
  is_active?: boolean;
  page_no?: number;
  page_size?: number;
  order_by_column?: string;
  is_asc?: boolean;
}

export interface PersonListPaginated {
  data: ApiPerson[];
  pagination: ApiPagination;
}
