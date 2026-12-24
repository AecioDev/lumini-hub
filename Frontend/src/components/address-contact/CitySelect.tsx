import { useEffect, useRef, useState } from "react";
import { PlusOutlined } from "@ant-design/icons";
import { Button, Select, Space, Spin, Tooltip } from "antd";
import { useDebouncedValue } from "@/hooks/useDebouncedValue";
import { cityService } from "@/services/cities/city-service";
import type { City } from "@/types/address-contact";
import { CityCreateModal } from "./CityCreateModal";

const PAGE_SIZE = 20;

export type SelectedCity = Pick<City, "id" | "name" | "uf">;

const cityLabel = (city: SelectedCity) => `${city.name}/${city.uf}`;

interface CitySelectProps {
  /** Cidade escolhida; `id` 0 é "nenhuma". O nome vem junto: a cidade gravada aparece sem buscar. */
  value: SelectedCity;
  onChange: (city: SelectedCity) => void;
}

interface SearchResult {
  term: string;
  cities: City[];
  failed: boolean;
}

// Escolha de cidade com busca no servidor e botão para cadastrar a que faltar.
export function CitySelect({ value, onChange }: CitySelectProps) {
  const [open, setOpen] = useState(false);
  const [search, setSearch] = useState("");
  const [result, setResult] = useState<SearchResult | null>(null);
  const [modalOpen, setModalOpen] = useState(false);
  const [newCityName, setNewCityName] = useState("");
  const term = search.trim();
  const debouncedTerm = useDebouncedValue(term);

  // O que foi digitado na busca, para começar o cadastro. O Select limpa o próprio texto ao fechar a
  // lista, e clicar no botão de cadastrar fecha a lista: essa limpeza não conta.
  const typedText = useRef("");
  const isOpen = useRef(false);

  const handleOpenChange = (next: boolean) => {
    isOpen.current = next;
    setOpen(next);
  };

  const handleSearch = (text: string) => {
    if (text !== "" || isOpen.current) typedText.current = text;
    setSearch(text);
  };

  useEffect(() => {
    if (!open) return;
    let cancelled = false;
    setResult(null);
    cityService
      .filter({ search: debouncedTerm, page_no: 1, page_size: PAGE_SIZE })
      .then(({ data }) => {
        if (!cancelled) setResult({ term: debouncedTerm, cities: data, failed: false });
      })
      .catch(() => {
        if (!cancelled) setResult({ term: debouncedTerm, cities: [], failed: true });
      });
    return () => {
      cancelled = true;
    };
  }, [open, debouncedTerm]);

  // Só mostra o resultado do texto atual: com a lista anterior na tela, um Enter escolheria a cidade errada.
  const current = result?.term === term ? result : null;

  const renderEmpty = () => {
    if (!current) return <Spin size="small" />;
    if (current.failed) return "Não foi possível buscar as cidades. Tente de novo.";
    return "Nenhuma cidade encontrada. Cadastre pelo botão ao lado.";
  };

  const choose = (city: SelectedCity) => {
    typedText.current = "";
    onChange(city);
  };

  const openModal = () => {
    setNewCityName(typedText.current.trim());
    typedText.current = "";
    setModalOpen(true);
  };

  return (
    <>
      <Space.Compact style={{ width: "100%" }}>
        <Select
          style={{ flex: 1, minWidth: 0 }}
          aria-label="Cidade/UF"
          placeholder="Busque a cidade"
          showSearch
          labelInValue
          filterOption={false}
          popupMatchSelectWidth={false}
          value={value.id ? { value: value.id, label: cityLabel(value) } : undefined}
          onDropdownVisibleChange={handleOpenChange}
          onSearch={handleSearch}
          onSelect={(_, option) => choose(option.city)}
          options={(current?.cities ?? []).map((city) => ({
            value: city.id,
            label: cityLabel(city),
            city,
          }))}
          notFoundContent={renderEmpty()}
        />
        <Tooltip title="Cadastrar cidade">
          <Button icon={<PlusOutlined />} aria-label="Cadastrar cidade" onClick={openModal} />
        </Tooltip>
      </Space.Compact>
      <CityCreateModal
        open={modalOpen}
        initialName={newCityName}
        onClose={() => setModalOpen(false)}
        onSaved={(city) => {
          setModalOpen(false);
          choose(city);
        }}
      />
    </>
  );
}
