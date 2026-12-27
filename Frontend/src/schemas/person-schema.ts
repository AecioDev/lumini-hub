import { z } from "zod";
import { addressSchema, contactsSchema } from "./address-contact-schema";
import { isValidCNPJ, isValidCPF } from "@/utils/document";
import { collapseSpaces, splitFullName } from "@/utils/person-name";

// Cliente ou fornecedor: mesmas regras do backend (person_validator.go). O documento fica no formulário sem máscara.
export const personSchema = z
  .object({
    person_type: z.enum(["F", "J"]),
    // Nome completo na pessoa física (a API recebe separado em first_name e last_name); nome fantasia na
    // jurídica.
    name: z
      .string()
      .transform(collapseSpaces)
      .pipe(z.string().min(1, "Informe o nome").min(3, "Mínimo 3 caracteres")),
    company_name: z.string().trim().max(100, "Máximo 100 caracteres"),
    document_number: z.string(),
    notes: z.string().trim().max(255, "Máximo 255 caracteres"),
    is_active: z.boolean(),
    contacts: contactsSchema,
    addresses: z.array(addressSchema),
  })
  .superRefine(({ person_type, name }, ctx) => {
    const fail = (message: string) =>
      ctx.addIssue({ code: z.ZodIssueCode.custom, message, path: ["name"] });

    if (person_type === "J") {
      if (name.length > 100) fail("Máximo 100 caracteres");
      return;
    }
    const { first_name, last_name } = splitFullName(name);
    if (first_name.length > 100) fail("O primeiro nome tem no máximo 100 caracteres");
    else if (last_name.length > 100) fail("O sobrenome tem no máximo 100 caracteres");
  })
  .superRefine(({ person_type, document_number }, ctx) => {
    const fail = (message: string) =>
      ctx.addIssue({ code: z.ZodIssueCode.custom, message, path: ["document_number"] });

    if (person_type === "F") {
      if (document_number !== "" && !isValidCPF(document_number)) fail("CPF inválido");
    } else if (document_number === "") {
      fail("CNPJ é obrigatório para pessoa jurídica");
    } else if (!isValidCNPJ(document_number)) {
      fail("CNPJ inválido");
    }
  });

export type PersonFormValues = z.infer<typeof personSchema>;
