import { useEffect, useState } from "react";
import { CloseOutlined, EyeOutlined } from "@ant-design/icons";
import { Card, DatePicker, Select, Tag } from "antd";
import dayjs, { type Dayjs } from "dayjs";
import { useSearchParams } from "react-router-dom";
import { auditService } from "@/services/audit/audit-service";
import { useFeedback } from "@/hooks/useFeedback";
import { useDebouncedValue } from "@/hooks/useDebouncedValue";
import type { ApiAuditLog, AuditLogFilterRequest } from "@/types/audit";
import {
  ACCESS_ENTITY_LABEL,
  ACCESS_ENTITY_TYPE,
  failureReasonLabel,
  parseAuditRecord,
  RECORD_ENTITY_LABEL,
} from "@/utils/audit";
import { PageHeader } from "@/components/common/PageHeader";
import { FilterButton, FilterDrawer } from "@/components/common/FilterDrawer";
import { FormField } from "@/components/common/FormField";
import { ListToolbar } from "@/components/common/ListToolbar";
import { ResponsiveTable, RowActionButtons, type RowAction } from "@/components/common/ResponsiveTable";
import { AuditDetailDrawer } from "@/components/audit/AuditDetailDrawer";

const PAGE_SIZE = 10;

type Method = NonNullable<AuditLogFilterRequest["method"]>;

// Filtros da gaveta (a busca por texto fica no cabeçalho da lista).
interface AuditFilters {
  entity_type?: string;
  method?: Method;
  range?: [Dayjs, Dayjs];
}

const NO_FILTERS: AuditFilters = {};

const METHOD_LABEL: Record<string, { text: string; color: string }> = {
  POST: { text: "Criou", color: "success" },
  PUT: { text: "Alterou", color: "processing" },
  PATCH: { text: "Alterou", color: "processing" },
  DELETE: { text: "Excluiu", color: "error" },
  LOGIN: { text: "Entrou", color: "success" },
  LOGIN_FAILED: { text: "Falha ao entrar", color: "error" },
  LOGOUT: { text: "Saiu", color: "default" },
};

// Nomes das entidades como aparecem na auditoria (o primeiro trecho da rota); o que não está aqui
// aparece como veio.
const ENTITY_LABEL: Record<string, string> = {
  users: "Usuários",
  roles: "Perfis",
  permissions: "Permissões",
  "menu-items": "Itens do menu",
  companies: "Empresas",
  "company-fiscal-configs": "Configuração fiscal",
  customers: "Clientes",
  suppliers: "Fornecedores",
  integrations: "Integrações",
  [ACCESS_ENTITY_TYPE]: ACCESS_ENTITY_LABEL,
};

const entityLabel = (type: string) => ENTITY_LABEL[type] ?? type;

const formatDate = (iso: string) => dayjs(iso).format("DD/MM/YYYY HH:mm:ss");

export function AuditLogsPage() {
  const feedback = useFeedback();

  const [logs, setLogs] = useState<ApiAuditLog[]>([]);
  const [totalRows, setTotalRows] = useState(0);
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(true);
  const [search, setSearch] = useState("");
  const [filters, setFilters] = useState<AuditFilters>(NO_FILTERS);
  const [filterOpen, setFilterOpen] = useState(false);
  const [entityTypes, setEntityTypes] = useState<string[]>([]);
  const [detailLog, setDetailLog] = useState<ApiAuditLog | null>(null);

  // Filtro por registro, vindo do endereço (atalho "Ver histórico" dos detalhes).
  const [searchParams, setSearchParams] = useSearchParams();
  const record = parseAuditRecord(searchParams);
  const recordType = record?.type;
  const recordId = record?.id;

  // Troca a entrada do histórico: o "voltar" do navegador continua levando à tela de onde a pessoa veio.
  const removeRecordFilter = () => {
    const next = new URLSearchParams(searchParams);
    next.delete("entity_type");
    next.delete("entity_id");
    setSearchParams(next, { replace: true });
  };

  const debouncedSearch = useDebouncedValue(search.trim());
  const activeFilters = Object.values(filters).filter((value) => value !== undefined).length;

  useEffect(() => {
    auditService.entityTypes().then(setEntityTypes).catch(() => undefined);
  }, []);

  // Mudou a busca ou os filtros: volta para a primeira página.
  useEffect(() => {
    setPage(1);
  }, [debouncedSearch, filters, recordType, recordId]);

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    auditService
      .filter({
        search: debouncedSearch || undefined,
        entity_type: recordType ?? filters.entity_type,
        entity_id: recordId,
        method: filters.method,
        // O período é de dias inteiros no fuso do usuário; o fim vai exclusivo (início do dia seguinte).
        date_from: filters.range?.[0].startOf("day").toISOString(),
        date_to: filters.range?.[1].add(1, "day").startOf("day").toISOString(),
        page_no: page,
        page_size: PAGE_SIZE,
      })
      .then((result) => {
        if (cancelled) return;
        setLogs(result.data);
        setTotalRows(result.pagination?.totalRows ?? result.data.length);
      })
      .catch(() => {
        if (!cancelled) feedback.error("Erro ao carregar a auditoria.");
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [page, debouncedSearch, filters, recordType, recordId, feedback]);

  const renderWhat = (log: ApiAuditLog) => {
    const method = log.action.split(" ")[0];
    const label = METHOD_LABEL[method];
    return (
      <>
        {label && <Tag color={label.color}>{label.text}</Tag>}
        {entityLabel(log.entity_type)}
        {log.entity_id && <span style={{ opacity: 0.6 }}> #{log.entity_id}</span>}
        {log.details?.reason && <span style={{ opacity: 0.6 }}> · {failureReasonLabel(log.details.reason)}</span>}
      </>
    );
  };

  const rowActions = (log: ApiAuditLog): RowAction[] => [
    { key: "view", label: "Ver detalhes", icon: <EyeOutlined />, onClick: () => setDetailLog(log) },
  ];

  // Campos que a alteração mexeu (o antes e depois completo fica na gaveta de detalhes).
  const changedFields = (log: ApiAuditLog) => {
    const changes = log.details?.changes;
    return changes ? Object.keys(changes).join(", ") : "";
  };

  const renderUser = (log: ApiAuditLog) => log.username || (log.user_id ? `Usuário ${log.user_id}` : "—");

  return (
    <div>
      <PageHeader title="Auditoria" subtitle="Quem acessou o sistema e alterou o quê, e quando" />

      <Card>
        <ListToolbar
          searchPlaceholder="Buscar por usuário ou ação..."
          onSearch={setSearch}
          filter={<FilterButton count={activeFilters} onClick={() => setFilterOpen(true)} />}
        />
        {record && (
          <div style={{ marginBottom: 12 }}>
            <Tag
              color="blue"
              onClose={removeRecordFilter}
              closeIcon={
                <button
                  type="button"
                  aria-label="Remover filtro do registro"
                  style={{ border: 0, background: "none", padding: "0 2px", color: "inherit", cursor: "pointer" }}
                >
                  <CloseOutlined />
                </button>
              }
            >
              {RECORD_ENTITY_LABEL[record.type]} nº {record.id}
            </Tag>
          </div>
        )}
        <ResponsiveTable<ApiAuditLog>
          card={{
            title: renderWhat,
            subtitle: (log) => `${renderUser(log)} · ${formatDate(log.created_at)}`,
            actions: rowActions,
            fields: [
              { label: "Campos alterados", value: changedFields },
              { label: "Rota", value: (log) => log.action },
              { label: "IP", value: (log) => log.ip_address },
            ],
          }}
          // Largura mínima em número (e não "max-content"): a tabela ocupa o cartão, o texto quebra ou é
          // cortado, e só há rolagem lateral em tela estreita, com o olhinho fixo à esquerda.
          scroll={{ x: 900 }}
          rowKey="id"
          loading={loading}
          dataSource={logs}
          pagination={{
            current: page,
            pageSize: PAGE_SIZE,
            total: totalRows,
            onChange: setPage,
            showSizeChanger: false,
          }}
          columns={[
            {
              title: "Ações",
              key: "actions",
              width: 72,
              fixed: "left",
              render: (_, log) => <RowActionButtons actions={rowActions(log)} />,
            },
            { title: "ID", dataIndex: "id", width: 70 },
            { title: "Data e hora", dataIndex: "created_at", width: 180, render: formatDate },
            { title: "Usuário", key: "user", width: 140, ellipsis: true, render: (_, log) => renderUser(log) },
            { title: "O que foi feito", key: "what", render: (_, log) => renderWhat(log) },
            {
              title: "Campos alterados",
              key: "fields",
              width: 180,
              ellipsis: true,
              render: (_, log) => changedFields(log) || "—",
            },
            { title: "IP", dataIndex: "ip_address", width: 150, ellipsis: true },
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
            <FormField label="Entidade" stacked>
              <Select
                allowClear
                placeholder="Todas as entidades"
                // Com o filtro por registro, a entidade é a dele.
                disabled={record !== null}
                value={recordType ?? draft.entity_type}
                onChange={(value) => setField("entity_type", value)}
                options={entityTypes.map((type) => ({ value: type, label: entityLabel(type) }))}
              />
            </FormField>
            <FormField label="Ação" stacked>
              <Select
                allowClear
                placeholder="Todas"
                value={draft.method}
                onChange={(value) => setField("method", value)}
                options={[
                  { value: "POST", label: "Criou" },
                  { value: "PUT", label: "Alterou" },
                  { value: "DELETE", label: "Excluiu" },
                  { value: "LOGIN", label: "Entrou" },
                  { value: "LOGIN_FAILED", label: "Falha ao entrar" },
                  { value: "LOGOUT", label: "Saiu" },
                ]}
              />
            </FormField>
            <FormField label="Período" stacked>
              <DatePicker.RangePicker
                style={{ width: "100%" }}
                format="DD/MM/YYYY"
                value={draft.range ?? null}
                onChange={(range) => setField("range", range?.[0] && range[1] ? [range[0], range[1]] : undefined)}
              />
            </FormField>
          </>
        )}
      </FilterDrawer>

      <AuditDetailDrawer log={detailLog} onClose={() => setDetailLog(null)} />
    </div>
  );
}
