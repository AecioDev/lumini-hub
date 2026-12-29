-- CFG-088: nome de usuário e e-mail únicos só entre os usuários não excluídos, no padrão do CFG-050.
--
-- Antes: users.username e users.email tinham constraint UNIQUE comum, então um usuário excluído (soft delete)
-- continuava ocupando os dois e recadastrá-los falhava no banco.
-- Agora: índices únicos parciais (WHERE deleted_at IS NULL), com os nomes que o AutoMigrate cria. Os nomes
-- *_key são os do Postgres para uma coluna criada como UNIQUE sem nome.
--
-- A tabela é do api.auth; o bloco só age se ela existir.

DO $$
BEGIN
  IF to_regclass('users') IS NOT NULL THEN
    ALTER TABLE users DROP CONSTRAINT IF EXISTS uni_users_username;
    ALTER TABLE users DROP CONSTRAINT IF EXISTS users_username_key;
    ALTER TABLE users DROP CONSTRAINT IF EXISTS uni_users_email;
    ALTER TABLE users DROP CONSTRAINT IF EXISTS users_email_key;
    CREATE UNIQUE INDEX IF NOT EXISTS idx_users_username ON users (username) WHERE deleted_at IS NULL;
    CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email ON users (email) WHERE deleted_at IS NULL;
  END IF;
END
$$;
