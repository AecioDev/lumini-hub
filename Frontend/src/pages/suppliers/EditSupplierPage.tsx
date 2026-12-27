import { PersonEditView } from "@/components/person/PersonEditView";
import { SUPPLIER_REGISTRY } from "@/components/person/person-registry";

export function EditSupplierPage() {
  return <PersonEditView registry={SUPPLIER_REGISTRY} />;
}
