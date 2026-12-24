import { z } from "zod";
import { collapseSpaces } from "@/utils/person-name";

// Cadastro rápido de cidade. Se o código IBGE é mesmo do estado escolhido, quem confere é a API.
export const citySchema = z.object({
  name: z
    .string()
    .transform(collapseSpaces)
    .pipe(
      z
        .string()
        .min(1, "Informe a cidade")
        .min(3, "Mínimo 3 caracteres")
        .max(100, "Máximo 100 caracteres")
    ),
  uf: z.string().min(1, "Selecione o estado"),
  ibge_code: z.string().regex(/^(\d{7})?$/, "Informe os 7 números do código IBGE"),
});

export type CityFormValues = z.infer<typeof citySchema>;
