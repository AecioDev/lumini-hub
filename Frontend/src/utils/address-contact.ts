import type { ContactType } from "@/types/address-contact";
import { maskPhone } from "./masks";

export const CONTACT_TYPE_LABELS: Record<ContactType, string> = {
  MOBILE: "Celular/WhatsApp",
  PHONE: "Telefone fixo",
  EMAIL: "E-mail",
};

export function formatContact(contact: { type: ContactType; contact: string }): string {
  return contact.type === "EMAIL" ? contact.contact : maskPhone(contact.contact);
}

// O principal da lista; se nenhum estiver marcado (cadastro antigo), vale o primeiro.
export function findPrimary<T extends { is_primary: boolean }>(items: T[] = []): T | undefined {
  return items.find((item) => item.is_primary) ?? items[0];
}

// Deixa exatamente um principal na lista.
export function withOnePrimary<T extends { is_primary: boolean }>(items: T[]): T[] {
  const primary = findPrimary(items);
  return items.map((item) => ({ ...item, is_primary: item === primary }));
}
