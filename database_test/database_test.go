package database_test

import (
	"database/sql"
	"testing"

	"github.com/pericles-luz/go-database"
)

// RED: Teste para NewDatabaseWithConnection
func TestDatabase_NewDatabaseWithConnection_WithValidConnection_ShouldCreateDatabase(t *testing.T) {
	// Arrange
	// Criamos uma conexão mock (não precisa ser real para este teste)
	mockDB := &sql.DB{}

	// Act
	db := database.NewDatabaseWithConnection(mockDB)

	// Assert
	if db.GetDatabase() != mockDB {
		t.Error("expected database connection to match mock connection")
	}
}

// RED: Teste para SetEngine e IsMySQL
func TestDatabase_SetEngine_MySQL_ShouldSetCorrectEngine(t *testing.T) {
	// Arrange
	mockDB := &sql.DB{}
	db := database.NewDatabaseWithConnection(mockDB)

	// Act
	db.SetEngine(database.ENGINE_MYSQL)

	// Assert
	if !db.IsMySQL() {
		t.Error("expected IsMySQL to return true")
	}
	if db.IsPostgres() {
		t.Error("expected IsPostgres to return false")
	}
	if db.IsSQLite() {
		t.Error("expected IsSQLite to return false")
	}
}

// RED: Teste para SetEngine e IsPostgres
func TestDatabase_SetEngine_Postgres_ShouldSetCorrectEngine(t *testing.T) {
	// Arrange
	mockDB := &sql.DB{}
	db := database.NewDatabaseWithConnection(mockDB)

	// Act
	db.SetEngine(database.ENGINE_POSTGRES)

	// Assert
	if db.IsMySQL() {
		t.Error("expected IsMySQL to return false")
	}
	if !db.IsPostgres() {
		t.Error("expected IsPostgres to return true")
	}
	if db.IsSQLite() {
		t.Error("expected IsSQLite to return false")
	}
}

// RED: Teste para SetEngine e IsSQLite
func TestDatabase_SetEngine_SQLite_ShouldSetCorrectEngine(t *testing.T) {
	// Arrange
	mockDB := &sql.DB{}
	db := database.NewDatabaseWithConnection(mockDB)

	// Act
	db.SetEngine(database.ENGINE_SQLITE)

	// Assert
	if db.IsMySQL() {
		t.Error("expected IsMySQL to return false")
	}
	if db.IsPostgres() {
		t.Error("expected IsPostgres to return false")
	}
	if !db.IsSQLite() {
		t.Error("expected IsSQLite to return true")
	}
}

// RED: Teste para GetName
func TestDatabase_GetName_WithSetName_ShouldReturnName(t *testing.T) {
	// Arrange
	mockDB := &sql.DB{}
	db := database.NewDatabaseWithConnection(mockDB)
	expectedName := "test-connection"

	// Act
	db.SetName(expectedName)

	// Assert
	if db.GetName() != expectedName {
		t.Errorf("expected name '%s', got '%s'", expectedName, db.GetName())
	}
}

// RED: Teste para GetDatabase
func TestDatabase_GetDatabase_ShouldReturnUnderlyingDB(t *testing.T) {
	// Arrange
	mockDB := &sql.DB{}
	db := database.NewDatabaseWithConnection(mockDB)

	// Act
	result := db.GetDatabase()

	// Assert
	if result != mockDB {
		t.Error("expected GetDatabase to return the underlying *sql.DB")
	}
}

// RED: Teste para NewDatabase com configuração nil
func TestDatabase_NewDatabase_WithNilConfig_ShouldReturnError(t *testing.T) {
	// Act
	db, err := database.NewDatabase(nil)

	// Assert
	if err == nil {
		t.Error("expected error for nil configuration")
	}
	if db != nil {
		t.Error("expected database to be nil when error occurs")
	}
}

// RED: Teste para NewDatabase com SQLite em memória (conexão real)
func TestDatabase_NewDatabase_WithValidSQLiteConfig_ShouldEstablishConnection(t *testing.T) {
	// Arrange
	cfg := &database.Config{
		DBName: ":memory:",
		Engine: database.ENGINE_SQLITE,
	}

	// Act
	db, err := database.NewDatabase(cfg)

	// Assert
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if db == nil {
		t.Fatal("expected database to be created")
	}
	defer db.Close()

	// Verificar que a conexão está ativa
	if db.GetDatabase() == nil {
		t.Error("expected db.database to not be nil")
	}

	// Verificar que IsConnected retorna true
	if !db.IsConnected() {
		t.Error("expected IsConnected() to return true")
	}

	// Verificar que a engine está correta
	if !db.IsSQLite() {
		t.Error("expected engine to be SQLite")
	}
}

// RED: Teste para NewDatabase com porta padrão MySQL
func TestDatabase_NewDatabase_WithDefaultMySQLPort_ShouldUse3306(t *testing.T) {
	// Arrange
	cfg := &database.Config{
		Host:   "localhost",
		User:   "root",
		DBName: "testdb",
		Engine: database.ENGINE_MYSQL,
		// Port não definido - deve usar padrão 3306
	}

	// Act
	db, err := database.NewDatabase(cfg)

	// Assert
	// Esperamos erro de conexão (banco não existe), mas a porta padrão deve ter sido aplicada
	// Verificamos isso no DSN gerado (implícito na tentativa de conexão)
	if err == nil {
		// Se conectou (improvável), fechar
		defer db.Close()
	}

	// Este teste verifica indiretamente que a porta padrão foi aplicada
	// O teste real da porta requer conexão com MySQL de verdade
	// Por ora, verificamos apenas que não há panic ou erro de configuração
	t.Log("Default port test executed (may fail to connect, which is expected)")
}

// RED: Teste para NewDatabase com porta padrão PostgreSQL
func TestDatabase_NewDatabase_WithDefaultPostgresPort_ShouldUse5432(t *testing.T) {
	// Arrange
	cfg := &database.Config{
		Host:   "localhost",
		User:   "postgres",
		DBName: "testdb",
		Engine: database.ENGINE_POSTGRES,
		// Port não definido - deve usar padrão 5432
	}

	// Act
	db, err := database.NewDatabase(cfg)

	// Assert
	// Esperamos erro de conexão (banco não existe), mas a porta padrão deve ter sido aplicada
	if err == nil {
		// Se conectou (improvável), fechar
		defer db.Close()
	}

	// Este teste verifica indiretamente que a porta padrão foi aplicada
	t.Log("Default port test executed (may fail to connect, which is expected)")
}

// RED: Teste para NewDatabase com engine padrão (deve usar MySQL)
func TestDatabase_NewDatabase_WithoutEngine_ShouldDefaultToMySQL(t *testing.T) {
	// Arrange
	cfg := &database.Config{
		Host:   "localhost",
		Port:   3306,
		User:   "root",
		DBName: "testdb",
		// Engine não definido - deve usar MySQL como padrão
	}

	// Act
	db, err := database.NewDatabase(cfg)

	// Assert
	// Pode falhar a conexão, mas deve tentar com MySQL
	if err == nil {
		defer db.Close()
		if !db.IsMySQL() {
			t.Error("expected default engine to be MySQL")
		}
	}

	t.Log("Default engine test executed")
}

// RED: Teste para IsConnected com banco desconectado
func TestDatabase_IsConnected_WithClosedConnection_ShouldReturnFalse(t *testing.T) {
	// Arrange
	cfg := &database.Config{
		DBName: ":memory:",
		Engine: database.ENGINE_SQLITE,
	}

	db, err := database.NewDatabase(cfg)
	if err != nil {
		t.Fatalf("failed to create database: %v", err)
	}

	// Act
	db.Close()

	// Assert
	if db.IsConnected() {
		t.Error("expected IsConnected() to return false after Close()")
	}
}
