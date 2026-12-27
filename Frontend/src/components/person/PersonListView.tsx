import { useEffect, useState } from "react";
import { DeleteOutlined, EditOutlined, EyeOutlined, PlusOutlined } from "@ant-design/icons";
import { Button, Card, Select, Space, Tag } from "antd";
import { Link } from "react-router-dom";
import { FilterButton, FilterDrawer } from "@/components/common/FilterDrawer";
import { FormField } from "@/components/common/FormField";
import { ListToolbar } from "@/components/common/ListToolbar";
import { PageHeader } from "@/components/common/PageHeader";
import { ResponsiveTable, RowActionButtons, type RowAction } from "@/components/common/ResponsiveTable";
import { useAuth } from "@/contexts/AuthContext";
import { useDebouncedValue } from "@/hooks/useDebouncedValue";
import { useFeedback } from "@/hooks/useFeedback";
import type { ApiPerson, PersonType } from "@/types/person";
import { findPrimary, formatContact } from "@/utils/address-contact";
import { getApiErrorMessage } from "@/utils/api-error";
import { maskDocument } from "@/utils/masks";
import { joinFullName } from "@/utils/person-name";
import { PersonDetailDrawer } from "./PersonDetailDrawer";
import type { PersonRegistry } from "./person-registry";

const PAGE_SIZE = 10;

// Filtros da gaveta (a busca por texto fica no cabeçalho da lista).
interface PersonFilters {
  person_type?: PersonType;
  is_active?: boolean;
}

const NO_FILTERS: PersonFilters = {};

// O contato principal, com o nome dele embaixo, quando houver.
const renderPrimaryContact = (person: ApiPerson) => {
  const contact = findPrimary(person.contacts);
  if (!contact) return "—";
  return (
    <span style={{ overflowWrap: "anywhere" }}>
      {formatContact(contact)}
      {contact.name && (
        <span style={{ display: "block", fontSize: 12, opacity: 0.6 }}>{contact.name}</span>
      )}
    </span>
  );
};

const primaryCity = (person: ApiPerson) => {
  const city = findPrimary(person.addresses)?.city;
  return city ? `${city.name}/${city.uf}` : "";
};

const renderName = (person: ApiPerson) => (
  <div style={{ overflowWrap: "anywhere" }}>
    <div style={{ fontSize: 13, fontWeight: 500 }}>{joinFullName(person)}</div>
    {person.person_type === "J" && person.company_name && (
      <div style={{ fontSize: 12, fontWeight: 400, opacity: 0.6 }}>{person.company_name}</div>
    )}
  </div>
);

const renderPersonType = (personType: PersonType) =>
  personType === "J" ? <Tag color="blue">Jurídica</Tag> : <Tag color="cyan">Física</Tag>;

const renderStatus = (isActive: boolean) => (
  <Tag color={isActive ? "success" : "default"}>{isActive ? "Ativo" : "Inativo"}</Tag>
);

// Lista de clientes ou de fornecedores, com busca, filtros, detalhes e exclusão.
export function PersonListView({ registry }: { registry: PersonRegistry }) {
  const { hasPermission } = useAuth();
  const feedback = useFeedback();

  const [people, setPeople] = useState<ApiPerson[]>([]);
  const [totalRows, setTotalRows] = useState(0);
  const [page, setPage] = useState(1);
  const [reloadKey, setReloadKey] = useState(0);
  const [loading, setLoading] = useState(true);
  const [search, setSearch] = useState("");
  const [filters, setFilters] = useState<PersonFilters>(NO_FILTERS);
  const [filterOpen, setFilterOpen] = useState(false);
  const [detailPersonId, setDetailPersonId] = useState<number | null>(null);

  const singular = registry.singular.toLowerCase();
  const plural = registry.plural.toLowerCase();
  const debouncedSearch = useDebouncedValue(search.trim());
  const activeFilters = Object.values(filters).filter((value) => value !== undefined).length;

  // Mudou a busca ou os filtros: volta para a primeira página.
  useEffect(() => {
    setPage(1);
  }, [debouncedSearch, filters]);

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    registry.service
      .filter({
        search: debouncedSearch || undefined,
        person_type: filters.person_type,
        is_active: filters.is_active,
        page_no: page,
        page_size: PAGE_SIZE,
      })
      .then((result) => {
        if (cancelled) return;
        // A página ficou vazia (ex.: o último cadastro dela foi excluído): volta para a anterior.
        if (result.data.length === 0 && page > 1) {
          setPage(page - 1);
          return;
        }
        setPeople(result.data);
        setTotalRows(result.pagination.totalRows);
      })
      .catch((error) => {
        if (!cancelled) feedback.error(getApiErrorMessage(error, `Erro ao carregar ${plural}.`));
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [registry, plural, page, debouncedSearch, filters, reloadKey, feedback]);

  const handleDelete = async (person: ApiPerson) => {
    try {
      await registry.service.remove(person.id);
      feedback.success(`${registry.singular} excluído com sucesso.`);
      setReloadKey((key) => key + 1);
    } catch (error) {
      feedback.error(getApiErrorMessage(error, `Erro ao excluir ${singular}.`));
    }
  };

  const rowActions = (person: ApiPerson): RowAction[] => [
    {
      key: "view",
      label: "Ver detalhes",
      icon: <EyeOutlined />,
      onClick: () => setDetailPersonId(person.id),
    },
    ...(hasPermission(`${registry.permission}.edit`)
      ? [
          {
            key: "edit",
            label: "Editar",
            icon: <EditOutlined />,
            to: `${registry.path}/${person.id}/edit`,
          },
        ]
      : []),
    ...(hasPermission(`${registry.permission}.delete`)
      ? [
          {
            key: "delete",
            label: "Excluir",
            icon: <DeleteOutlined />,
            danger: true,
            confirm: {
              title: `Excluir ${singular}`,
              description: `Excluir "${joinFullName(person)}"? Os contatos e endereços dele também serão excluídos.`,
              onConfirm: () => handleDelete(person),
            },
          },
        ]
      : []),
  ];

  return (
    <div>
      <PageHeader
        title={registry.plural}
        subtitle={`Cadastro de ${plural}, com contatos e endereços`}
        actions={
          hasPermission(`${registry.permission}.create`) && (
            <Link to={`${registry.path}/create`}>
              <Button type="primary" icon={<PlusOutlined />}>
                Novo {registry.singular}
              </Button>
            </Link>
          )
        }
      />

      <Card>
        <ListToolbar
          searchPlaceholder="Buscar por nome, documento ou contato..."
          onSearch={setSearch}
          filter={<FilterButton count={activeFilters} onClick={() => setFilterOpen(true)} />}
        />
        <ResponsiveTable<ApiPerson>
          card={{
            title: renderName,
            tags: (person) => (
              <Space size={4} wrap>
                {renderPersonType(person.person_type)}
                {renderStatus(person.is_active)}
              </Space>
            ),
            fields: [
              { label: "CPF/CNPJ", value: (person) => maskDocument(person.document_number) },
              { label: "Contato", value: renderPrimaryContact },
            ],
            actions: rowActions,
          }}
          twoLineRows
          scroll={{ x: "max-content" }}
          rowKey="id"
          loading={loading}
          dataSource={people}
          pagination={{
            current: page,
            pageSize: PAGE_SIZE,
            total: totalRows,
            onChange: setPage,
            showSizeChanger: false,
          }}
          columns={[
            { title: "ID", dataIndex: "id", width: 70 },
            { title: registry.singular, key: "name", render: (_, person) => renderName(person) },
            { title: "Tipo", dataIndex: "person_type", render: renderPersonType },
            {
              title: "CPF/CNPJ",
              dataIndex: "document_number",
              render: (document: string) => maskDocument(document) || "—",
            },
            {
              title: "Contato principal",
              key: "contact",
              render: (_, person) => renderPrimaryContact(person),
            },
            {
              title: "Cidade/UF",
              key: "city",
              render: (_, person) => primaryCity(person) || "—",
            },
            { title: "Status", dataIndex: "is_active", render: renderStatus },
            {
              title: "Ações",
              key: "actions",
              render: (_, person) => <RowActionButtons actions={rowActions(person)} />,
            },
          ]}
        />
      </Card>

      <FilterDrawer
        open={filterOpen}
        onClose={() => setFilterOpen(false)}
        value={filters}
        empty={NO_FILTERS}
        onApply={setFilters}
      >
        {(draft, setField) => (
          <>
            <FormField label="Tipo de pessoa" stacked>
              <Select
                allowClear
                placeholder="Todos os tipos"
                value={draft.person_type}
                onChange={(value) => setField("person_type", value)}
                options={[
                  { value: "F", label: "Física" },
                  { value: "J", label: "Jurídica" },
                ]}
              />
            </FormField>
            <FormField label="Status" stacked>
              <Select
                allowClear
                placeholder="Todos"
                value={draft.is_active}
                onChange={(value) => setField("is_active", value)}
                options={[
                  { value: true, label: "Ativo" },
                  { value: false, label: "Inativo" },
                ]}
              />
            </FormField>
          </>
        )}
      </FilterDrawer>

      <PersonDetailDrawer
        registry={registry}
        personId={detailPersonId}
        onClose={() => setDetailPersonId(null)}
      />
    </div>
  );
}
