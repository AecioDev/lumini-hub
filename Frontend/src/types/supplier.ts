import type { ApiPerson, ApiPersonDetail, PersonListPaginated, PersonFilterRequest, PersonRequest } from "./person";

// Espelha Backend/microservices/api.core/internal/domain/supplier.go: os campos são os mesmos do cliente.

export type ApiSupplier = ApiPerson;
export type ApiSupplierDetail = ApiPersonDetail;
export type CreateSupplierRequest = PersonRequest;
export type UpdateSupplierRequest = PersonRequest;
export type SupplierFilterRequest = PersonFilterRequest;
export type ApiSupplierListPaginated = PersonListPaginated;
