import { DeleteOutlined, PlusOutlined } from "@ant-design/icons";
import { Button, Col, Input, Radio, Row, Select, Space, theme } from "antd";
import {
  Controller,
  useFieldArray,
  useFormContext,
  useWatch,
  type FieldError,
} from "react-hook-form";
import { FormField } from "@/components/common/FormField";
import { MaskedInput } from "@/components/common/MaskedInput";
import { EMPTY_CONTACT, type ContactsFormSection } from "@/schemas/address-contact-schema";
import { CONTACT_TYPE_LABELS } from "@/utils/address-contact";
import { maskPhone, onlyDigits } from "@/utils/masks";
import type { ContactType } from "@/types/address-contact";

const TYPE_OPTIONS = (Object.keys(CONTACT_TYPE_LABELS) as ContactType[]).map((value) => ({
  value,
  label: CONTACT_TYPE_LABELS[value],
}));

const PHONE_DIGITS = { MOBILE: 11, PHONE: 10 };

// Lista de contatos de um cadastro. Não sabe de qual entidade é: usa a lista `contacts` do formulário em
// volta (FormProvider), sempre com pelo menos um item e exatamente um principal.
export function ContactsFields() {
  const { control, getValues, setValue, getFieldState, trigger } =
    useFormContext<ContactsFormSection>();
  // `keyName` diferente de "id": o padrão sobrescreveria o id do banco, que precisa voltar para a API.
  const { fields, append, remove } = useFieldArray({ control, name: "contacts", keyName: "fieldKey" });

  const setPrimary = (primaryIndex: number) =>
    getValues("contacts").forEach((_, index) =>
      setValue(`contacts.${index}.is_primary`, index === primaryIndex)
    );

  // O erro de celular ou e-mail repetido fica no segundo item, mas pode ser resolvido mexendo no primeiro ou
  // removendo-o: confere de novo os itens com erro da tela ("custom"). Os erros vindos da API ("server")
  // ficam até o próprio item ser alterado. O getFieldState lê os erros já nas posições atuais.
  const recheckContacts = (exceptIndex?: number) =>
    getValues("contacts").forEach((_, index) => {
      const name = `contacts.${index}.contact` as const;
      if (index !== exceptIndex && getFieldState(name).error?.type === "custom") void trigger(name);
    });

  const removeAt = (index: number) => {
    const wasPrimary = getValues(`contacts.${index}.is_primary`);
    remove(index);
    recheckContacts();
    if (wasPrimary) setPrimary(0);
  };

  return (
    <>
      {fields.map((field, index) => (
        <ContactRow
          key={field.fieldKey}
          index={index}
          canRemove={fields.length > 1}
          onRemove={() => removeAt(index)}
          onSetPrimary={() => setPrimary(index)}
          onContactChange={() => recheckContacts(index)}
        />
      ))}
      <Button icon={<PlusOutlined />} onClick={() => append(EMPTY_CONTACT)}>
        Adicionar contato
      </Button>
    </>
  );
}

interface ContactRowProps {
  index: number;
  canRemove: boolean;
  onRemove: () => void;
  onSetPrimary: () => void;
  /** Avisa que o contato ou o tipo mudou, para conferir de novo os outros itens. */
  onContactChange: () => void;
}

function ContactRow({
  index,
  canRemove,
  onRemove,
  onSetPrimary,
  onContactChange,
}: ContactRowProps) {
  const { token } = theme.useToken();
  const {
    control,
    setValue,
    clearErrors,
    formState: { errors },
  } = useFormContext<ContactsFormSection>();
  const type = useWatch({ control, name: `contacts.${index}.type` });
  const rowErrors = errors.contacts?.[index];

  return (
    <div style={{ borderBottom: `1px solid ${token.colorBorderSecondary}`, marginBottom: 16 }}>
      <Row gutter={16}>
        <Col xs={24} sm={12} lg={5}>
          <FormField label="Tipo" error={rowErrors?.type as FieldError | undefined} stacked>
            <Controller
              name={`contacts.${index}.type`}
              control={control}
              render={({ field }) => (
                <Select
                  {...field}
                  aria-label="Tipo de contato"
                  options={TYPE_OPTIONS}
                  onChange={(next: ContactType) => {
                    field.onChange(next);
                    setValue(`contacts.${index}.contact`, "");
                    clearErrors(`contacts.${index}.contact`);
                    onContactChange();
                  }}
                />
              )}
            />
          </FormField>
        </Col>
        <Col xs={24} sm={12} lg={7}>
          <FormField label="Contato" error={rowErrors?.contact} required stacked>
            <Controller
              name={`contacts.${index}.contact`}
              control={control}
              render={({ field }) => {
                const handleChange = (value: string) => {
                  field.onChange(value);
                  onContactChange();
                };
                return type === "EMAIL" ? (
                  <Input
                    {...field}
                    onChange={(event) => handleChange(event.target.value)}
                    aria-label="E-mail"
                    inputMode="email"
                    placeholder="nome@exemplo.com"
                  />
                ) : (
                  <MaskedInput
                    {...field}
                    onChange={handleChange}
                    mask={(value) => maskPhone(onlyDigits(value).slice(0, PHONE_DIGITS[type]))}
                    unmask={onlyDigits}
                    aria-label={CONTACT_TYPE_LABELS[type]}
                    inputMode="tel"
                    placeholder={type === "PHONE" ? "(00) 0000-0000" : "(00) 00000-0000"}
                  />
                );
              }}
            />
          </FormField>
        </Col>
        <Col xs={24} sm={12} lg={7}>
          <FormField label="Nome da pessoa" error={rowErrors?.name} stacked>
            <Controller
              name={`contacts.${index}.name`}
              control={control}
              render={({ field }) => (
                <Input {...field} aria-label="Nome da pessoa" placeholder="Opcional" />
              )}
            />
          </FormField>
        </Col>
        <Col xs={24} sm={12} lg={5}>
          <FormField label="Principal" stacked>
            <Space>
              <Controller
                name={`contacts.${index}.is_primary`}
                control={control}
                render={({ field }) => (
                  <Radio checked={field.value} onChange={onSetPrimary}>
                    Principal
                  </Radio>
                )}
              />
              <Button
                danger
                icon={<DeleteOutlined />}
                aria-label="Remover contato"
                disabled={!canRemove}
                onClick={onRemove}
              />
            </Space>
          </FormField>
        </Col>
      </Row>
    </div>
  );
}
