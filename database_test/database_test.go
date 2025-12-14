package database_test

import (
	"database/sql"
	"testing"

	"go-database"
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
