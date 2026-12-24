import { useEffect, useState } from "react";
import { DeleteOutlined, EditOutlined, EyeOutlined, PlusOutlined } from "@ant-design/icons";
import { Button, Card, Select, Space, Tag } from "antd";
import { Link } from "react-router-dom";
import { FilterButton, FilterDrawer } from "@/components/common/FilterDrawer";
import { FormField } from "@/components/common/FormField";
import { ListToolbar } from "@/components/common/ListToolbar";
import { PageHeader } from "@/components/common/PageHeader";
import { ResponsiveTable, RowActionButtons, type RowAction } from "@/components/common/ResponsiveTable";
import { CustomerDetailDrawer } from "@/components/customers/CustomerDetailDrawer";
import { useAuth } from "@/contexts/AuthContext";
import { useDebouncedValue } from "@/hooks/useDebouncedValue";
import { useFeedback } from "@/hooks/useFeedback";
import { customerService } from "@/services/customers/customer-service";
import type { ApiCustomer, PersonType } from "@/types/customer";
import { findPrimary, formatContact } from "@/utils/address-contact";
import { getApiErrorMessage } from "@/utils/api-error";
import { maskDocument } from "@/utils/masks";

const PAGE_SIZE = 10;

// Filtros da gaveta (a busca por texto fica no cabeçalho da lista).
interface CustomerFilters {
  person_type?: PersonType;
  is_active?: boolean;
}

const NO_FILTERS: CustomerFilters = {};

const fullName = (customer: ApiCustomer) =>
  [customer.first_name, customer.last_name].filter(Boolean).join(" ");

const primaryContact = (customer: ApiCustomer) => {
  const contact = findPrimary(customer.contacts);
  return contact ? formatContact(contact) : "";
};

const primaryCity = (customer: ApiCustomer) => {
  const city = findPrimary(customer.addresses)?.city;
  return city ? `${city.name}/${city.uf}` : "";
};

const renderName = (customer: ApiCustomer) => (
  <div style={{ overflowWrap: "anywhere" }}>
    <div style={{ fontSize: 13, fontWeight: 500 }}>{fullName(customer)}</div>
    {customer.person_type === "J" && customer.company_name && (
      <div style={{ fontSize: 12, fontWeight: 400, opacity: 0.6 }}>{customer.company_name}</div>
    )}
  </div>
);

const renderPersonType = (personType: PersonType) =>
  personType === "J" ? <Tag color="blue">Jurídica</Tag> : <Tag color="cyan">Física</Tag>;

const renderStatus = (isActive: boolean) => (
  <Tag color={isActive ? "success" : "default"}>{isActive ? "Ativo" : "Inativo"}</Tag>
);

export function CustomersListPage() {
  const { hasPermission } = useAuth();
  const feedback = useFeedback();

  const [customers, setCustomers] = useState<ApiCustomer[]>([]);
  const [totalRows, setTotalRows] = useState(0);
  const [page, setPage] = useState(1);
  const [reloadKey, setReloadKey] = useState(0);
  const [loading, setLoading] = useState(true);
  const [search, setSearch] = useState("");
  const [filters, setFilters] = useState<CustomerFilters>(NO_FILTERS);
  const [filterOpen, setFilterOpen] = useState(false);
  const [detailCustomerId, setDetailCustomerId] = useState<number | null>(null);

  const debouncedSearch = useDebouncedValue(search.trim());
  const activeFilters = Object.values(filters).filter((value) => value !== undefined).length;

  // Mudou a busca ou os filtros: volta para a primeira página.
  useEffect(() => {
    setPage(1);
  }, [debouncedSearch, filters]);

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    customerService
      .filter({
        search: debouncedSearch || undefined,
        person_type: filters.person_type,
        is_active: filters.is_active,
        page_no: page,
        page_size: PAGE_SIZE,
      })
      .then((result) => {
        if (cancelled) return;
        // A página ficou vazia (ex.: o último cliente dela foi excluído): volta para a anterior.
        if (result.data.length === 0 && page > 1) {
          setPage(page - 1);
          return;
        }
        setCustomers(result.data);
        setTotalRows(result.pagination.totalRows);
      })
      .catch((error) => {
        if (!cancelled) feedback.error(getApiErrorMessage(error, "Erro ao carregar clientes."));
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [page, debouncedSearch, filters, reloadKey, feedback]);

  const handleDelete = async (customer: ApiCustomer) => {
    try {
      await customerService.remove(customer.id);
      feedback.success("Cliente excluído com sucesso.");
      setReloadKey((key) => key + 1);
    } catch (error) {
      feedback.error(getApiErrorMessage(error, "Erro ao excluir cliente."));
    }
  };

  const rowActions = (customer: ApiCustomer): RowAction[] => [
    {
      key: "view",
      label: "Ver detalhes",
      icon: <EyeOutlined />,
      onClick: () => setDetailCustomerId(customer.id),
    },
    ...(hasPermission("customers.edit")
      ? [
          {
            key: "edit",
            label: "Editar",
            icon: <EditOutlined />,
            to: `/customers/${customer.id}/edit`,
          },
        ]
      : []),
    ...(hasPermission("customers.delete")
      ? [
          {
            key: "delete",
            label: "Excluir",
            icon: <DeleteOutlined />,
            danger: true,
            confirm: {
              title: "Excluir cliente",
              description: `Excluir "${fullName(customer)}"? Os contatos e endereços dele também serão excluídos.`,
              onConfirm: () => handleDelete(customer),
            },
          },
        ]
      : []),
  ];

  return (
    <div>
      <PageHeader
        title="Clientes"
        subtitle="Cadastro de clientes, com contatos e endereços"
        actions={
          hasPermission("customers.create") && (
            <Link to="/customers/create">
              <Button type="primary" icon={<PlusOutlined />}>
                Novo Cliente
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
        <ResponsiveTable<ApiCustomer>
          card={{
            title: renderName,
            tags: (customer) => (
              <Space size={4} wrap>
                {renderPersonType(customer.person_type)}
                {renderStatus(customer.is_active)}
              </Space>
            ),
            fields: [
              { label: "CPF/CNPJ", value: (customer) => maskDocument(customer.document_number) },
              {
                label: "Contato",
                value: (customer) => (
                  <span style={{ overflowWrap: "anywhere" }}>{primaryContact(customer) || "—"}</span>
                ),
              },
            ],
            actions: rowActions,
          }}
          scroll={{ x: "max-content" }}
          rowKey="id"
          loading={loading}
          dataSource={customers}
          pagination={{
            current: page,
            pageSize: PAGE_SIZE,
            total: totalRows,
            onChange: setPage,
            showSizeChanger: false,
          }}
          columns={[
            { title: "ID", dataIndex: "id", width: 70 },
            { title: "Cliente", key: "name", render: (_, customer) => renderName(customer) },
            { title: "Tipo", dataIndex: "person_type", render: renderPersonType },
            {
              title: "CPF/CNPJ",
              dataIndex: "document_number",
              render: (document: string) => maskDocument(document) || "—",
            },
            {
              title: "Contato principal",
              key: "contact",
              render: (_, customer) => primaryContact(customer) || "—",
            },
            {
              title: "Cidade/UF",
              key: "city",
              render: (_, customer) => primaryCity(customer) || "—",
            },
            { title: "Status", dataIndex: "is_active", render: renderStatus },
            {
              title: "Ações",
              key: "actions",
              render: (_, customer) => <RowActionButtons actions={rowActions(customer)} />,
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

      <CustomerDetailDrawer customerId={detailCustomerId} onClose={() => setDetailCustomerId(null)} />
    </div>
  );
}
