import { z } from "zod";
import { isValidCNPJ } from "@/utils/document";

// CNPJ só é obrigatório pra quem é Matriz (parent_id nulo) — uma empresa
// vinculada pode não ter CNPJ próprio quando a parte fiscal fica a cargo da
// Matriz (caso real do usuário, decidido 2026-09-05). Espelha a mesma regra
// de CompanyValidator.ValidateForCreation/ValidateForUpdate no backend. O CNPJ
// fica no formulário sem máscara.
export const companySchema = z
  .object({
    parent_id: z.number().nullable(),
    legal_name: z
      .string()
      .min(3, "Informe a razão social")
      .max(150, "Máximo 150 caracteres"),
    trade_name: z.string().max(150, "Máximo 150 caracteres").optional(),
    cnpj: z.string().optional(),
    is_active: z.boolean(),
  })
  .superRefine(({ parent_id, cnpj }, ctx) => {
    const fail = (message: string) =>
      ctx.addIssue({ code: z.ZodIssueCode.custom, message, path: ["cnpj"] });

    if (!cnpj) {
      if (parent_id === null) fail("CNPJ é obrigatório para a empresa Matriz");
    } else if (!isValidCNPJ(cnpj)) {
      fail("CNPJ inválido");
    }
  });

export type CompanyFormValues = z.infer<typeof companySchema>;
