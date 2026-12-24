import type { ApiPagination } from "./common";
import type { Address, AddressRequest, Contact, ContactRequest } from "./address-contact";

// Espelha Backend/microservices/api.core/internal/domain/customer.go

export type PersonType = "F" | "J";

export interface ApiCustomer {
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

export interface ApiCustomerDetail extends ApiCustomer {
  notes: string;
}

export interface CreateCustomerRequest {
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

// Mesmos campos da criação. As listas enviadas substituem as atuais: o que não for enviado é excluído.
export type UpdateCustomerRequest = CreateCustomerRequest;

export interface CustomerFilterRequest {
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

export interface ApiCustomerListPaginated {
  data: ApiCustomer[];
  pagination: ApiPagination;
}
