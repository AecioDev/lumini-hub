import { PersonCreateView } from "@/components/person/PersonCreateView";
import { CUSTOMER_REGISTRY } from "@/components/person/person-registry";

export function CreateCustomerPage() {
  return <PersonCreateView registry={CUSTOMER_REGISTRY} />;
}
