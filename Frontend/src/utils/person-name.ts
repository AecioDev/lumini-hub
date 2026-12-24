// Nome de pessoa física: na tela é um campo só ("Nome completo"); na API são `first_name` (a primeira
// palavra) e `last_name` (o resto). O formato ("Maria da Silva") é ajustado pelo backend ao salvar.

// Tira os espaços das pontas e deixa um só entre as palavras.
export function collapseSpaces(value: string): string {
  return value.trim().replace(/\s+/g, " ");
}

export function splitFullName(fullName: string): { first_name: string; last_name: string } {
  const [first_name, ...rest] = collapseSpaces(fullName).split(" ");
  return { first_name, last_name: rest.join(" ") };
}

export function joinFullName(person: { first_name: string; last_name?: string }): string {
  return collapseSpaces(`${person.first_name} ${person.last_name ?? ""}`);
}
