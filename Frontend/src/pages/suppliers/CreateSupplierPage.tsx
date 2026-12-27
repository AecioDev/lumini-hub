import { PersonCreateView } from "@/components/person/PersonCreateView";
import { SUPPLIER_REGISTRY } from "@/components/person/person-registry";

export function CreateSupplierPage() {
  return <PersonCreateView registry={SUPPLIER_REGISTRY} />;
}
