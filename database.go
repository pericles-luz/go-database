package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	// Drivers de banco de dados
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
	_ "github.com/mattn/go-sqlite3"
)

// Database estrutura principal para gerenciar conexão com banco de dados
type Database struct {
	database *sql.DB
	res      sql.Result
	engine   string
	name     string
}

// NewDatabase cria uma nova instância de Database com configuração
func NewDatabase(cfg *Config) (*Database, error) {
	// 1. Validação
	if cfg == nil {
		return nil, errors.New("no configuration provided")
	}

	// 2. Aplicar valores padrão
	if cfg.Engine == "" {
		cfg.Engine = ENGINE_MYSQL
	}

	if cfg.Port == 0 {
		switch cfg.Engine {
		case ENGINE_MYSQL:
			cfg.Port = DefaultMySQLPort
		case ENGINE_POSTGRES:
			cfg.Port = DefaultPostgresPort
		}
	}

	// 3. Gerar DSN
	dsn, err := cfg.GetDSN()
	if err != nil {
		return nil, fmt.Errorf("failed to generate DSN: %w", err)
	}

	// 4. Criar estrutura Database
	database := &Database{
		engine: cfg.Engine,
		name:   cfg.Name,
	}

	if database.name == "" {
		database.name = cfg.DBName
	}

	// 5. Estabelecer conexão com timeout
	ctx, cancel := context.WithTimeout(context.Background(), DefaultConnTimeout)
	defer cancel()

	if err := database.openDBWithStartupWait(ctx, cfg.Engine, dsn); err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// 6. Configurar pool de conexões
	database.configureConnectionPool(
		DefaultMaxOpenConns,
		DefaultMaxIdleConns,
		DefaultConnMaxLifetime,
	)

	// 7. Verificar conexão final
	if err := database.database.PingContext(ctx); err != nil {
		database.database.Close()
		database.database = nil
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return database, nil
}

// NewDatabaseWithConnection cria uma nova instância de Database com uma conexão existente
func NewDatabaseWithConnection(db *sql.DB) *Database {
	return &Database{
		database: db,
	}
}

// GetDatabase retorna a conexão *sql.DB subjacente
func (db *Database) GetDatabase() *sql.DB {
	return db.database
}

// SetEngine define a engine do banco de dados
func (db *Database) SetEngine(engine string) {
	db.engine = engine
}

// IsMySQL verifica se a engine é MySQL
func (db *Database) IsMySQL() bool {
	return db.engine == ENGINE_MYSQL
}

// IsPostgres verifica se a engine é PostgreSQL
func (db *Database) IsPostgres() bool {
	return db.engine == ENGINE_POSTGRES
}

// IsSQLite verifica se a engine é SQLite
func (db *Database) IsSQLite() bool {
	return db.engine == ENGINE_SQLITE
}

// GetName retorna o nome da conexão
func (db *Database) GetName() string {
	return db.name
}

// SetName define o nome da conexão
func (db *Database) SetName(name string) {
	db.name = name
}

// Close fecha a conexão com o banco de dados
func (db *Database) Close() error {
	if db.database == nil {
		return nil
	}
	return db.database.Close()
}

// IsConnected verifica se a conexão com o banco está ativa
func (db *Database) IsConnected() bool {
	if db.database == nil {
		return false
	}

	ctx, cancelfunc := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelfunc()

	err := db.database.PingContext(ctx)
	return err == nil
}

// openDBWithStartupWait abre conexão com retry e timeout
func (db *Database) openDBWithStartupWait(ctx context.Context, engine, dsn string) error {
	var err error
	db.database, err = sql.Open(engine, dsn)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	// Retry logic para aguardar banco estar disponível
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			db.database.Close()
			db.database = nil
			return fmt.Errorf("timeout waiting for database: %w", ctx.Err())
		case <-ticker.C:
			if err := db.database.PingContext(ctx); err == nil {
				return nil
			}
		}
	}
}

// configureConnectionPool configura limites do pool de conexões
func (db *Database) configureConnectionPool(maxOpen, maxIdle int, maxLifetime time.Duration) {
	if db.database == nil {
		return
	}
	db.database.SetMaxOpenConns(maxOpen)
	db.database.SetMaxIdleConns(maxIdle)
	db.database.SetConnMaxLifetime(maxLifetime)
}
