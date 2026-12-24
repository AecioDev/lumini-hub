-- CFG-040: cidade cadastrada à mão, com o código IBGE opcional.
--
-- city.ibge_code era único na tabela inteira (constraint uni_city_ibge_code). A cidade cadastrada sem código
-- grava texto vazio, então a unicidade passa a valer só para o código preenchido de cidade não excluída, para
-- várias cidades sem código conviverem. Nenhuma cidade é alterada nem removida.
--
-- O índice tem o mesmo nome e a mesma condição que o AutoMigrate do api.core cria num banco novo, em que a
-- tabela ainda não existe quando o api.auth roda esta migração.

DO $$
BEGIN
  IF to_regclass('city') IS NOT NULL THEN
    ALTER TABLE city DROP CONSTRAINT IF EXISTS uni_city_ibge_code;
    CREATE UNIQUE INDEX IF NOT EXISTS idx_city_ibge_code ON city (ibge_code)
      WHERE deleted_at IS NULL AND ibge_code <> '';
  END IF;
END
$$;
