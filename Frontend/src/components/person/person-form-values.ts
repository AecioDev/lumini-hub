import { EMPTY_CONTACT } from "@/schemas/address-contact-schema";
import type { PersonFormValues } from "@/schemas/person-schema";
import type { ApiPersonDetail, PersonRequest } from "@/types/person";
import { withOnePrimary } from "@/utils/address-contact";
import { normalizeDocument } from "@/utils/document";
import { onlyDigits } from "@/utils/masks";
import { joinFullName, splitFullName } from "@/utils/person-name";

// Valores iniciais do formulário: um cadastro novo (com um celular em branco) ou o que está em edição.
export function toFormValues(person?: ApiPersonDetail): PersonFormValues {
  const contacts = (person?.contacts ?? []).map(({ id, type, contact, name, is_primary }) => ({
    id,
    type,
    contact: type === "EMAIL" ? contact : onlyDigits(contact),
    name,
    is_primary,
  }));
  const addresses = (person?.addresses ?? []).map(({ city, ...address }) => ({
    ...address,
    city_name: city.name,
    uf: city.uf,
  }));

  return {
    person_type: person?.person_type ?? "F",
    name: person ? joinFullName(person) : "",
    company_name: person?.company_name ?? "",
    document_number: normalizeDocument(person?.document_number ?? ""),
    notes: person?.notes ?? "",
    is_active: person?.is_active ?? true,
    contacts: withOnePrimary(contacts.length > 0 ? contacts : [EMPTY_CONTACT]),
    addresses: withOnePrimary(addresses),
  };
}

// As duas listas vão sempre completas, com o id dos itens que já existem: a API exclui o que não vier.
export function toPersonRequest(values: PersonFormValues): PersonRequest {
  const { name, ...rest } = values;
  const isCompany = values.person_type === "J";
  return {
    ...rest,
    // O nome fantasia vai inteiro; o campo do outro tipo de pessoa vai vazio.
    ...(isCompany ? { first_name: name, last_name: "" } : splitFullName(name)),
    company_name: isCompany ? values.company_name : "",
    addresses: values.addresses.map((address) => ({
      id: address.id,
      zip_code: address.zip_code,
      street: address.street,
      number: address.number,
      complement: address.complement,
      neighborhood: address.neighborhood,
      city_id: address.city_id,
      is_primary: address.is_primary,
    })),
  };
}
