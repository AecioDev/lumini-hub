// Deixa um texto pronto para comparar ou buscar: sem acentos, em minúsculas e sem espaços a mais.
export function foldText(value: string): string {
  return value
    .normalize("NFD")
    .replace(/\p{M}/gu, "")
    .toLowerCase()
    .trim()
    .replace(/\s+/g, " ");
}
