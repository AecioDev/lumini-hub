import { z } from "zod";
import { addressSchema, contactsSchema } from "./address-contact-schema";
import { isValidCNPJ, isValidCPF } from "@/utils/document";

// Mesmas regras do CustomerValidator do backend. O documento fica no formulário sem máscara.
export const customerSchema = z
  .object({
    person_type: z.enum(["F", "J"]),
    first_name: z
      .string()
      .trim()
      .min(1, "Informe o nome")
      .min(3, "Mínimo 3 caracteres")
      .max(100, "Máximo 100 caracteres"),
    last_name: z
      .string()
      .trim()
      .max(100, "Máximo 100 caracteres")
      .refine((value) => value === "" || value.length >= 3, "Mínimo 3 caracteres"),
    company_name: z.string().trim().max(100, "Máximo 100 caracteres"),
    document_number: z.string(),
    notes: z.string().trim().max(255, "Máximo 255 caracteres"),
    is_active: z.boolean(),
    contacts: contactsSchema,
    addresses: z.array(addressSchema),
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

export type CustomerFormValues = z.infer<typeof customerSchema>;
