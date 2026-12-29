import { customerService } from "@/services/customers/customer-service";
import { supplierService } from "@/services/suppliers/supplier-service";
import type {
  ApiPersonDetail,
  PersonFilterRequest,
  PersonListPaginated,
  PersonRequest,
} from "@/types/person";
import type { RecordEntityType } from "@/utils/audit";

interface PersonService {
  filter(payload: PersonFilterRequest): Promise<PersonListPaginated>;
  getById(id: number): Promise<ApiPersonDetail>;
  create(payload: PersonRequest): Promise<ApiPersonDetail>;
  update(id: number, payload: PersonRequest): Promise<ApiPersonDetail>;
  remove(id: number): Promise<void>;
}

// O que muda entre os cadastros de clientes e de fornecedores: as telas (lista, detalhes, cadastro e
// edição) são as mesmas e recebem um destes. Os textos das telas supõem nomes masculinos.
export interface PersonRegistry {
  /** Rota da lista, igual ao href do menu. Cadastro e edição ficam abaixo dela. */
  path: string;
  /** Prefixo das permissões (ex.: "customers" em "customers.view"). */
  permission: string;
  /** Tipo do registro na Auditoria. */
  entityType: RecordEntityType;
  singular: string;
  plural: string;
  service: PersonService;
}

export const CUSTOMER_REGISTRY: PersonRegistry = {
  path: "/customers",
  permission: "customers",
  entityType: "customers",
  singular: "Cliente",
  plural: "Clientes",
  service: customerService,
};

export const SUPPLIER_REGISTRY: PersonRegistry = {
  path: "/suppliers",
  permission: "suppliers",
  entityType: "suppliers",
  singular: "Fornecedor",
  plural: "Fornecedores",
  service: supplierService,
};
