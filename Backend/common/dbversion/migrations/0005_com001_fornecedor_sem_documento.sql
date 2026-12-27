-- COM-001: documento opcional no cadastro de fornecedores.
--
-- O fornecedor pessoa física pode não ter CPF, gravado como texto vazio. O índice único passa a ignorar o
-- vazio, para vários fornecedores sem documento conviverem, como a 0003 fez em clientes. O nome do índice
-- é o mesmo de antes, e o AutoMigrate não altera a condição de um índice que já existe, por isso ele é
-- derrubado e recriado aqui. Nenhum fornecedor é alterado.
--
-- Num banco novo a tabela ainda não existe quando o api.auth roda esta migração, e o AutoMigrate do
-- api.core já cria o índice com a condição certa.

DO $$
BEGIN
  IF to_regclass('suppliers') IS NOT NULL THEN
    DROP INDEX IF EXISTS idx_suppliers_document_number;
    CREATE UNIQUE INDEX idx_suppliers_document_number ON suppliers (document_number)
      WHERE deleted_at IS NULL AND document_number <> '';
  END IF;
END
$$;
