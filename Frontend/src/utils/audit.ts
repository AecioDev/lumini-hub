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
