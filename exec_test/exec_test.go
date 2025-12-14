package exec_test

import (
	"database/sql"
	"testing"

	_ "github.com/mattn/go-sqlite3"
	"github.com/pericles-luz/go-database"
)

// Helper para criar um banco SQLite em memória para testes
func createTestDB(t *testing.T) *database.Database {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("failed to open test database: %v", err)
	}

	// Criar uma tabela de teste
	_, err = db.Exec(`CREATE TABLE test_table (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT,
		value INTEGER
	)`)
	if err != nil {
		t.Fatalf("failed to create test table: %v", err)
	}

	dbInstance := database.NewDatabaseWithConnection(db)
	dbInstance.SetEngine(database.ENGINE_SQLITE)
	return dbInstance
}

// RED: Teste para GetResult quando não há resultado
func TestDatabase_GetResult_WithoutExecution_ShouldReturnError(t *testing.T) {
	// Arrange
	db := createTestDB(t)
	defer db.Close()

	// Act
	_, err := db.GetResult()

	// Assert
	if err == nil {
		t.Error("expected error when no result is available")
	}
}

// RED: Teste para GetLastInsertId quando não há resultado
func TestDatabase_GetLastInsertId_WithoutExecution_ShouldReturnZero(t *testing.T) {
	// Arrange
	db := createTestDB(t)
	defer db.Close()

	// Act
	id := db.GetLastInsertId()

	// Assert
	if id != 0 {
		t.Errorf("expected id to be 0, got %d", id)
	}
}

// RED: Teste para Exec com INSERT válido
func TestDatabase_Exec_WithValidInsert_ShouldSucceed(t *testing.T) {
	// Arrange
	db := createTestDB(t)
	defer db.Close()

	// Act
	err := db.Exec("INSERT INTO test_table (name, value) VALUES (?, ?)", "test", 123)

	// Assert
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

// RED: Teste para GetLastInsertId após INSERT
func TestDatabase_GetLastInsertId_AfterInsert_ShouldReturnValidId(t *testing.T) {
	// Arrange
	db := createTestDB(t)
	defer db.Close()

	// Act
	err := db.Exec("INSERT INTO test_table (name, value) VALUES (?, ?)", "test", 123)
	if err != nil {
		t.Fatalf("failed to insert: %v", err)
	}
	id := db.GetLastInsertId()

	// Assert
	if id != 1 {
		t.Errorf("expected id to be 1, got %d", id)
	}
}

// RED: Teste para Exec com múltiplos INSERTs
func TestDatabase_Exec_WithMultipleInserts_ShouldSucceed(t *testing.T) {
	// Arrange
	db := createTestDB(t)
	defer db.Close()

	// Act
	err1 := db.Exec("INSERT INTO test_table (name, value) VALUES (?, ?)", "first", 1)
	err2 := db.Exec("INSERT INTO test_table (name, value) VALUES (?, ?)", "second", 2)
	id := db.GetLastInsertId()

	// Assert
	if err1 != nil {
		t.Errorf("expected no error on first insert, got %v", err1)
	}
	if err2 != nil {
		t.Errorf("expected no error on second insert, got %v", err2)
	}
	if id != 2 {
		t.Errorf("expected last insert id to be 2, got %d", id)
	}
}

// RED: Teste para Exec com UPDATE
func TestDatabase_Exec_WithValidUpdate_ShouldSucceed(t *testing.T) {
	// Arrange
	db := createTestDB(t)
	defer db.Close()
	db.Exec("INSERT INTO test_table (name, value) VALUES (?, ?)", "test", 123)

	// Act
	err := db.Exec("UPDATE test_table SET value = ? WHERE name = ?", 456, "test")

	// Assert
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

// RED: Teste para Exec com DELETE
func TestDatabase_Exec_WithValidDelete_ShouldSucceed(t *testing.T) {
	// Arrange
	db := createTestDB(t)
	defer db.Close()
	db.Exec("INSERT INTO test_table (name, value) VALUES (?, ?)", "test", 123)

	// Act
	err := db.Exec("DELETE FROM test_table WHERE name = ?", "test")

	// Assert
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

// RED: Teste para Exec com SQL inválido
func TestDatabase_Exec_WithInvalidSQL_ShouldReturnError(t *testing.T) {
	// Arrange
	db := createTestDB(t)
	defer db.Close()

	// Act
	err := db.Exec("INVALID SQL STATEMENT")

	// Assert
	if err == nil {
		t.Error("expected error for invalid SQL")
	}
}

// RED: Teste para Exec sem parâmetros
func TestDatabase_Exec_WithoutParams_ShouldSucceed(t *testing.T) {
	// Arrange
	db := createTestDB(t)
	defer db.Close()

	// Act
	err := db.Exec("DELETE FROM test_table")

	// Assert
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

// RED: Teste para GetResult após execução bem-sucedida
func TestDatabase_GetResult_AfterExecution_ShouldReturnResult(t *testing.T) {
	// Arrange
	db := createTestDB(t)
	defer db.Close()
	db.Exec("INSERT INTO test_table (name, value) VALUES (?, ?)", "test", 123)

	// Act
	result, err := db.GetResult()

	// Assert
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if result == nil {
		t.Error("expected result to be non-nil")
	}
}

// RED: Teste para GetStmt com SQL válido
func TestDatabase_GetStmt_WithValidSQL_ShouldReturnStatement(t *testing.T) {
	// Arrange
	db := createTestDB(t)
	defer db.Close()

	// Act
	stmt, err := db.GetStmt("SELECT * FROM test_table WHERE id = ?")
	if stmt != nil {
		defer stmt.Close()
	}

	// Assert
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if stmt == nil {
		t.Error("expected statement to be non-nil")
	}
}

// RED: Teste para GetStmt com SQL inválido
func TestDatabase_GetStmt_WithInvalidSQL_ShouldReturnError(t *testing.T) {
	// Arrange
	db := createTestDB(t)
	defer db.Close()

	// Act
	stmt, err := db.GetStmt("INVALID SQL")

	// Assert
	if err == nil {
		t.Error("expected error for invalid SQL")
	}
	if stmt != nil {
		stmt.Close()
		t.Error("expected statement to be nil on error")
	}
}
