import { PersonEditView } from "@/components/person/PersonEditView";
import { CUSTOMER_REGISTRY } from "@/components/person/person-registry";

export function EditCustomerPage() {
  return <PersonEditView registry={CUSTOMER_REGISTRY} />;
}
