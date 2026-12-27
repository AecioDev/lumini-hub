import { useEffect, useRef, useState } from "react";
import { DeleteOutlined, LoadingOutlined, PlusOutlined, ReloadOutlined } from "@ant-design/icons";
import { Button, Col, Empty, Input, Modal, Radio, Row, Space, Tooltip, theme } from "antd";
import { Controller, useFieldArray, useFormContext, useWatch } from "react-hook-form";
import { FormField } from "@/components/common/FormField";
import { MaskedInput } from "@/components/common/MaskedInput";
import { EMPTY_ADDRESS, type AddressesFormSection } from "@/schemas/address-contact-schema";
import { cepService } from "@/services/cep/cep-service";
import type { CepAddress } from "@/types/address-contact";
import { isNotFoundError } from "@/utils/api-error";
import { maskCEP, onlyDigits } from "@/utils/masks";
import { foldText } from "@/utils/text";
import { CitySelect, type SelectedCity } from "./CitySelect";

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

// Só avisos: o CEP é um auxílio, e o endereço pode ser preenchido à mão.
const CEP_WARNINGS: Partial<Record<CepStatus, string>> = {
  not_found: "CEP não encontrado. Confira os números ou preencha o endereço à mão.",
  unavailable: "Não foi possível consultar o CEP agora. Tente de novo ou preencha o endereço à mão.",
};

const NO_CITY: SelectedCity = { id: 0, name: "", uf: "" };

const cityLabel = (name: string, uf: string) => (name ? `${name}/${uf}` : "");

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
  const [cityId, cityName, uf] = useWatch({
    control,
    name: [`addresses.${index}.city_id`, `addresses.${index}.city_name`, `addresses.${index}.uf`],
  });
  // Endereço encontrado que trocaria algo já preenchido: aguarda a resposta do usuário. Fica guardado ao
  // fechar, para o texto não sumir durante a animação.
  const [foundToConfirm, setFoundToConfirm] = useState<CepAddress | null>(null);
  const [confirmOpen, setConfirmOpen] = useState(false);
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

  // O que a última consulta preencheu. Um campo que ainda tem esse valor não foi digitado pelo usuário.
  const filledByCep = useRef({ street: "", neighborhood: "", cityId: 0 });

  const setCity = (city: SelectedCity) => {
    const base = `addresses.${indexRef.current}` as const;
    setValue(`${base}.city_id`, city.id);
    setValue(`${base}.city_name`, city.name);
    setValue(`${base}.uf`, city.uf);
    if (city.id) clearErrors(`${base}.city_id`);
  };

  const chooseCity = (city: SelectedCity) => {
    filledByCep.current.cityId = 0; // escolhida pelo usuário: uma nova consulta que falhe não a apaga
    setCity(city);
  };

  // Apaga o que veio do CEP anterior e mantém o que o usuário digitou ou escolheu.
  const clearFilledByCep = () => {
    const base = `addresses.${indexRef.current}` as const;
    const { street, neighborhood, cityId: filledCityId } = filledByCep.current;
    if (street && getValues(`${base}.street`) === street) setValue(`${base}.street`, "");
    if (neighborhood && getValues(`${base}.neighborhood`) === neighborhood) {
      setValue(`${base}.neighborhood`, "");
    }
    if (filledCityId && getValues(`${base}.city_id`) === filledCityId) setCity(NO_CITY);
    filledByCep.current = { street: "", neighborhood: "", cityId: 0 };
  };

  // Compara cada campo da tela com o encontrado, sem diferenciar maiúsculas, acentos e espaços a mais. O
  // que a consulta trouxe vazio (cidade de CEP único não tem logradouro nem bairro) não conta como diferente.
  const compareWithFound = (found: CepAddress) => {
    const { street, neighborhood, city_name, uf: currentUf } = getValues(`addresses.${indexRef.current}`);
    const compare = (current: string, next: string) => ({
      isEmpty: foldText(current) === "",
      isDifferent: foldText(next) !== "" && foldText(current) !== foldText(next),
    });
    return {
      street: compare(street, found.street),
      neighborhood: compare(neighborhood, found.neighborhood),
      city: compare(cityLabel(city_name, currentUf), cityLabel(found.city_name, found.uf)),
    };
  };

  const wouldOverwrite = (found: CepAddress) =>
    Object.values(compareWithFound(found)).some(({ isEmpty, isDifferent }) => !isEmpty && isDifferent);

  // Preenche só o que é diferente: o que já estava igual continua valendo como digitado pelo usuário.
  const applyFound = (found: CepAddress) => {
    const base = `addresses.${indexRef.current}` as const;
    const comparison = compareWithFound(found);
    for (const field of ["street", "neighborhood"] as const) {
      if (!comparison[field].isDifferent) continue;
      setValue(`${base}.${field}`, found[field]);
      clearErrors(`${base}.${field}`);
      filledByCep.current[field] = found[field];
    }
    if (comparison.city.isDifferent) {
      setCity({ id: found.city_id, name: found.city_name, uf: found.uf });
      filledByCep.current.cityId = found.city_id;
    }
  };

  const lookupCep = async (cep: string) => {
    const current = ++lastLookup.current;
    // Já no início: salvar durante a consulta não pode gravar o CEP novo com o endereço do anterior.
    clearFilledByCep();
    setCepStatus("loading");
    try {
      const found = await cepService.lookup(cep);
      if (current !== lastLookup.current) return;
      setCepStatus("idle");
      if (wouldOverwrite(found)) {
        setFoundToConfirm(found);
        setConfirmOpen(true);
      } else {
        applyFound(found);
      }
    } catch (error) {
      if (current !== lastLookup.current) return;
      setCepStatus(isNotFoundError(error) ? "not_found" : "unavailable");
    }
  };

  const handleCepChange = (cep: string) => {
    setConfirmOpen(false); // a pergunta era sobre o CEP anterior
    if (cep.length === 8) {
      void lookupCep(cep);
    } else {
      lastLookup.current++; // descarta uma consulta ainda em andamento
      setCepStatus("idle");
    }
  };

  const cepWarning = CEP_WARNINGS[cepStatus];

  return (
    <div style={{ borderBottom: `1px solid ${token.colorBorderSecondary}`, marginBottom: 16 }}>
      <Row gutter={16}>
        <Col xs={24} sm={12} lg={6}>
          <FormField
            label="CEP"
            error={rowErrors?.zip_code}
            warning={cepWarning}
            required
            stacked
          >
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
              {cepWarning && (
                // Só o ícone: a coluna é estreita, e com texto o CEP não caberia no campo.
                <Tooltip title="Tentar de novo">
                  <Button
                    icon={<ReloadOutlined />}
                    aria-label="Tentar de novo"
                    onClick={() => void lookupCep(getValues(`addresses.${index}.zip_code`))}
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
          <FormField label="Cidade/UF" error={rowErrors?.city_id} required stacked>
            <CitySelect value={{ id: cityId, name: cityName, uf }} onChange={chooseCity} />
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
      <Modal
        title="Usar este endereço?"
        open={confirmOpen}
        okText="Usar este endereço"
        onOk={() => {
          if (foundToConfirm) applyFound(foundToConfirm);
          setConfirmOpen(false);
        }}
        cancelText="Manter o que está"
        onCancel={() => setConfirmOpen(false)}
        width={420}
      >
        {foundToConfirm && <FoundAddress found={foundToConfirm} />}
      </Modal>
    </div>
  );
}

function FoundAddress({ found }: { found: CepAddress }) {
  return (
    <div style={{ overflowWrap: "anywhere" }}>
      <p style={{ marginTop: 0 }}>
        O CEP {maskCEP(found.zip_code)} é de um endereço diferente do que está preenchido:
      </p>
      {[found.street, found.neighborhood, cityLabel(found.city_name, found.uf)]
        .filter(Boolean)
        .map((line, index) => (
          <div key={index} style={{ fontWeight: 500 }}>
            {line}
          </div>
        ))}
      <p style={{ marginBottom: 0 }}>O número e o complemento não mudam.</p>
    </div>
  );
}
