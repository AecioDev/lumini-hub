import { useState } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { Controller, FormProvider, useForm, type FieldErrors, type FieldPath } from "react-hook-form";
import { Button, Card, Col, Input, Radio, Row, Switch, Tabs } from "antd";
import { useNavigate } from "react-router-dom";
import { AddressesFields } from "@/components/address-contact/AddressesFields";
import { ContactsFields } from "@/components/address-contact/ContactsFields";
import { FormField } from "@/components/common/FormField";
import { MaskedInput } from "@/components/common/MaskedInput";
import { useFeedback } from "@/hooks/useFeedback";
import { customerSchema, type CustomerFormValues } from "@/schemas/customer-schema";
import { customerService } from "@/services/customers/customer-service";
import type { ApiCustomerDetail, PersonType } from "@/types/customer";
import { getApiErrorMessage, getApiFieldErrors } from "@/utils/api-error";
import { normalizeDocument } from "@/utils/document";
import { maskCNPJ, maskCPF, onlyDigits } from "@/utils/masks";
import { toCustomerRequest, toFormValues } from "./customer-form-values";

type TabKey = "data" | "addresses";

// Aba em que o campo está, pelo caminho dele (ex.: "addresses.0.street").
const tabOf = (path: string): TabKey => (path.startsWith("addresses") ? "addresses" : "data");

const LIST_FIELDS = {
  contacts: ["type", "contact", "name"],
  addresses: ["zip_code", "street", "number", "complement", "neighborhood", "city_id"],
};

// Diz se o campo apontado pela API está na tela agora; os outros erros vão para a notificação.
function isFieldOnScreen(path: string, values: CustomerFormValues): path is FieldPath<CustomerFormValues> {
  const item = /^(contacts|addresses)\.(\d+)\.(\w+)$/.exec(path);
  if (item) {
    const list = item[1] as keyof typeof LIST_FIELDS;
    return Number(item[2]) < values[list].length && LIST_FIELDS[list].includes(item[3]);
  }
  const ownField = values.person_type === "F" ? "last_name" : "company_name";
  return ["person_type", "first_name", "document_number", "notes", ownField].includes(path);
}

// Formulário de cliente: sem `customer`, cadastra; com `customer`, edita.
export function CustomerForm({ customer }: { customer?: ApiCustomerDetail }) {
  const navigate = useNavigate();
  const feedback = useFeedback();
  const [activeTab, setActiveTab] = useState<TabKey>("data");

  const form = useForm<CustomerFormValues>({
    resolver: zodResolver(customerSchema),
    defaultValues: toFormValues(customer),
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
    setValue(next === "J" ? "last_name" : "company_name", "");
    clearErrors(["person_type", "document_number", "last_name", "company_name"]);
  };

  // Mostra a aba com erro; se a aba aberta já tem algum, continua nela.
  const showTabWithError = (tabs: TabKey[]) => {
    if (!tabs.includes(activeTab)) setActiveTab(tabs[0]);
  };

  const onSubmit = async (values: CustomerFormValues) => {
    try {
      const payload = toCustomerRequest(values);
      if (customer) {
        await customerService.update(customer.id, payload);
        feedback.success("Cliente atualizado com sucesso.");
      } else {
        await customerService.create(payload);
        feedback.success("Cliente cadastrado com sucesso.");
      }
      navigate("/customers");
    } catch (error) {
      const tabs: TabKey[] = [];
      const otherMessages: string[] = [];
      for (const [path, message] of Object.entries(getApiFieldErrors(error))) {
        if (isFieldOnScreen(path, values)) {
          setError(path, { type: "server", message });
          tabs.push(tabOf(path));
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
          : getApiErrorMessage(error, "Erro ao salvar o cliente. Confira os dados e tente novamente.")
      );
    }
  };

  const onInvalid = (formErrors: FieldErrors<CustomerFormValues>) => {
    showTabWithError(Object.keys(formErrors).map(tabOf));
    feedback.error("Confira os campos destacados e tente novamente.");
  };

  return (
    <FormProvider {...form}>
      <form onSubmit={handleSubmit(onSubmit, onInvalid)} noValidate>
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
                      <Col xs={24} sm={12}>
                        <FormField
                          label={isCompany ? "Nome fantasia" : "Nome"}
                          error={errors.first_name}
                          required
                          stacked
                        >
                          <Controller
                            name="first_name"
                            control={control}
                            render={({ field }) => (
                              <Input {...field} aria-label={isCompany ? "Nome fantasia" : "Nome"} />
                            )}
                          />
                        </FormField>
                      </Col>
                      <Col xs={24} sm={12}>
                        {isCompany ? (
                          <FormField label="Razão social" error={errors.company_name} stacked>
                            <Controller
                              name="company_name"
                              control={control}
                              render={({ field }) => <Input {...field} aria-label="Razão social" />}
                            />
                          </FormField>
                        ) : (
                          <FormField label="Sobrenome" error={errors.last_name} stacked>
                            <Controller
                              name="last_name"
                              control={control}
                              render={({ field }) => <Input {...field} aria-label="Sobrenome" />}
                            />
                          </FormField>
                        )}
                      </Col>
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
                      {/* Só na edição: todo cliente nasce ativo. */}
                      {customer && (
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
          <Button onClick={() => navigate("/customers")}>Cancelar</Button>
          <Button type="primary" htmlType="submit" loading={isSubmitting}>
            Salvar Cliente
          </Button>
        </div>
      </form>
    </FormProvider>
  );
}
