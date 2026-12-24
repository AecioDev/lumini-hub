import { useEffect, useId, type FormEvent } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { Input, Modal, Select } from "antd";
import { Controller, useForm } from "react-hook-form";
import { FormField } from "@/components/common/FormField";
import { MaskedInput } from "@/components/common/MaskedInput";
import { useFeedback } from "@/hooks/useFeedback";
import { citySchema, type CityFormValues } from "@/schemas/city-schema";
import { cityService } from "@/services/cities/city-service";
import type { City } from "@/types/address-contact";
import { getApiErrorMessage, getApiFieldErrors } from "@/utils/api-error";
import { BRAZILIAN_STATES, matchesState } from "@/utils/brazilian-states";
import { onlyDigits } from "@/utils/masks";

const STATE_OPTIONS = BRAZILIAN_STATES.map(({ uf, name }) => ({ value: uf, label: `${uf} - ${name}` }));

const maskIBGECode = (value: string) => onlyDigits(value).slice(0, 7);

const isCityField = (field: string): field is keyof CityFormValues =>
  ["name", "uf", "ibge_code"].includes(field);

interface CityCreateModalProps {
  open: boolean;
  initialName: string;
  onClose: () => void;
  /** Recebe a cidade cadastrada, ou a que já existia com esse nome no estado. */
  onSaved: (city: City) => void;
}

// Cadastro rápido de cidade, aberto de dentro do formulário de outro cadastro (exceção à regra de não usar
// modal para formulários: só para cadastro de apoio, com poucos campos).
export function CityCreateModal({ open, initialName, onClose, onSaved }: CityCreateModalProps) {
  const feedback = useFeedback();
  const formId = useId();
  const {
    control,
    handleSubmit,
    reset,
    setError,
    formState: { errors, isSubmitting },
  } = useForm<CityFormValues>({
    resolver: zodResolver(citySchema),
    defaultValues: { name: "", uf: "", ibge_code: "" },
  });

  useEffect(() => {
    if (open) reset({ name: initialName, uf: "", ibge_code: "" });
  }, [open, initialName, reset]);

  const save = async (values: CityFormValues) => {
    try {
      onSaved(await cityService.create(values));
    } catch (error) {
      const fieldErrors = Object.entries(getApiFieldErrors(error));
      for (const [field, message] of fieldErrors) {
        if (isCityField(field)) setError(field, { type: "server", message });
      }
      if (!fieldErrors.some(([field]) => isCityField(field))) {
        feedback.error(getApiErrorMessage(error, "Erro ao cadastrar a cidade. Tente novamente."));
      }
    }
  };

  // No React, o envio se propaga pelos componentes, mesmo com o modal fora do formulário no HTML: sem o
  // stopPropagation, salvar a cidade enviaria também o cadastro em volta.
  const handleFormSubmit = (event: FormEvent) => {
    event.stopPropagation();
    void handleSubmit(save)(event);
  };

  return (
    <Modal
      title="Nova cidade"
      open={open}
      onCancel={() => {
        if (!isSubmitting) onClose();
      }}
      maskClosable={false}
      okText="Salvar cidade"
      okButtonProps={{ htmlType: "submit", form: formId, loading: isSubmitting }}
      cancelText="Cancelar"
      cancelButtonProps={{ disabled: isSubmitting }}
      width={420}
    >
      <form id={formId} onSubmit={handleFormSubmit} noValidate>
        <FormField label="Cidade" error={errors.name} required stacked>
          <Controller
            name="name"
            control={control}
            render={({ field }) => <Input {...field} aria-label="Nome da cidade" />}
          />
        </FormField>
        <FormField label="Estado" error={errors.uf} required stacked>
          <Controller
            name="uf"
            control={control}
            render={({ field }) => (
              <Select
                {...field}
                value={field.value || undefined}
                aria-label="Estado"
                placeholder="Selecione o estado"
                showSearch
                filterOption={(search, option) => matchesState(search, option?.label ?? "")}
                options={STATE_OPTIONS}
              />
            )}
          />
        </FormField>
        <FormField label="Código IBGE" error={errors.ibge_code} stacked>
          <Controller
            name="ibge_code"
            control={control}
            render={({ field }) => (
              <MaskedInput
                {...field}
                mask={maskIBGECode}
                unmask={onlyDigits}
                aria-label="Código IBGE"
                inputMode="numeric"
                placeholder="Opcional, 7 números"
              />
            )}
          />
        </FormField>
      </form>
    </Modal>
  );
}
