import { EMPTY_CONTACT } from "@/schemas/address-contact-schema";
import type { CustomerFormValues } from "@/schemas/customer-schema";
import type { ApiCustomerDetail, CreateCustomerRequest } from "@/types/customer";
import { withOnePrimary } from "@/utils/address-contact";
import { normalizeDocument } from "@/utils/document";
import { onlyDigits } from "@/utils/masks";
import { joinFullName, splitFullName } from "@/utils/person-name";

// Valores iniciais do formulário: um cliente novo (com um celular em branco) ou o cliente em edição.
export function toFormValues(customer?: ApiCustomerDetail): CustomerFormValues {
  const contacts = (customer?.contacts ?? []).map(({ id, type, contact, name, is_primary }) => ({
    id,
    type,
    contact: type === "EMAIL" ? contact : onlyDigits(contact),
    name,
    is_primary,
  }));
  const addresses = (customer?.addresses ?? []).map(({ city, ...address }) => ({
    ...address,
    city_name: city.name,
    uf: city.uf,
  }));

  return {
    person_type: customer?.person_type ?? "F",
    name: customer ? joinFullName(customer) : "",
    company_name: customer?.company_name ?? "",
    document_number: normalizeDocument(customer?.document_number ?? ""),
    notes: customer?.notes ?? "",
    is_active: customer?.is_active ?? true,
    contacts: withOnePrimary(contacts.length > 0 ? contacts : [EMPTY_CONTACT]),
    addresses: withOnePrimary(addresses),
  };
}

// As duas listas vão sempre completas, com o id dos itens que já existem: a API exclui o que não vier.
export function toCustomerRequest(values: CustomerFormValues): CreateCustomerRequest {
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
