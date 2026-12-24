// Mesmas regras de Backend/common/utils/document.go.

// Deixa um CPF ou CNPJ do jeito que ele é gravado: sem pontuação e com letras maiúsculas (o CNPJ
// alfanumérico tem letras). Não valida: ver isValidCPF e isValidCNPJ.
export function normalizeDocument(value: string): string {
  return value.toUpperCase().replace(/[^0-9A-Z]/g, "");
}

// CPF já sem máscara: 11 dígitos, não todos iguais, com os verificadores certos.
export function isValidCPF(cpf: string): boolean {
  if (!/^\d{11}$/.test(cpf) || allSameChar(cpf)) return false;
  return checkDigit(cpf.slice(0, 9), 11) === cpf[9] && checkDigit(cpf.slice(0, 10), 11) === cpf[10];
}

// CNPJ já sem máscara, numérico ou alfanumérico: 12 letras ou números e 2 verificadores numéricos.
export function isValidCNPJ(cnpj: string): boolean {
  if (!/^[0-9A-Z]{12}\d{2}$/.test(cnpj) || allSameChar(cnpj)) return false;
  return checkDigit(cnpj.slice(0, 12), 9) === cnpj[12] && checkDigit(cnpj.slice(0, 13), 9) === cnpj[13];
}

// Dígito verificador pelo módulo 11, com pesos a partir de 2, da direita para a esquerda, voltando a 2
// depois de maxWeight. Cada caractere vale o seu código ASCII menos 48: "0" a "9" valem 0 a 9, "A" vale 17.
function checkDigit(base: string, maxWeight: number): string {
  let sum = 0;
  let weight = 2;
  for (let i = base.length - 1; i >= 0; i--) {
    sum += (base.charCodeAt(i) - 48) * weight;
    weight = weight === maxWeight ? 2 : weight + 1;
  }
  const rest = sum % 11;
  return rest < 2 ? "0" : String(11 - rest);
}

function allSameChar(value: string): boolean {
  return [...value].every((char) => char === value[0]);
}
