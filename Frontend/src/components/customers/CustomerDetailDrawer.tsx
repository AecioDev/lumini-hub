import { useEffect, useState, type ReactNode } from "react";
import { Descriptions, Drawer, Empty, Skeleton, Tag, theme } from "antd";
import { customerService } from "@/services/customers/customer-service";
import type { ApiCustomerDetail } from "@/types/customer";
import { CONTACT_TYPE_LABELS, formatContact } from "@/utils/address-contact";
import { getApiErrorMessage } from "@/utils/api-error";
import { maskCEP, maskDocument } from "@/utils/masks";
import { joinFullName } from "@/utils/person-name";

interface CustomerDetailDrawerProps {
  customerId: number | null;
  onClose: () => void;
}

export function CustomerDetailDrawer({ customerId, onClose }: CustomerDetailDrawerProps) {
  const [customer, setCustomer] = useState<ApiCustomerDetail | null>(null);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);

  useEffect(() => {
    setCustomer(null);
    setErrorMessage(null);
    if (customerId === null) return;

    let cancelled = false;
    customerService
      .getById(customerId)
      .then((result) => {
        if (!cancelled) setCustomer(result);
      })
      .catch((error) => {
        if (!cancelled) setErrorMessage(getApiErrorMessage(error, "Erro ao carregar o cliente."));
      });
    return () => {
      cancelled = true;
    };
  }, [customerId]);

  return (
    <Drawer title="Detalhes do Cliente" open={customerId !== null} onClose={onClose} width={480}>
      {errorMessage && <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={errorMessage} />}
      {!errorMessage && !customer && <Skeleton active paragraph={{ rows: 6 }} />}
      {customer && <CustomerDetails customer={customer} />}
    </Drawer>
  );
}

function CustomerDetails({ customer }: { customer: ApiCustomerDetail }) {
  const isCompany = customer.person_type === "J";
  const contacts = customer.contacts ?? [];
  const addresses = customer.addresses ?? [];

  return (
    <div style={{ overflowWrap: "anywhere" }}>
      <Descriptions column={1} size="small" bordered>
        <Descriptions.Item label="ID">{customer.id}</Descriptions.Item>
        <Descriptions.Item label="Tipo">{isCompany ? "Jurídica" : "Física"}</Descriptions.Item>
        <Descriptions.Item label={isCompany ? "Nome fantasia" : "Nome completo"}>
          {joinFullName(customer)}
        </Descriptions.Item>
        {isCompany && (
          <Descriptions.Item label="Razão social">{customer.company_name || "—"}</Descriptions.Item>
        )}
        <Descriptions.Item label={isCompany ? "CNPJ" : "CPF"}>
          {maskDocument(customer.document_number) || "—"}
        </Descriptions.Item>
        <Descriptions.Item label="Status">
          <Tag color={customer.is_active ? "success" : "default"}>
            {customer.is_active ? "Ativo" : "Inativo"}
          </Tag>
        </Descriptions.Item>
        <Descriptions.Item label="Observação">
          <span style={{ whiteSpace: "pre-wrap" }}>{customer.notes || "—"}</span>
        </Descriptions.Item>
      </Descriptions>

      <DetailSection title="Contatos" empty="Nenhum contato cadastrado.">
        {contacts.map((contact) => (
          <DetailItem
            key={contact.id}
            label={CONTACT_TYPE_LABELS[contact.type] ?? contact.type}
            isPrimary={contact.is_primary}
          >
            {formatContact(contact)}
            {contact.name && ` (${contact.name})`}
          </DetailItem>
        ))}
      </DetailSection>

      <DetailSection title="Endereços" empty="Nenhum endereço cadastrado.">
        {addresses.map((address) => (
          <DetailItem
            key={address.id}
            label={`CEP ${maskCEP(address.zip_code)}`}
            isPrimary={address.is_primary}
          >
            <div>
              {address.street}, {address.number || "s/n"}
              {address.complement && `, ${address.complement}`}
            </div>
            <div>
              {address.neighborhood}, {address.city.name}/{address.city.uf}
            </div>
          </DetailItem>
        ))}
      </DetailSection>
    </div>
  );
}

function DetailSection({ title, empty, children }: { title: string; empty: string; children: ReactNode[] }) {
  return (
    <div style={{ marginTop: 20 }}>
      <div style={{ fontSize: 13, fontWeight: 600, marginBottom: 10 }}>{title}</div>
      {children.length > 0 ? children : <span style={{ fontSize: 13, opacity: 0.6 }}>{empty}</span>}
    </div>
  );
}

function DetailItem({ label, isPrimary, children }: { label: string; isPrimary: boolean; children: ReactNode }) {
  const { token } = theme.useToken();
  return (
    <div style={{ marginBottom: 12, fontSize: 13 }}>
      <div style={{ fontSize: 12, color: token.colorTextSecondary, marginBottom: 2 }}>
        {label} {isPrimary && <Tag color="blue">Principal</Tag>}
      </div>
      {children}
    </div>
  );
}
