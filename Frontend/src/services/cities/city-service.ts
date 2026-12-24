import { api } from "../common/api";
import type { ApiResponse } from "@/types/common";
import type {
  City,
  CityFilterRequest,
  CityListPaginated,
  CreateCityRequest,
} from "@/types/address-contact";

export const cityService = {
  async filter(payload: CityFilterRequest): Promise<CityListPaginated> {
    const { data } = await api.post<ApiResponse<CityListPaginated>>("/cities/filter", payload);
    return data.data!;
  },

  // Se a cidade já existir no estado, a API devolve a existente, sem erro.
  async create(payload: CreateCityRequest): Promise<City> {
    const { data } = await api.post<ApiResponse<City>>("/cities", payload);
    return data.data!;
  },
};
