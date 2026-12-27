import type { ApiPerson, ApiPersonDetail, PersonListPaginated, PersonFilterRequest, PersonRequest } from "./person";

// Espelha Backend/microservices/api.core/internal/domain/customer.go: os campos são os mesmos do fornecedor.

export type ApiCustomer = ApiPerson;
export type ApiCustomerDetail = ApiPersonDetail;
export type CreateCustomerRequest = PersonRequest;
export type UpdateCustomerRequest = PersonRequest;
export type CustomerFilterRequest = PersonFilterRequest;
export type ApiCustomerListPaginated = PersonListPaginated;
