import { z } from "zod";
import { usernameSchema } from "./create-user-schema";

// Espelha UpdateUserRequest (Backend/microservices/api.auth/internal/domain/user.go).
// Sem senha: troca de senha é um fluxo separado (PUT /users/:id/password), fora do escopo desta tela.
export const updateUserSchema = z.object({
  // Só preenchido para quem nunca entrou; depois do primeiro acesso o nome de usuário não muda.
  username: usernameSchema.optional(),
  name: z.string().min(1, "Informe o nome").max(100, "Máximo 100 caracteres"),
  email: z
    .string()
    .min(1, "Informe o e-mail")
    .email("E-mail inválido")
    .max(100, "Máximo 100 caracteres"),
  phone: z.string().max(20, "Máximo 20 caracteres").optional(),
  role_id: z
    .number({ invalid_type_error: "Selecione um perfil" })
    .int()
    .positive("Selecione um perfil"),
  is_active: z.boolean(),
  // null = usuário "master" (sem empresa vinculada, vê todas a partir da Matriz).
  company_id: z.number().int().positive().nullable(),
});

export type UpdateUserFormValues = z.infer<typeof updateUserSchema>;
