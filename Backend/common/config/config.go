package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config armazena todas as configurações da aplicação
type Config struct {
	Server    ServerConfig
	Database  DatabaseConfig
	JWT       JWTConfig
	Security  SecurityConfig
	Services  ServicesConfig
	Bootstrap BootstrapAdminConfig
	App       AppConfig
}

// AppConfig armazena configurações gerais da aplicação
type AppConfig struct {
	Env string // Ex: "development", "production", "test"
}

// ServerConfig armazena configurações do servidor HTTP
type ServerConfig struct {
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

// DatabaseConfig armazena configurações do banco de dados
type DatabaseConfig struct {
	Host         string
	Port         string
	User         string
	Password     string
	DBName       string
	SSLMode      string
	DatabaseLink string
	// AutoMigrate liga/desliga o AutoMigrate dos serviços ao subir (DB_AUTO_MIGRATE).
	// Ligado por padrão pra um banco vazio subir sozinho; em produção com dados
	// reais o operador desliga explicitamente (DB_AUTO_MIGRATE=false).
	AutoMigrate bool
	// Limites do pool de conexões, por serviço (ver database.InitDB).
	MaxOpenConns    int           // DB_MAX_OPEN_CONNS
	MaxIdleConns    int           // DB_MAX_IDLE_CONNS
	ConnMaxLifetime time.Duration // DB_CONN_MAX_LIFETIME_MIN
	ConnMaxIdleTime time.Duration // DB_CONN_MAX_IDLE_MIN
}

// JWTConfig armazena configurações do JWT
type JWTConfig struct {
	Secret          string
	AccessTokenExp  time.Duration
	RefreshTokenExp time.Duration
}

// ServicesConfig armazena o endereço dos outros microsserviços, para as chamadas internas entre eles
// (que não passam pelo gateway).
type ServicesConfig struct {
	// CoreURL é o endereço do api.core (CORE_SERVICE_URL, o mesmo nome que o gateway usa), usado, por
	// exemplo, pelo api.auth para pedir o envio de e-mail. Sem barra no fim.
	CoreURL string
}

// SecurityConfig armazena chaves usadas pra criptografar dados sensíveis
// reversíveis (diferente de hash irreversível, ex. senha de usuário/bcrypt).
type SecurityConfig struct {
	// CertificateEncryptionKey é uma chave AES-256 em hex (64 caracteres),
	// usada pra criptografar/decriptografar a senha do certificado digital
	// A1 de uma empresa (ver utils.EncryptAES/DecryptAES). Gerar com
	// `openssl rand -hex 32`.
	CertificateEncryptionKey string
	// CookieSecure põe o atributo Secure nos cookies de login (COOKIE_SECURE). Exige HTTPS.
	// Ausente ou em branco vale true só com APP_ENV=production.
	CookieSecure bool
}

// BootstrapAdminConfig armazena as credenciais do primeiro usuário ADMIN, criado
// só no primeiro boot (banco sem usuários). Transitório: no multi-tenant quem
// provisiona o primeiro admin é o app comercial. Não há senha default de
// propósito — sem BOOTSTRAP_ADMIN_PASSWORD o admin simplesmente não é criado.
type BootstrapAdminConfig struct {
	Username string
	Password string
	Email    string
}

// String e GoString omitem a senha, pra BOOTSTRAP_ADMIN_PASSWORD não vazar se alguém
// imprimir o Config (ou este campo) com %v, %+v ou %#v.
func (b BootstrapAdminConfig) String() string {
	return fmt.Sprintf("{Username:%s Email:%s Password:<omitida>}", b.Username, b.Email)
}

func (b BootstrapAdminConfig) GoString() string { return b.String() }

// Load carrega as configurações do ambiente
func Load() (*Config, error) {
	// Carregar variáveis de ambiente do arquivo .env se existir
	// Tenta buscar no diretório atual, um nível acima ou dois níveis acima (útil para microsserviços)
	_ = godotenv.Load()
	_ = godotenv.Load("../.env")
	_ = godotenv.Load("../../.env")
	_ = godotenv.Load("../../../.env")

	// Configurações do servidor
	port := getEnv("SERVER_PORT", "4000")
	readTimeout, _ := strconv.Atoi(getEnv("SERVER_READ_TIMEOUT", "10"))
	writeTimeout, _ := strconv.Atoi(getEnv("SERVER_WRITE_TIMEOUT", "10"))
	idleTimeout, _ := strconv.Atoi(getEnv("SERVER_IDLE_TIMEOUT", "60"))

	// Configurações do banco de dados
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "postgres")
	dbName := getEnv("DB_NAME", "erp_system")
	dbSSLMode := getEnv("DB_SSLMODE", "disable")
	dbLink := getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/erp_system?sslmode=disable")
	dbAutoMigrate, err := getEnvBool("DB_AUTO_MIGRATE", true)
	if err != nil {
		return nil, err
	}

	maxOpenConns, err := getEnvPositiveInt("DB_MAX_OPEN_CONNS", 20)
	if err != nil {
		return nil, err
	}
	maxIdleConns, err := getEnvPositiveInt("DB_MAX_IDLE_CONNS", 5)
	if err != nil {
		return nil, err
	}
	if maxIdleConns > maxOpenConns {
		origin := ""
		if strings.TrimSpace(os.Getenv("DB_MAX_IDLE_CONNS")) == "" {
			origin = ", o padrão, pois a variável não foi definida"
		}
		return nil, fmt.Errorf("DB_MAX_IDLE_CONNS (%d%s) não pode ser maior que DB_MAX_OPEN_CONNS (%d): defina DB_MAX_IDLE_CONNS com um valor até %d",
			maxIdleConns, origin, maxOpenConns, maxOpenConns)
	}
	connMaxLifetime, err := getEnvPositiveInt("DB_CONN_MAX_LIFETIME_MIN", 30)
	if err != nil {
		return nil, err
	}
	connMaxIdleTime, err := getEnvPositiveInt("DB_CONN_MAX_IDLE_MIN", 5)
	if err != nil {
		return nil, err
	}

	// Configurações do JWT
	jwtSecret := getEnv("JWT_SECRET", "your-secret-key")
	jwtAccessExp, _ := strconv.Atoi(getEnv("JWT_ACCESS_EXP", "15"))      // 15 minutos
	jwtRefreshExp, _ := strconv.Atoi(getEnv("JWT_REFRESH_EXP", "10080")) // 7 dias

	// Chave de criptografia de dados sensíveis reversíveis
	certificateEncryptionKey := getEnv("CERTIFICATE_ENCRYPTION_KEY", "")

	// Primeiro usuário ADMIN (sem default de senha)
	bootstrapAdmin := BootstrapAdminConfig{
		Username: getEnv("BOOTSTRAP_ADMIN_USERNAME", "admin"),
		Password: getEnv("BOOTSTRAP_ADMIN_PASSWORD", ""),
		Email:    getEnv("BOOTSTRAP_ADMIN_EMAIL", ""),
	}

	// Configurações gerais da aplicação. Sem APP_ENV o ambiente fica vazio, que é o modo
	// seguro (log do banco sem valores): esquecer a variável nunca liga o log verboso.
	appEnv := getEnv("APP_ENV", defaultAppEnv)
	cookieSecure, err := getEnvBool("COOKIE_SECURE", appEnv == "production")
	if err != nil {
		return nil, err
	}

	return &Config{
		Server: ServerConfig{
			Port:         port,
			ReadTimeout:  time.Duration(readTimeout) * time.Second,
			WriteTimeout: time.Duration(writeTimeout) * time.Second,
			IdleTimeout:  time.Duration(idleTimeout) * time.Second,
		},
		Database: DatabaseConfig{
			Host:         dbHost,
			Port:         dbPort,
			User:         dbUser,
			Password:     dbPassword,
			DBName:       dbName,
			SSLMode:      dbSSLMode,
			DatabaseLink: dbLink,
			AutoMigrate:  dbAutoMigrate,

			MaxOpenConns:    maxOpenConns,
			MaxIdleConns:    maxIdleConns,
			ConnMaxLifetime: time.Duration(connMaxLifetime) * time.Minute,
			ConnMaxIdleTime: time.Duration(connMaxIdleTime) * time.Minute,
		},
		JWT: JWTConfig{
			Secret:          jwtSecret,
			AccessTokenExp:  time.Duration(jwtAccessExp) * time.Minute,
			RefreshTokenExp: time.Duration(jwtRefreshExp) * time.Minute,
		},
		Security: SecurityConfig{
			CertificateEncryptionKey: certificateEncryptionKey,
			CookieSecure:             cookieSecure,
		},
		Services: ServicesConfig{
			CoreURL: strings.TrimRight(getEnv("CORE_SERVICE_URL", "http://localhost:4002"), "/"),
		},
		Bootstrap: bootstrapAdmin,
		App: AppConfig{
			Env: appEnv,
		},
	}, nil
}

// DSN retorna a string de conexão com o banco de dados
func (c *DatabaseConfig) DSN() string {
	if c.DatabaseLink != "" {
		return c.DatabaseLink
	}

	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode,
	)
}

// getEnv retorna o valor da variável de ambiente ou o valor padrão
// defaultAppEnv é o ambiente quando APP_ENV não está definido. Precisa ser diferente de
// "development": em development o log do banco mostra todo SQL com os valores (inclusive
// hash de senha), e um deploy que esquecesse a variável voltaria a vazar isso.
const defaultAppEnv = ""

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

// getEnvBool lê uma variável booleana. Valor inválido é erro (em vez de cair
// no default em silêncio): um "DB_AUTO_MIGRATE=flase" digitado errado não pode
// deixar o AutoMigrate ligado em produção sem ninguém perceber.
func getEnvBool(key string, defaultValue bool) (bool, error) {
	value, exists := os.LookupEnv(key)
	if !exists || strings.TrimSpace(value) == "" {
		return defaultValue, nil
	}
	parsed, err := strconv.ParseBool(strings.TrimSpace(value))
	if err != nil {
		return false, fmt.Errorf("%s inválido (%q): use true ou false", key, value)
	}
	return parsed, nil
}

// getEnvPositiveInt lê um inteiro maior que zero. Ausente ou em branco vale o padrão; qualquer
// outra coisa é erro, como em getEnvBool. Zero não passa porque, para o database/sql, significa
// "sem limite".
func getEnvPositiveInt(key string, defaultValue int) (int, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return defaultValue, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return 0, fmt.Errorf("%s inválido (%q): use um número inteiro maior que zero", key, value)
	}
	return parsed, nil
}
