// Helpers de máscara para CPF, CNPJ, telefone e CEP: a máscara existe só na tela. Para o backend vai o
// valor sem pontuação: só dígitos em CPF, telefone e CEP; no CNPJ, letras maiúsculas e números (ver
// "Campos com máscara" no CLAUDE.md). Para digitar num campo assim, use o MaskedInput.
import { normalizeDocument } from "./document";

export function onlyDigits(value: string): string {
  return value.replace(/\D/g, "");
}

export function maskCPF(value: string): string {
  const digits = onlyDigits(value).slice(0, 11);
  return digits
    .replace(/(\d{3})(\d)/, "$1.$2")
    .replace(/(\d{3})(\d)/, "$1.$2")
    .replace(/(\d{3})(\d{1,2})$/, "$1-$2");
}

// Aceita o CNPJ numérico e o alfanumérico: 12 letras ou números e 2 dígitos verificadores, só números.
export function maskCNPJ(value: string): string {
  const chars = normalizeDocument(value);
  const cnpj = chars.slice(0, 12) + onlyDigits(chars.slice(12)).slice(0, 2);
  return cnpj
    .replace(/^(.{2})(.)/, "$1.$2")
    .replace(/^(.{6})(.)/, "$1.$2")
    .replace(/^(.{10})(.)/, "$1/$2")
    .replace(/^(.{15})(.)/, "$1-$2");
}

// Formata um documento (CPF ou CNPJ) para exibição. Só com números, a quantidade de dígitos decide o
// formato (ex.: o documento do certificado digital, que pode ser de pessoa física ou jurídica); com
// letras, só pode ser um CNPJ completo.
export function maskDocument(value: string): string {
  const document = normalizeDocument(value);
  if (/[A-Z]/.test(document) && document.length === 14) return maskCNPJ(document);
  const digits = onlyDigits(value);
  if (digits.length > 11) return maskCNPJ(digits);
  if (digits.length > 0) return maskCPF(digits);
  return value;
}

export function maskCEP(value: string): string {
  return onlyDigits(value).slice(0, 8).replace(/^(\d{5})(\d)/, "$1-$2");
}

// Telefone fixo (10 dígitos) ou celular (11 dígitos) — decide o formato
// dinamicamente conforme o usuário digita.
export function maskPhone(value: string): string {
  const digits = onlyDigits(value).slice(0, 11);
  if (digits.length <= 10) {
    return digits
      .replace(/(\d{2})(\d)/, "($1) $2")
      .replace(/(\d{4})(\d{1,4})$/, "$1-$2");
  }
  return digits
    .replace(/(\d{2})(\d)/, "($1) $2")
    .replace(/(\d{5})(\d{1,4})$/, "$1-$2");
}
