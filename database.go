package database

import (
	"context"
	"database/sql"
	"errors"
	"time"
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
	if cfg == nil {
		return nil, errors.New("no configuration provided")
	}

	// Por enquanto, apenas validamos a configuração
	// A conexão real será implementada posteriormente
	database := &Database{
		engine: cfg.Engine,
		name:   cfg.Name,
	}

	if database.name == "" {
		database.name = cfg.DBName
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
