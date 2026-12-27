import { PersonListView } from "@/components/person/PersonListView";
import { CUSTOMER_REGISTRY } from "@/components/person/person-registry";

export function CustomersListPage() {
  return <PersonListView registry={CUSTOMER_REGISTRY} />;
}
