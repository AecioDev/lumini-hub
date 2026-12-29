// Textos da auditoria usados na lista e na gaveta de detalhes.

/** `entity_type` das entradas, falhas de entrada e saídas. */
export const ACCESS_ENTITY_TYPE = "auth";

export const ACCESS_ENTITY_LABEL = "Acesso ao sistema";

const FAILURE_REASON_LABEL: Record<string, string> = {
  invalid_password: "Senha incorreta",
  inactive_user: "Usuário inativo",
  unknown_user: "Usuário não encontrado",
};

/** Motivo da falha de entrada; o que não está na tabela aparece como veio. */
export const failureReasonLabel = (reason: string) => FAILURE_REASON_LABEL[reason] ?? reason;

/** Cadastros com atalho "Ver histórico": o nome no singular, para a etiqueta do filtro por registro. */
export const RECORD_ENTITY_LABEL = {
  customers: "Cliente",
  suppliers: "Fornecedor",
  companies: "Empresa",
};

export type RecordEntityType = keyof typeof RECORD_ENTITY_LABEL;

export interface AuditRecord {
  type: RecordEntityType;
  id: string;
}

/** Endereço da Auditoria já filtrada por um registro. */
export const auditRecordPath = (type: RecordEntityType, id: number) =>
  `/settings/audit?entity_type=${type}&entity_id=${id}`;

/** Registro pedido no endereço da Auditoria; valor inválido é ignorado (`null`). */
export function parseAuditRecord(params: URLSearchParams): AuditRecord | null {
  const type = params.get("entity_type") ?? "";
  const id = params.get("entity_id") ?? "";
  if (!Object.prototype.hasOwnProperty.call(RECORD_ENTITY_LABEL, type) || !/^[1-9]\d{0,19}$/.test(id)) return null;
  return { type: type as RecordEntityType, id };
}
