import { useEffect, useState } from "react";
import { Result, Skeleton } from "antd";
import { useParams } from "react-router-dom";
import { AccessDeniedResult } from "@/components/common/AccessDeniedResult";
import { PageHeader } from "@/components/common/PageHeader";
import { CustomerForm } from "@/components/customers/forms/CustomerForm";
import { customerService } from "@/services/customers/customer-service";
import type { ApiCustomerDetail } from "@/types/customer";
import { getApiErrorMessage, isForbiddenError, isNotFoundError } from "@/utils/api-error";

export function EditCustomerPage() {
  const { id } = useParams<{ id: string }>();
  const customerId = Number(id);
  const validId = Number.isInteger(customerId) && customerId > 0;

  const [customer, setCustomer] = useState<ApiCustomerDetail | null>(null);
  const [error, setError] = useState<unknown>(null);

  useEffect(() => {
    if (!validId) return;
    let cancelled = false;
    setCustomer(null);
    setError(null);
    customerService
      .getById(customerId)
      .then((result) => {
        if (!cancelled) setCustomer(result);
      })
      .catch((loadError: unknown) => {
        if (!cancelled) setError(loadError);
      });
    return () => {
      cancelled = true;
    };
  }, [customerId, validId]);

  const renderContent = () => {
    if (!validId || isNotFoundError(error)) {
      return <Result status="404" title="Cliente não encontrado" />;
    }
    if (isForbiddenError(error)) {
      return <AccessDeniedResult subTitle="Você não tem permissão para visualizar clientes." />;
    }
    if (error) {
      return (
        <Result
          status="error"
          title="Não foi possível carregar o cliente"
          subTitle={getApiErrorMessage(error, "Tente novamente em instantes.")}
        />
      );
    }
    if (!customer) return <Skeleton active paragraph={{ rows: 10 }} />;
    return <CustomerForm key={customer.id} customer={customer} />;
  };

  return (
    <div>
      <PageHeader
        title="Editar Cliente"
        subtitle="Atualize os dados, contatos e endereços do cliente"
        backTo="/customers"
      />
      {renderContent()}
    </div>
  );
}
