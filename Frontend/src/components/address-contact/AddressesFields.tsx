import { useEffect, useRef, useState } from "react";
import { DeleteOutlined, LoadingOutlined, PlusOutlined, ReloadOutlined } from "@ant-design/icons";
import { Button, Col, Empty, Input, Radio, Row, Space, Tooltip, theme } from "antd";
import { Controller, useFieldArray, useFormContext, useWatch } from "react-hook-form";
import { FormField } from "@/components/common/FormField";
import { MaskedInput } from "@/components/common/MaskedInput";
import { EMPTY_ADDRESS, type AddressesFormSection } from "@/schemas/address-contact-schema";
import { cepService } from "@/services/cep/cep-service";
import { isNotFoundError } from "@/utils/api-error";
import { maskCEP, onlyDigits } from "@/utils/masks";

// Lista de endereços de um cadastro. Não sabe de qual entidade é: usa a lista `addresses` do formulário
// em volta (FormProvider). Pode ficar vazia; com itens, tem sempre exatamente um principal.
export function AddressesFields() {
  const { control, getValues, setValue } = useFormContext<AddressesFormSection>();
  // `keyName` diferente de "id": o padrão sobrescreveria o id do banco, que precisa voltar para a API.
  const { fields, append, remove } = useFieldArray({ control, name: "addresses", keyName: "fieldKey" });

  const setPrimary = (primaryIndex: number) =>
    getValues("addresses").forEach((_, index) =>
      setValue(`addresses.${index}.is_primary`, index === primaryIndex)
    );

  const removeAt = (index: number) => {
    const wasPrimary = getValues(`addresses.${index}.is_primary`);
    remove(index);
    if (wasPrimary) setPrimary(0);
  };

  return (
    <>
      {fields.length === 0 && (
        <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="Nenhum endereço cadastrado" />
      )}
      {fields.map((field, index) => (
        <AddressItem
          key={field.fieldKey}
          index={index}
          onRemove={() => removeAt(index)}
          onSetPrimary={() => setPrimary(index)}
        />
      ))}
      <Button
        icon={<PlusOutlined />}
        onClick={() => append({ ...EMPTY_ADDRESS, is_primary: fields.length === 0 })}
      >
        Adicionar endereço
      </Button>
    </>
  );
}

type CepStatus = "idle" | "loading" | "not_found" | "unavailable";

const CEP_ERRORS: Partial<Record<CepStatus, string>> = {
  not_found: "CEP não encontrado. Confira os números.",
  // Sem a consulta não há cidade para gravar: por isso não adianta preencher o resto à mão.
  unavailable:
    "Não foi possível consultar o CEP agora. Tente de novo; se continuar assim, remova o endereço, salve o cadastro sem ele e inclua depois.",
};

interface AddressItemProps {
  index: number;
  onRemove: () => void;
  onSetPrimary: () => void;
}

function AddressItem({ index, onRemove, onSetPrimary }: AddressItemProps) {
  const { token } = theme.useToken();
  const {
    control,
    getValues,
    setValue,
    clearErrors,
    formState: { errors },
  } = useFormContext<AddressesFormSection>();
  const [cepStatus, setCepStatus] = useState<CepStatus>("idle");
  const [cityName, uf] = useWatch({
    control,
    name: [`addresses.${index}.city_name`, `addresses.${index}.uf`],
  });
  const rowErrors = errors.addresses?.[index];

  // Número da última consulta: a resposta de uma consulta anterior (CEP já trocado) é ignorada.
  const lastLookup = useRef(0);
  // O item pode mudar de posição durante a consulta, se um endereço acima for removido.
  const indexRef = useRef(index);
  useEffect(() => {
    indexRef.current = index;
  }, [index]);
  useEffect(
    () => () => {
      lastLookup.current = -1;
    },
    []
  );

  const setCity = (city: { id: number; name: string; uf: string }) => {
    const base = `addresses.${indexRef.current}` as const;
    setValue(`${base}.city_id`, city.id);
    setValue(`${base}.city_name`, city.name);
    setValue(`${base}.uf`, city.uf);
  };

  // `keepTyped`: ao tentar de novo, o que o usuário já digitou à mão não é apagado por uma resposta sem
  // logradouro e bairro (cidade de CEP único).
  const lookupCep = async (cep: string, keepTyped = false) => {
    const current = ++lastLookup.current;
    setCepStatus("loading");
    try {
      const found = await cepService.lookup(cep);
      if (current !== lastLookup.current) return;
      const base = `addresses.${indexRef.current}` as const;
      if (found.street || !keepTyped) setValue(`${base}.street`, found.street);
      if (found.neighborhood || !keepTyped) setValue(`${base}.neighborhood`, found.neighborhood);
      setCity({ id: found.city_id, name: found.city_name, uf: found.uf });
      clearErrors([
        `${base}.zip_code`,
        `${base}.street`,
        `${base}.neighborhood`,
        `${base}.city_id`,
      ]);
      setCepStatus("idle");
    } catch (error) {
      if (current !== lastLookup.current) return;
      setCepStatus(isNotFoundError(error) ? "not_found" : "unavailable");
    }
  };

  const handleCepChange = (cep: string) => {
    setCity({ id: 0, name: "", uf: "" });
    if (cep.length === 8) {
      void lookupCep(cep);
    } else {
      lastLookup.current++; // descarta uma consulta ainda em andamento
      setCepStatus("idle");
    }
  };

  const cepMessage = CEP_ERRORS[cepStatus];
  const cepError = cepMessage ? { type: "cep", message: cepMessage } : rowErrors?.zip_code;

  return (
    <div style={{ borderBottom: `1px solid ${token.colorBorderSecondary}`, marginBottom: 16 }}>
      <Row gutter={16}>
        <Col xs={24} sm={12} lg={6}>
          <FormField label="CEP" error={cepError} required stacked>
            {/* O Compact e o suffix ficam sempre montados: trocar a estrutura tiraria o foco do campo. */}
            <Space.Compact style={{ width: "100%" }}>
              <Controller
                name={`addresses.${index}.zip_code`}
                control={control}
                render={({ field }) => (
                  <MaskedInput
                    {...field}
                    onChange={(cep) => {
                      field.onChange(cep);
                      handleCepChange(cep);
                    }}
                    mask={maskCEP}
                    unmask={onlyDigits}
                    aria-label="CEP"
                    inputMode="numeric"
                    placeholder="00000-000"
                    suffix={cepStatus === "loading" ? <LoadingOutlined /> : <span />}
                  />
                )}
              />
              {cepStatus === "unavailable" && (
                // Só o ícone: a coluna é estreita, e com texto o CEP não caberia no campo.
                <Tooltip title="Tentar de novo">
                  <Button
                    icon={<ReloadOutlined />}
                    aria-label="Tentar de novo"
                    onClick={() => void lookupCep(getValues(`addresses.${index}.zip_code`), true)}
                  />
                </Tooltip>
              )}
            </Space.Compact>
          </FormField>
        </Col>
        <Col xs={24} sm={12} lg={12}>
          <FormField label="Logradouro" error={rowErrors?.street} required stacked>
            <Controller
              name={`addresses.${index}.street`}
              control={control}
              render={({ field }) => (
                <Input {...field} aria-label="Logradouro" placeholder="Rua, avenida..." />
              )}
            />
          </FormField>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <FormField label="Número" error={rowErrors?.number} stacked>
            <Controller
              name={`addresses.${index}.number`}
              control={control}
              render={({ field }) => (
                <Input {...field} aria-label="Número" placeholder="Vazio se não tiver" />
              )}
            />
          </FormField>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <FormField label="Complemento" error={rowErrors?.complement} stacked>
            <Controller
              name={`addresses.${index}.complement`}
              control={control}
              render={({ field }) => (
                <Input {...field} aria-label="Complemento" placeholder="Opcional" />
              )}
            />
          </FormField>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <FormField label="Bairro" error={rowErrors?.neighborhood} required stacked>
            <Controller
              name={`addresses.${index}.neighborhood`}
              control={control}
              render={({ field }) => <Input {...field} aria-label="Bairro" />}
            />
          </FormField>
        </Col>
        <Col xs={24} sm={12} lg={7}>
          <FormField label="Cidade/UF" error={rowErrors?.city_id} stacked>
            <Input
              value={cityName ? `${cityName}/${uf}` : ""}
              aria-label="Cidade/UF"
              placeholder="Preenchida pelo CEP"
              disabled
            />
          </FormField>
        </Col>
        <Col xs={24} sm={12} lg={5}>
          <FormField label="Principal" stacked>
            <Space>
              <Controller
                name={`addresses.${index}.is_primary`}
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
                aria-label="Remover endereço"
                onClick={onRemove}
              />
            </Space>
          </FormField>
        </Col>
      </Row>
    </div>
  );
}
