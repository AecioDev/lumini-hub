// Espelha Backend/microservices/api.core/internal/domain/{address,contact}.go

export interface City {
  id: number;
  name: string;
  ibge_code: string;
  state_id: number;
  uf: string;
}

export interface Address {
  id: number;
  street: string;
  number: string;
  neighborhood: string;
  complement: string;
  zip_code: string;
  city_id: number;
  city: City;
  is_primary: boolean;
}

// Endereço enviado junto com o cadastro: com `id` atualiza o existente, sem `id` cria um novo.
export interface AddressRequest {
  id?: number;
  street: string;
  number: string;
  neighborhood: string;
  complement: string;
  zip_code: string;
  city_id: number;
  is_primary: boolean;
}

// PHONE: telefone fixo (10 dígitos). MOBILE: celular/WhatsApp (11 dígitos).
export type ContactType = "PHONE" | "MOBILE" | "EMAIL";

export interface Contact {
  id: number;
  type: ContactType;
  contact: string;
  name: string;
  is_primary: boolean;
}

// Contato enviado junto com o cadastro: com `id` atualiza o existente, sem `id` cria um novo.
export interface ContactRequest {
  id?: number;
  type: ContactType;
  contact: string;
  name: string;
  is_primary: boolean;
}

// Retorno de GET /cep/:cep. Em cidade de CEP único, logradouro e bairro vêm vazios.
export interface CepAddress {
  zip_code: string;
  street: string;
  neighborhood: string;
  city_id: number;
  city_name: string;
  uf: string;
}
