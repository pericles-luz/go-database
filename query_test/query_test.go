package query_test

import (
	"database/sql"
	"testing"

	_ "github.com/mattn/go-sqlite3"
	"github.com/pericles-luz/go-database"
)

// Helper para criar um banco SQLite em memória com dados de teste
func createTestDBWithData(t *testing.T) *database.Database {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("failed to open test database: %v", err)
	}

	// Criar tabela de teste
	_, err = db.Exec(`CREATE TABLE users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		email TEXT,
		age INTEGER
	)`)
	if err != nil {
		t.Fatalf("failed to create test table: %v", err)
	}

	// Inserir dados de teste
	_, err = db.Exec("INSERT INTO users (name, email, age) VALUES (?, ?, ?)", "John Doe", "john@example.com", 30)
	if err != nil {
		t.Fatalf("failed to insert test data: %v", err)
	}
	_, err = db.Exec("INSERT INTO users (name, email, age) VALUES (?, ?, ?)", "Jane Smith", "jane@example.com", 25)
	if err != nil {
		t.Fatalf("failed to insert test data: %v", err)
	}
	_, err = db.Exec("INSERT INTO users (name, email, age) VALUES (?, ?, ?)", "Bob Wilson", nil, 35)
	if err != nil {
		t.Fatalf("failed to insert test data: %v", err)
	}

	dbInstance := database.NewDatabaseWithConnection(db)
	dbInstance.SetEngine(database.ENGINE_SQLITE)
	return dbInstance
}

// RED: Teste para GetOne com resultado válido
func TestDatabase_GetOne_WithValidQuery_ShouldReturnValue(t *testing.T) {
	// Arrange
	db := createTestDBWithData(t)
	defer db.Close()

	// Act
	result, err := db.GetOne("SELECT name FROM users WHERE id = ?", 1)

	// Assert
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result == nil {
		t.Fatal("expected result to be non-nil")
	}
	expected := "John Doe"
	if string(result) != expected {
		t.Errorf("expected '%s', got '%s'", expected, string(result))
	}
}

// RED: Teste para GetOne sem resultado
func TestDatabase_GetOne_WithNoResults_ShouldReturnNil(t *testing.T) {
	// Arrange
	db := createTestDBWithData(t)
	defer db.Close()

	// Act
	result, err := db.GetOne("SELECT name FROM users WHERE id = ?", 999)

	// Assert
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result != nil {
		t.Errorf("expected nil result, got %v", result)
	}
}

// RED: Teste para GetOne com query inválida
func TestDatabase_GetOne_WithInvalidQuery_ShouldReturnError(t *testing.T) {
	// Arrange
	db := createTestDBWithData(t)
	defer db.Close()

	// Act
	_, err := db.GetOne("INVALID SQL QUERY")

	// Assert
	if err == nil {
		t.Error("expected error for invalid query")
	}
}

// RED: Teste para GetRecord com resultado válido
func TestDatabase_GetRecord_WithValidQuery_ShouldReturnRecord(t *testing.T) {
	// Arrange
	db := createTestDBWithData(t)
	defer db.Close()

	// Act
	record, err := db.GetRecord("SELECT * FROM users WHERE id = ?", 1)

	// Assert
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if record == nil {
		t.Fatal("expected record to be non-nil")
	}
	if record["name"] != "John Doe" {
		t.Errorf("expected name 'John Doe', got '%v'", record["name"])
	}
	if record["email"] != "john@example.com" {
		t.Errorf("expected email 'john@example.com', got '%v'", record["email"])
	}
}

// RED: Teste para GetRecord com valor NULL
func TestDatabase_GetRecord_WithNullValue_ShouldReturnRecordWithNil(t *testing.T) {
	// Arrange
	db := createTestDBWithData(t)
	defer db.Close()

	// Act
	record, err := db.GetRecord("SELECT * FROM users WHERE id = ?", 3)

	// Assert
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if record == nil {
		t.Fatal("expected record to be non-nil")
	}
	if record["name"] != "Bob Wilson" {
		t.Errorf("expected name 'Bob Wilson', got '%v'", record["name"])
	}
	if record["email"] != nil {
		t.Errorf("expected email to be nil, got '%v'", record["email"])
	}
}

// RED: Teste para GetRecord sem resultado
func TestDatabase_GetRecord_WithNoResults_ShouldReturnNil(t *testing.T) {
	// Arrange
	db := createTestDBWithData(t)
	defer db.Close()

	// Act
	record, err := db.GetRecord("SELECT * FROM users WHERE id = ?", 999)

	// Assert
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if record != nil {
		t.Errorf("expected nil record, got %v", record)
	}
}

// RED: Teste para GetRecord com query inválida
func TestDatabase_GetRecord_WithInvalidQuery_ShouldReturnError(t *testing.T) {
	// Arrange
	db := createTestDBWithData(t)
	defer db.Close()

	// Act
	_, err := db.GetRecord("INVALID SQL QUERY")

	// Assert
	if err == nil {
		t.Error("expected error for invalid query")
	}
}

// RED: Teste para GetRecords com múltiplos resultados
func TestDatabase_GetRecords_WithValidQuery_ShouldReturnRecords(t *testing.T) {
	// Arrange
	db := createTestDBWithData(t)
	defer db.Close()

	// Act
	records, err := db.GetRecords("SELECT * FROM users ORDER BY id")

	// Assert
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if records == nil {
		t.Fatal("expected records to be non-nil")
	}
	if len(records) != 3 {
		t.Errorf("expected 3 records, got %d", len(records))
	}
	if records[0]["name"] != "John Doe" {
		t.Errorf("expected first record name 'John Doe', got '%v'", records[0]["name"])
	}
	if records[1]["name"] != "Jane Smith" {
		t.Errorf("expected second record name 'Jane Smith', got '%v'", records[1]["name"])
	}
}

// RED: Teste para GetRecords com filtro
func TestDatabase_GetRecords_WithFilter_ShouldReturnFilteredRecords(t *testing.T) {
	// Arrange
	db := createTestDBWithData(t)
	defer db.Close()

	// Act
	records, err := db.GetRecords("SELECT * FROM users WHERE age > ? ORDER BY age", 25)

	// Assert
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(records) != 2 {
		t.Errorf("expected 2 records, got %d", len(records))
	}
	if records[0]["name"] != "John Doe" {
		t.Errorf("expected first record name 'John Doe', got '%v'", records[0]["name"])
	}
}

// RED: Teste para GetRecords sem resultados
func TestDatabase_GetRecords_WithNoResults_ShouldReturnEmptySlice(t *testing.T) {
	// Arrange
	db := createTestDBWithData(t)
	defer db.Close()

	// Act
	records, err := db.GetRecords("SELECT * FROM users WHERE age > ?", 100)

	// Assert
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if records == nil {
		t.Fatal("expected records to be non-nil")
	}
	if len(records) != 0 {
		t.Errorf("expected 0 records, got %d", len(records))
	}
}

// RED: Teste para GetRecords com query inválida
func TestDatabase_GetRecords_WithInvalidQuery_ShouldReturnError(t *testing.T) {
	// Arrange
	db := createTestDBWithData(t)
	defer db.Close()

	// Act
	_, err := db.GetRecords("INVALID SQL QUERY")

	// Assert
	if err == nil {
		t.Error("expected error for invalid query")
	}
}

// RED: Teste para verificar que GetOne adiciona LIMIT 1
func TestDatabase_GetOne_ShouldAddLimitOne(t *testing.T) {
	// Arrange
	db := createTestDBWithData(t)
	defer db.Close()

	// Act - mesmo com múltiplos resultados possíveis, deve retornar apenas 1
	result, err := db.GetOne("SELECT name FROM users")

	// Assert
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result == nil {
		t.Fatal("expected result to be non-nil")
	}
	// Deve retornar apenas um resultado
	if string(result) != "John Doe" {
		t.Errorf("expected 'John Doe', got '%s'", string(result))
	}
}

// RED: Teste para verificar que GetRecord adiciona LIMIT 1
func TestDatabase_GetRecord_ShouldAddLimitOne(t *testing.T) {
	// Arrange
	db := createTestDBWithData(t)
	defer db.Close()

	// Act - mesmo com múltiplos resultados possíveis, deve retornar apenas 1
	record, err := db.GetRecord("SELECT * FROM users")

	// Assert
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if record == nil {
		t.Fatal("expected record to be non-nil")
	}
	// Deve retornar apenas um registro
	if record["name"] != "John Doe" {
		t.Errorf("expected 'John Doe', got '%v'", record["name"])
	}
}
