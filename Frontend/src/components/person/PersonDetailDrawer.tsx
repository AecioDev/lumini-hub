import { useEffect, useState, type ReactNode } from "react";
import { Descriptions, Drawer, Empty, Skeleton, Tag, theme } from "antd";
import { RecordInfo } from "@/components/common/RecordInfo";
import type { ApiPersonDetail } from "@/types/person";
import { CONTACT_TYPE_LABELS, formatContact } from "@/utils/address-contact";
import { getApiErrorMessage } from "@/utils/api-error";
import { maskCEP, maskDocument } from "@/utils/masks";
import { joinFullName } from "@/utils/person-name";
import type { PersonRegistry } from "./person-registry";

interface PersonDetailDrawerProps {
  registry: PersonRegistry;
  personId: number | null;
  onClose: () => void;
}

export function PersonDetailDrawer({ registry, personId, onClose }: PersonDetailDrawerProps) {
  const [person, setPerson] = useState<ApiPersonDetail | null>(null);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);

  useEffect(() => {
    setPerson(null);
    setErrorMessage(null);
    if (personId === null) return;

    let cancelled = false;
    registry.service
      .getById(personId)
      .then((result) => {
        if (!cancelled) setPerson(result);
      })
      .catch((error) => {
        if (cancelled) return;
        setErrorMessage(
          getApiErrorMessage(error, `Erro ao carregar o ${registry.singular.toLowerCase()}.`)
        );
      });
    return () => {
      cancelled = true;
    };
  }, [registry, personId]);

  return (
    <Drawer title={`Detalhes do ${registry.singular}`} open={personId !== null} onClose={onClose} width={480}>
      {errorMessage && <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={errorMessage} />}
      {!errorMessage && !person && <Skeleton active paragraph={{ rows: 6 }} />}
      {person && (
        <>
          <PersonDetails person={person} />
          <RecordInfo
            entityType={registry.entityType}
            entityId={person.id}
            createdAt={person.created_at}
            createdById={person.created_by?.id}
            updatedAt={person.updated_at}
            updatedById={person.updated_by?.id}
          />
        </>
      )}
    </Drawer>
  );
}

function PersonDetails({ person }: { person: ApiPersonDetail }) {
  const isCompany = person.person_type === "J";
  const contacts = person.contacts ?? [];
  const addresses = person.addresses ?? [];

  return (
    <div style={{ overflowWrap: "anywhere" }}>
      <Descriptions column={1} size="small" bordered>
        <Descriptions.Item label="ID">{person.id}</Descriptions.Item>
        <Descriptions.Item label="Tipo">{isCompany ? "Jurídica" : "Física"}</Descriptions.Item>
        <Descriptions.Item label={isCompany ? "Nome fantasia" : "Nome completo"}>
          {joinFullName(person)}
        </Descriptions.Item>
        {isCompany && (
          <Descriptions.Item label="Razão social">{person.company_name || "—"}</Descriptions.Item>
        )}
        <Descriptions.Item label={isCompany ? "CNPJ" : "CPF"}>
          {maskDocument(person.document_number) || "—"}
        </Descriptions.Item>
        <Descriptions.Item label="Status">
          <Tag color={person.is_active ? "success" : "default"}>
            {person.is_active ? "Ativo" : "Inativo"}
          </Tag>
        </Descriptions.Item>
        <Descriptions.Item label="Observação">
          <span style={{ whiteSpace: "pre-wrap" }}>{person.notes || "—"}</span>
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
