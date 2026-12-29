import { useEffect, useState } from "react";
import { Descriptions, Drawer, Empty, Skeleton, Tag } from "antd";
import { RecordInfo } from "@/components/common/RecordInfo";
import { companyService } from "@/services/companies/company-service";
import type { ApiCompany, ApiCompanyDetail } from "@/types/company";
import { getApiErrorMessage } from "@/utils/api-error";
import { maskCNPJ } from "@/utils/masks";

interface CompanyDetailDrawerProps {
  companyId: number | null;
  /** A lista já carregada, para achar o nome da matriz. */
  companies: ApiCompany[];
  onClose: () => void;
}

export function CompanyDetailDrawer({ companyId, companies, onClose }: CompanyDetailDrawerProps) {
  const [company, setCompany] = useState<ApiCompanyDetail | null>(null);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);

  useEffect(() => {
    setCompany(null);
    setErrorMessage(null);
    if (companyId === null) return;

    let cancelled = false;
    companyService
      .getById(companyId)
      .then((result) => {
        if (!cancelled) setCompany(result);
      })
      .catch((error) => {
        if (!cancelled) setErrorMessage(getApiErrorMessage(error, "Erro ao carregar a empresa."));
      });
    return () => {
      cancelled = true;
    };
  }, [companyId]);

  const parent = company && companies.find((c) => c.id === company.parent_id);

  return (
    <Drawer title="Detalhes da Empresa" open={companyId !== null} onClose={onClose} width={480}>
      {errorMessage && <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={errorMessage} />}
      {!errorMessage && !company && <Skeleton active paragraph={{ rows: 6 }} />}
      {company && (
        <div style={{ overflowWrap: "anywhere" }}>
          <Descriptions column={1} size="small" bordered>
            <Descriptions.Item label="ID">{company.id}</Descriptions.Item>
            <Descriptions.Item label="Tipo">
              {company.parent_id === null
                ? "Matriz"
                : `Vinculada a ${parent ? parent.trade_name || parent.legal_name : "—"}`}
            </Descriptions.Item>
            <Descriptions.Item label="Razão social">{company.legal_name}</Descriptions.Item>
            <Descriptions.Item label="Nome fantasia">{company.trade_name || "—"}</Descriptions.Item>
            <Descriptions.Item label="CNPJ">{company.cnpj ? maskCNPJ(company.cnpj) : "—"}</Descriptions.Item>
            <Descriptions.Item label="Status">
              <Tag color={company.is_active ? "success" : "default"}>{company.is_active ? "Ativa" : "Inativa"}</Tag>
            </Descriptions.Item>
          </Descriptions>
          <RecordInfo
            entityType="companies"
            entityId={company.id}
            createdAt={company.created_at}
            createdById={company.created_by?.id}
            updatedAt={company.updated_at}
            updatedById={company.updated_by?.id}
          />
        </div>
      )}
    </Drawer>
  );
}
