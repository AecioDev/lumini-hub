-- VND-001: documento opcional e celular único no cadastro de clientes.
--
-- 1. customers.document_number: a pessoa física pode não ter CPF, gravado como texto vazio. O índice
--    único passa a ignorar o vazio, para vários clientes sem documento conviverem. O nome do índice é o
--    mesmo de antes, e o AutoMigrate não altera a condição de um índice que já existe, por isso ele é
--    derrubado e recriado aqui.
-- 2. contact.contact: era único na tabela inteira (constraint uni_contact_contact), o que impedia dois
--    contatos com o mesmo telefone fixo ou e-mail. Passa a ser único só o celular de cliente não
--    excluído. Contatos de fornecedor ficam fora da regra.
--
-- Os índices têm os mesmos nomes e condições que o AutoMigrate do api.core cria num banco novo. Num
-- banco novo as tabelas ainda não existem quando o api.auth roda esta migração, então cada bloco só age
-- se a tabela existe. Não depende das colunas novas de contact, que o api.core cria depois.

DO $$
BEGIN
  IF to_regclass('customers') IS NOT NULL THEN
    DROP INDEX IF EXISTS idx_customers_document_number;
    CREATE UNIQUE INDEX idx_customers_document_number ON customers (document_number)
      WHERE deleted_at IS NULL AND document_number <> '';
  END IF;
  IF to_regclass('contact') IS NOT NULL THEN
    ALTER TABLE contact DROP CONSTRAINT IF EXISTS uni_contact_contact;
    CREATE UNIQUE INDEX IF NOT EXISTS idx_contact_customer_mobile ON contact (contact)
      WHERE type = 'MOBILE' AND customer_id IS NOT NULL AND deleted_at IS NULL;
  END IF;
END
$$;
