import { z } from "zod";

// Contatos e endereços de qualquer cadastro (clientes e, depois, fornecedores). Mesmas regras do backend
// (customer_lists_validator.go), com o `max` igual ao tamanho da coluna. Telefone e CEP ficam no
// formulário só com dígitos: a máscara é do MaskedInput.

export const contactSchema = z
  .object({
    // `id` do banco: presente só nos itens que já existem. Sem ele, a edição recriaria o contato.
    id: z.number().optional(),
    type: z.enum(["MOBILE", "PHONE", "EMAIL"], { message: "Escolha o tipo de contato" }),
    contact: z.string().trim().max(100, "Máximo 100 caracteres"),
    name: z.string().trim().max(100, "Máximo 100 caracteres"),
    is_primary: z.boolean(),
  })
  .superRefine(({ type, contact }, ctx) => {
    const fail = (message: string) =>
      ctx.addIssue({ code: z.ZodIssueCode.custom, message, path: ["contact"] });

    if (type === "MOBILE" && !/^\d{11}$/.test(contact)) {
      fail("Informe o celular com DDD e os 9 números");
    } else if (type === "PHONE" && !/^\d{10}$/.test(contact)) {
      fail("Informe o telefone com DDD e os 8 números");
    } else if (type === "EMAIL" && !z.string().email().safeParse(contact).success) {
      fail("Informe um e-mail válido");
    }
  });

// Tipos que não podem repetir na lista de um cadastro. O telefone fixo pode: duas pessoas no mesmo número.
const REPEATED_MESSAGES: Partial<Record<z.infer<typeof contactSchema>["type"], string>> = {
  MOBILE: "Este celular está repetido na lista de contatos",
  EMAIL: "Este e-mail está repetido na lista de contatos",
};

export const contactsSchema = z
  .array(contactSchema)
  .min(1, "Informe pelo menos um contato")
  .superRefine((contacts, ctx) => {
    const seen = new Set<string>();
    contacts.forEach(({ type, contact }, index) => {
      const message = REPEATED_MESSAGES[type];
      if (!message || contact === "") return;
      const key = contact.toLowerCase(); // já sem espaços nas pontas; só muda o e-mail
      if (seen.has(key)) {
        ctx.addIssue({ code: z.ZodIssueCode.custom, message, path: [index, "contact"] });
      }
      seen.add(key);
    });
  });

export const addressSchema = z.object({
  id: z.number().optional(),
  zip_code: z.string().regex(/^\d{8}$/, "Informe os 8 números do CEP"),
  street: z.string().trim().min(1, "Informe o logradouro").max(150, "Máximo 150 caracteres"),
  number: z.string().trim().max(20, "Máximo 20 caracteres"),
  complement: z.string().trim().max(100, "Máximo 100 caracteres"),
  neighborhood: z.string().trim().min(1, "Informe o bairro").max(100, "Máximo 100 caracteres"),
  // 0 é "ainda sem cidade". Nome e UF são só para exibir.
  city_id: z.number().min(1, "Selecione a cidade"),
  city_name: z.string(),
  uf: z.string(),
  is_primary: z.boolean(),
});

export type ContactFormValues = z.infer<typeof contactSchema>;
export type AddressFormValues = z.infer<typeof addressSchema>;

// O que ContactsFields e AddressesFields esperam encontrar no formulário em que são usados.
export interface ContactsFormSection {
  contacts: ContactFormValues[];
}
export interface AddressesFormSection {
  addresses: AddressFormValues[];
}

export const EMPTY_CONTACT: ContactFormValues = {
  type: "MOBILE",
  contact: "",
  name: "",
  is_primary: false,
};

export const EMPTY_ADDRESS: AddressFormValues = {
  zip_code: "",
  street: "",
  number: "",
  complement: "",
  neighborhood: "",
  city_id: 0,
  city_name: "",
  uf: "",
  is_primary: false,
};
