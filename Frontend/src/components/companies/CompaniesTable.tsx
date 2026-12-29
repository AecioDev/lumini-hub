import { useEffect, useMemo, useState } from "react";
import { DeleteOutlined, EditOutlined, EyeOutlined, PlusOutlined } from "@ant-design/icons";
import { Button, Card, Space, Tag } from "antd";
import { Link } from "react-router-dom";
import { useAuth } from "@/contexts/AuthContext";
import { companyService } from "@/services/companies/company-service";
import { getApiErrorMessage } from "@/utils/api-error";
import { normalizeDocument } from "@/utils/document";
import { maskCNPJ } from "@/utils/masks";
import { useFeedback } from "@/hooks/useFeedback";
import type { ApiCompany } from "@/types/company";
import { ResponsiveTable, RowActionButtons, type RowAction } from "@/components/common/ResponsiveTable";
import { ListToolbar } from "@/components/common/ListToolbar";
import { CompanyDetailDrawer } from "./CompanyDetailDrawer";

interface CompanyTreeNode extends ApiCompany {
  children?: CompanyTreeNode[];
}

// Monta a árvore self-referencing (Matriz -> vinculadas) pra exibição
// hierárquica na grid — o antd Table já sabe renderizar recuo/expand-
// collapse quando os itens do dataSource têm `children`. Só usada quando
// não há termo de busca (buscar "achata" a árvore, ver `dataSource` mais
// abaixo — senão um item que bate com o termo mas cujo pai não bate ficaria
// escondido).
function buildCompanyTree(companies: ApiCompany[]): CompanyTreeNode[] {
  const byParent = new Map<number | null, ApiCompany[]>();
  for (const company of companies) {
    const key = company.parent_id;
    if (!byParent.has(key)) byParent.set(key, []);
    byParent.get(key)!.push(company);
  }

  const build = (parentId: number | null): CompanyTreeNode[] =>
    (byParent.get(parentId) ?? []).map((company) => {
      const children = build(company.id);
      return children.length > 0 ? { ...company, children } : { ...company };
    });

  return build(null);
}

export function CompaniesTable() {
  const { hasPermission } = useAuth();
  const feedback = useFeedback();

  const [companies, setCompanies] = useState<ApiCompany[]>([]);
  const [loading, setLoading] = useState(true);
  const [search, setSearch] = useState("");
  const [detailCompanyId, setDetailCompanyId] = useState<number | null>(null);
  const [expandedRowKeys, setExpandedRowKeys] = useState<number[]>([]);

  const load = () => {
    setLoading(true);
    companyService
      .list()
      .then((result) => {
        setCompanies(result);
        // Toda vez que a lista é (re)carregada, começa com a árvore inteira
        // aberta — depois disso o usuário pode colapsar/expandir livremente
        // (ver Table `expandable` mais abaixo).
        setExpandedRowKeys(
          [...new Set(result.map((c) => c.parent_id).filter((id): id is number => id !== null))]
        );
      })
      .catch(() => feedback.error("Erro ao carregar empresas."))
      .finally(() => setLoading(false));
  };

  useEffect(load, [feedback]);

  const filtered = useMemo(() => {
    const term = search.trim().toLowerCase();
    if (!term) return companies;
    // Com acento ou outro símbolo não é um CNPJ; só pontuação também não, e acharia todos.
    const cnpjTerm = /^[0-9a-z./\s-]+$/.test(term) ? normalizeDocument(term) : "";
    return companies.filter(
      (c) =>
        c.legal_name.toLowerCase().includes(term) ||
        c.trade_name.toLowerCase().includes(term) ||
        (cnpjTerm !== "" && normalizeDocument(c.cnpj ?? "").includes(cnpjTerm))
    );
  }, [companies, search]);

  // Sem busca: árvore hierárquica (Matriz -> vinculadas). Com busca: lista
  // achatada filtrada — senão um resultado cujo pai não bate com o termo
  // ficaria escondido dentro de uma árvore que não teria motivo pra expandir.
  const treeData = useMemo(() => buildCompanyTree(companies), [companies]);
  const dataSource = search.trim() ? filtered : treeData;

  const handleDelete = async (company: ApiCompany) => {
    try {
      await companyService.remove(company.id);
      feedback.success("Empresa excluída com sucesso.");
      load();
    } catch (error) {
      feedback.error(getApiErrorMessage(error, "Erro ao excluir empresa."));
    }
  };

  const rowActions = (company: ApiCompany): RowAction[] => [
    {
      key: "view",
      label: "Ver detalhes",
      icon: <EyeOutlined />,
      onClick: () => setDetailCompanyId(company.id),
    },
    ...(hasPermission("companies.edit")
      ? [
          {
            key: "edit",
            label: "Editar",
            icon: <EditOutlined />,
            to: `/settings/companies/${company.id}/edit`,
          },
        ]
      : []),
    ...(hasPermission("companies.delete")
      ? [
          {
            key: "delete",
            label: "Excluir",
            icon: <DeleteOutlined />,
            danger: true,
            confirm: {
              title: "Excluir empresa",
              description: `Tem certeza que deseja excluir "${company.trade_name || company.legal_name}"?`,
              onConfirm: () => handleDelete(company),
            },
          },
        ]
      : []),
  ];

  const renderType = (company: ApiCompany) =>
    company.parent_id === null ? <Tag color="blue">Matriz</Tag> : <Tag>Vinculada</Tag>;

  const renderStatus = (company: ApiCompany) =>
    company.is_active ? <Tag color="success">Ativa</Tag> : <Tag color="default">Inativa</Tag>;

  // No celular a árvore vira lista plana (a vinculada diz de qual matriz é), com a busca já aplicada.
  const parentName = (company: ApiCompany) => {
    const parent = companies.find((c) => c.id === company.parent_id);
    return parent ? parent.trade_name || parent.legal_name : undefined;
  };

  return (
    <Card>
      <ListToolbar
        searchPlaceholder="Buscar por nome ou CNPJ..."
        onSearch={setSearch}
        actions={
          hasPermission("companies.create") && (
            <Link to="/settings/companies/create">
              <Button type="primary" icon={<PlusOutlined />}>
                Nova Empresa
              </Button>
            </Link>
          )
        }
      />
      <ResponsiveTable<CompanyTreeNode>
        total={search.trim() ? filtered.length : companies.length}
        card={{
          title: (company) => company.trade_name || company.legal_name,
          subtitle: (company) => (
            <>
              <div>
                {company.parent_id === null
                  ? company.legal_name
                  : `Vinculada a ${parentName(company) ?? "—"}`}
              </div>
              {company.cnpj && <div>CNPJ: {maskCNPJ(company.cnpj)}</div>}
            </>
          ),
          tags: (company) => (
            <Space size={4} wrap>
              {renderType(company)}
              {renderStatus(company)}
            </Space>
          ),
          actions: rowActions,
        }}
        cardDataSource={filtered}
        scroll={{ x: "max-content" }}
        rowKey="id"
        loading={loading}
        dataSource={dataSource}
        pagination={false}
        expandable={{
          expandedRowKeys,
          onExpandedRowsChange: (keys) => setExpandedRowKeys(keys as number[]),
          expandIconColumnIndex: 1,
        }}
        columns={[
          { title: "ID", dataIndex: "id", width: 70 },
          { title: "Razão Social", dataIndex: "legal_name" },
          { title: "Nome Fantasia", dataIndex: "trade_name" },
          {
            title: "CNPJ",
            dataIndex: "cnpj",
            render: (cnpj: string | null) =>
              cnpj ? maskCNPJ(cnpj) : <span style={{ opacity: 0.5 }}>—</span>,
          },
          { title: "Tipo", key: "type", render: (_, company) => renderType(company) },
          { title: "Status", key: "status", render: (_, company) => renderStatus(company) },
          { title: "Ações", key: "actions", render: (_, company) => <RowActionButtons actions={rowActions(company)} /> },
        ]}
      />
      <CompanyDetailDrawer
        companyId={detailCompanyId}
        companies={companies}
        onClose={() => setDetailCompanyId(null)}
      />
    </Card>
  );
}
