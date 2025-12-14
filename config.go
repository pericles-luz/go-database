package database

import (
	"errors"
	"fmt"
	"time"
)

const (
	ENGINE_SQLITE   = "sqlite3"
	ENGINE_MYSQL    = "mysql"
	ENGINE_POSTGRES = "postgres"

	// Constantes de configuração padrão
	DefaultMySQLPort       = 3306
	DefaultPostgresPort    = 5432
	DefaultMaxOpenConns    = 25
	DefaultMaxIdleConns    = 5
	DefaultConnMaxLifetime = 5 * time.Minute
	DefaultQueryTimeout    = 50 * time.Second
	DefaultConnTimeout     = 10 * time.Second
)

// Config estrutura de configuração para conexão com banco de dados
type Config struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	Engine   string
	Name     string
}

// GetDSN retorna o Data Source Name baseado na engine configurada
func (c *Config) GetDSN() (string, error) {
	// Validação básica
	if c.DBName == "" {
		return "", errors.New("dbname is required")
	}

	switch c.Engine {
	case ENGINE_MYSQL:
		return c.getMySQLDSN()
	case ENGINE_POSTGRES:
		return c.getPostgresDSN()
	case ENGINE_SQLITE:
		return c.getSQLiteDSN()
	default:
		return "", fmt.Errorf("invalid engine: %s", c.Engine)
	}
}

// getMySQLDSN gera DSN para MySQL
func (c *Config) getMySQLDSN() (string, error) {
	if c.Host == "" {
		return "", errors.New("host is required for mysql")
	}
	if c.User == "" {
		return "", errors.New("user is required for mysql")
	}

	dsn := ""
	if c.Password != "" {
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true", c.User, c.Password, c.Host, c.Port, c.DBName)
	} else {
		dsn = fmt.Sprintf("%s@tcp(%s:%d)/%s?parseTime=true", c.User, c.Host, c.Port, c.DBName)
	}

	return dsn, nil
}

// getPostgresDSN gera DSN para PostgreSQL
func (c *Config) getPostgresDSN() (string, error) {
	if c.Host == "" {
		return "", errors.New("host is required for postgres")
	}
	if c.User == "" {
		return "", errors.New("user is required for postgres")
	}

	dsn := ""
	if c.Password != "" {
		dsn = fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
			c.Host, c.Port, c.User, c.Password, c.DBName)
	} else {
		dsn = fmt.Sprintf("host=%s port=%d user=%s dbname=%s sslmode=disable",
			c.Host, c.Port, c.User, c.DBName)
	}

	return dsn, nil
}

// getSQLiteDSN gera DSN para SQLite
func (c *Config) getSQLiteDSN() (string, error) {
	if c.DBName == "" {
		return "", errors.New("dbname (file path) is required for sqlite")
	}
	return c.DBName, nil
}
