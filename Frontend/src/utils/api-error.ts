import { isAxiosError, isCancel } from "axios";

interface ApiErrorBody {
  message?: string;
  error?: string;
  validationErrors?: string[];
}

// Extrai a mensagem mais específica que o backend mandou (envelope padrão em
// Backend/common/utils/response.go) — útil pra erros de conflito/validação
// que já vêm com um texto acionável (ex.: "não é possível excluir uma
// permissão que está sendo usada em um papel"), em vez de sempre mostrar um
// texto genérico.
// Com o sistema fora do ar, a mensagem é a de indisponível, no lugar do texto da tela.
export function getApiErrorMessage(error: unknown, fallback: string): string {
  return messageFromApi(error) ?? (isUnavailableError(error) ? UNAVAILABLE_MESSAGE : fallback);
}

function messageFromApi(error: unknown): string | undefined {
  if (!isAxiosError(error)) return undefined;
  const body = error.response?.data as ApiErrorBody | undefined;
  return body?.validationErrors?.[0] || body?.error || body?.message || undefined;
}

const UNAVAILABLE_MESSAGE = "Sistema indisponível no momento. Tente novamente em alguns minutos.";

// Sistema fora do ar: requisição sem resposta (serviços parados, rede fora, tempo esgotado) ou 502, 503 e
// 504 sem mensagem da API. O gateway devolve 502 vazio quando o serviço de trás está parado; com mensagem,
// é a própria API avisando de outra coisa (ex.: a consulta de CEP). Requisição cancelada pela tela não conta.
export function isUnavailableError(error: unknown): boolean {
  if (isCancel(error) || !isAxiosError(error)) return false;
  if (!error.response) return true;
  return [502, 503, 504].includes(error.response.status) && !messageFromApi(error);
}

// 403 = a sessão é válida mas falta permissão (RequirePermission do backend
// recusou). Diferente de 401 (sessão expirada, já tratado pelo interceptor
// do axios) — aqui a tela deve parar de tentar renderizar e mostrar
// explicitamente "sem acesso" em vez de um formulário pela metade.
export function isForbiddenError(error: unknown): boolean {
  return isAxiosError(error) && error.response?.status === 403;
}

// 404 = o recurso simplesmente não existe ainda (ex.: empresa sem
// Configuração Fiscal cadastrada) — não é erro de verdade, é um estado
// "vazio" que a tela deve tratar como formulário de criação, não mostrar
// mensagem de erro.
export function isNotFoundError(error: unknown): boolean {
  return isAxiosError(error) && error.response?.status === 404;
}

// Erro de cada campo (nome no JSON -> mensagem), como a API manda em `fieldErrors` nas respostas 400 de
// validação. Vazio quando o erro não sabe o campo (aí vale a mensagem geral, de getApiErrorMessage).
export function getApiFieldErrors(error: unknown): Record<string, string> {
  if (isAxiosError(error)) {
    const body = error.response?.data as { fieldErrors?: Record<string, string> } | undefined;
    if (body?.fieldErrors && typeof body.fieldErrors === "object") return body.fieldErrors;
  }
  return {};
}
