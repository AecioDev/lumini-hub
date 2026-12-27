import { PageHeader } from "@/components/common/PageHeader";
import { PersonForm } from "./PersonForm";
import type { PersonRegistry } from "./person-registry";

export function PersonCreateView({ registry }: { registry: PersonRegistry }) {
  return (
    <div>
      <PageHeader
        title={`Novo ${registry.singular}`}
        subtitle={`Cadastre um ${registry.singular.toLowerCase()} com seus contatos e endereços`}
        backTo={registry.path}
      />
      <PersonForm registry={registry} />
    </div>
  );
}
