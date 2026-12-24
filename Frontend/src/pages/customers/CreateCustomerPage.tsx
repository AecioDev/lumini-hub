import { PageHeader } from "@/components/common/PageHeader";
import { CustomerForm } from "@/components/customers/forms/CustomerForm";

export function CreateCustomerPage() {
  return (
    <div>
      <PageHeader
        title="Novo Cliente"
        subtitle="Cadastre um cliente com seus contatos e endereços"
        backTo="/customers"
      />
      <CustomerForm />
    </div>
  );
}
