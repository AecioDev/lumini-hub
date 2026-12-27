import { useEffect, useState } from "react";
import { Result, Skeleton } from "antd";
import { useParams } from "react-router-dom";
import { AccessDeniedResult } from "@/components/common/AccessDeniedResult";
import { PageHeader } from "@/components/common/PageHeader";
import type { ApiPersonDetail } from "@/types/person";
import { getApiErrorMessage, isForbiddenError, isNotFoundError } from "@/utils/api-error";
import { PersonForm } from "./PersonForm";
import type { PersonRegistry } from "./person-registry";

export function PersonEditView({ registry }: { registry: PersonRegistry }) {
  const singular = registry.singular.toLowerCase();
  const { id } = useParams<{ id: string }>();
  const personId = Number(id);
  const validId = Number.isInteger(personId) && personId > 0;

  const [person, setPerson] = useState<ApiPersonDetail | null>(null);
  const [error, setError] = useState<unknown>(null);

  useEffect(() => {
    if (!validId) return;
    let cancelled = false;
    setPerson(null);
    setError(null);
    registry.service
      .getById(personId)
      .then((result) => {
        if (!cancelled) setPerson(result);
      })
      .catch((loadError: unknown) => {
        if (!cancelled) setError(loadError);
      });
    return () => {
      cancelled = true;
    };
  }, [registry, personId, validId]);

  const renderContent = () => {
    if (!validId || isNotFoundError(error)) {
      return <Result status="404" title={`${registry.singular} não encontrado`} />;
    }
    if (isForbiddenError(error)) {
      return (
        <AccessDeniedResult
          subTitle={`Você não tem permissão para visualizar ${registry.plural.toLowerCase()}.`}
        />
      );
    }
    if (error) {
      return (
        <Result
          status="error"
          title={`Não foi possível carregar o ${singular}`}
          subTitle={getApiErrorMessage(error, "Tente novamente em instantes.")}
        />
      );
    }
    if (!person) return <Skeleton active paragraph={{ rows: 10 }} />;
    return <PersonForm key={person.id} registry={registry} person={person} />;
  };

  return (
    <div>
      <PageHeader
        title={`Editar ${registry.singular}`}
        subtitle={`Atualize os dados, contatos e endereços do ${singular}`}
        backTo={registry.path}
      />
      {renderContent()}
    </div>
  );
}
