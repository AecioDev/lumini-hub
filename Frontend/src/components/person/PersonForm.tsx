import { useState } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { Controller, FormProvider, useForm, type FieldErrors, type FieldPath } from "react-hook-form";
import { Button, Card, Col, Input, Radio, Row, Switch, Tabs } from "antd";
import { useNavigate } from "react-router-dom";
import { AddressesFields } from "@/components/address-contact/AddressesFields";
import { ContactsFields } from "@/components/address-contact/ContactsFields";
import { FormField } from "@/components/common/FormField";
import { KeyboardForm } from "@/components/common/KeyboardForm";
import { MaskedInput } from "@/components/common/MaskedInput";
import { useFeedback } from "@/hooks/useFeedback";
import { personSchema, type PersonFormValues } from "@/schemas/person-schema";
import type { ApiPersonDetail, PersonType } from "@/types/person";
import { getApiErrorMessage, getApiFieldErrors } from "@/utils/api-error";
import { normalizeDocument } from "@/utils/document";
import { maskCNPJ, maskCPF, onlyDigits } from "@/utils/masks";
import { toFormValues, toPersonRequest } from "./person-form-values";
import type { PersonRegistry } from "./person-registry";

type TabKey = "data" | "addresses";

// Aba em que o campo está, pelo caminho dele (ex.: "addresses.0.street").
const tabOf = (path: string): TabKey => (path.startsWith("addresses") ? "addresses" : "data");

const LIST_FIELDS = {
  contacts: ["type", "contact", "name"],
  addresses: ["zip_code", "street", "number", "complement", "neighborhood", "city_id"],
};

// Campo da tela que corresponde ao apontado pela API, ou null se não houver: o erro vai para a notificação.
function fieldOnScreen(path: string, values: PersonFormValues): FieldPath<PersonFormValues> | null {
  const item = /^(contacts|addresses)\.(\d+)\.(\w+)$/.exec(path);
  if (item) {
    const list = item[1] as keyof typeof LIST_FIELDS;
    const onScreen = Number(item[2]) < values[list].length && LIST_FIELDS[list].includes(item[3]);
    return onScreen ? (path as FieldPath<PersonFormValues>) : null;
  }
  const isCompany = values.person_type === "J";
  switch (path) {
    case "first_name":
      return "name";
    case "last_name":
      return isCompany ? null : "name";
    case "company_name":
      return isCompany ? "company_name" : null;
    case "person_type":
    case "document_number":
    case "notes":
      return path;
    default:
      return null;
  }
}

interface PersonFormProps {
  registry: PersonRegistry;
  person?: ApiPersonDetail;
}

// Formulário de cliente ou fornecedor: sem `person`, cadastra; com `person`, edita.
export function PersonForm({ registry, person }: PersonFormProps) {
  const navigate = useNavigate();
  const feedback = useFeedback();
  const [activeTab, setActiveTab] = useState<TabKey>("data");

  const form = useForm<PersonFormValues>({
    resolver: zodResolver(personSchema),
    defaultValues: toFormValues(person),
  });
  const {
    control,
    handleSubmit,
    setValue,
    setError,
    clearErrors,
    watch,
    formState: { errors, isSubmitting },
  } = form;
  const isCompany = watch("person_type") === "J";

  const handlePersonTypeChange = (next: PersonType) => {
    setValue("person_type", next);
    setValue("document_number", "");
    if (next === "F") setValue("company_name", "");
    clearErrors(["person_type", "document_number", "name", "company_name"]);
  };

  // Mostra a aba com erro; se a aba aberta já tem algum, continua nela.
  const showTabWithError = (tabs: TabKey[]) => {
    if (!tabs.includes(activeTab)) setActiveTab(tabs[0]);
  };

  const onSubmit = async (values: PersonFormValues) => {
    try {
      const payload = toPersonRequest(values);
      if (person) {
        await registry.service.update(person.id, payload);
        feedback.success(`${registry.singular} atualizado com sucesso.`);
      } else {
        await registry.service.create(payload);
        feedback.success(`${registry.singular} cadastrado com sucesso.`);
      }
      navigate(registry.path);
    } catch (error) {
      const tabs: TabKey[] = [];
      const otherMessages: string[] = [];
      for (const [path, message] of Object.entries(getApiFieldErrors(error))) {
        const field = fieldOnScreen(path, values);
        if (field) {
          setError(field, { type: "server", message });
          tabs.push(tabOf(field));
        } else {
          otherMessages.push(message);
        }
      }
      if (tabs.length > 0) {
        showTabWithError(tabs);
        otherMessages.unshift("Confira os campos destacados e tente novamente.");
      }
      feedback.error(
        tabs.length > 0
          ? otherMessages.join(" ")
          : getApiErrorMessage(
              error,
              `Erro ao salvar o ${registry.singular.toLowerCase()}. Confira os dados e tente novamente.`
            )
      );
    }
  };

  const onInvalid = (formErrors: FieldErrors<PersonFormValues>) => {
    showTabWithError(Object.keys(formErrors).map(tabOf));
    feedback.error("Confira os campos destacados e tente novamente.");
  };

  return (
    <FormProvider {...form}>
      <KeyboardForm onSubmit={handleSubmit(onSubmit, onInvalid)}>
        <Tabs
          activeKey={activeTab}
          onChange={(key) => setActiveTab(key as TabKey)}
          items={[
            {
              key: "data",
              label: "Dados e contatos",
              children: (
                <>
                  <Card style={{ marginBottom: 16 }}>
                    <Row gutter={16}>
                      <Col xs={24} sm={12}>
                        <FormField label="Tipo de pessoa" error={errors.person_type} required stacked>
                          <Controller
                            name="person_type"
                            control={control}
                            render={({ field }) => (
                              <Radio.Group
                                // Com o mesmo `name`, as setas do teclado trocam a opção.
                                name={field.name}
                                value={field.value}
                                optionType="button"
                                options={[
                                  { value: "F", label: "Física" },
                                  { value: "J", label: "Jurídica" },
                                ]}
                                onChange={(event) => handlePersonTypeChange(event.target.value)}
                              />
                            )}
                          />
                        </FormField>
                      </Col>
                      <Col xs={24} sm={12}>
                        <FormField
                          label={isCompany ? "CNPJ" : "CPF"}
                          error={errors.document_number}
                          required={isCompany}
                          stacked
                        >
                          <Controller
                            name="document_number"
                            control={control}
                            render={({ field }) => (
                              <MaskedInput
                                {...field}
                                mask={isCompany ? maskCNPJ : maskCPF}
                                unmask={isCompany ? normalizeDocument : onlyDigits}
                                aria-label={isCompany ? "CNPJ" : "CPF"}
                                inputMode={isCompany ? "text" : "numeric"}
                                placeholder={isCompany ? "00.000.000/0000-00" : "000.000.000-00"}
                              />
                            )}
                          />
                        </FormField>
                      </Col>
                      <Col xs={24} sm={isCompany ? 12 : 24}>
                        <FormField
                          label={isCompany ? "Nome fantasia" : "Nome completo"}
                          error={errors.name}
                          required
                          stacked
                        >
                          <Controller
                            name="name"
                            control={control}
                            render={({ field }) => (
                              <Input
                                {...field}
                                aria-label={isCompany ? "Nome fantasia" : "Nome completo"}
                              />
                            )}
                          />
                        </FormField>
                      </Col>
                      {isCompany && (
                        <Col xs={24} sm={12}>
                          <FormField label="Razão social" error={errors.company_name} stacked>
                            <Controller
                              name="company_name"
                              control={control}
                              render={({ field }) => <Input {...field} aria-label="Razão social" />}
                            />
                          </FormField>
                        </Col>
                      )}
                      <Col xs={24}>
                        <FormField label="Observação" error={errors.notes} stacked>
                          <Controller
                            name="notes"
                            control={control}
                            render={({ field }) => (
                              <Input.TextArea {...field} aria-label="Observação" rows={3} />
                            )}
                          />
                        </FormField>
                      </Col>
                      {/* Só na edição: todo cadastro nasce ativo. */}
                      {person && (
                        <Col xs={24} sm={12}>
                          <FormField label="Ativo" stacked>
                            <Controller
                              name="is_active"
                              control={control}
                              render={({ field: { value, onChange } }) => (
                                <Switch
                                  checked={value}
                                  onChange={onChange}
                                  aria-label="Ativo"
                                  checkedChildren="Ativo"
                                  unCheckedChildren="Inativo"
                                />
                              )}
                            />
                          </FormField>
                        </Col>
                      )}
                    </Row>
                  </Card>
                  <Card title="Contatos">
                    <ContactsFields />
                  </Card>
                </>
              ),
            },
            {
              key: "addresses",
              label: "Endereços",
              children: (
                <Card>
                  <AddressesFields />
                </Card>
              ),
            },
          ]}
        />

        <div style={{ display: "flex", justifyContent: "flex-end", gap: 10, marginTop: 16 }}>
          <Button onClick={() => navigate(registry.path)}>Cancelar</Button>
          <Button type="primary" htmlType="submit" loading={isSubmitting}>
            Salvar {registry.singular}
          </Button>
        </div>
      </KeyboardForm>
    </FormProvider>
  );
}
