import { api } from "../common/api";
import type { ApiResponse } from "@/types/common";
import type { CepAddress } from "@/types/address-contact";

export const cepService = {
  // `cep` só com os 8 dígitos. CEP inexistente responde 404; consulta fora do ar, 502.
  async lookup(cep: string): Promise<CepAddress> {
    const { data } = await api.get<ApiResponse<CepAddress>>(`/cep/${cep}`);
    return data.data!;
  },
};
