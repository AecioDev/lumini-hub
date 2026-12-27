import { PersonListView } from "@/components/person/PersonListView";
import { SUPPLIER_REGISTRY } from "@/components/person/person-registry";

export function SuppliersListPage() {
  return <PersonListView registry={SUPPLIER_REGISTRY} />;
}
