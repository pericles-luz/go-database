package exec_test

import (
	"database/sql"
	"testing"

	_ "github.com/mattn/go-sqlite3"
	"github.com/pericles-luz/go-database"
	"github.com/stretchr/testify/require"
)

// Helper para criar um banco SQLite em memória para testes
func createTestDB(t *testing.T) *database.Database {
	db, err := sql.Open("sqlite3", ":memory:")
	require.NoError(t, err)

	// Criar uma tabela de teste
	_, err = db.Exec(`CREATE TABLE test_table (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT,
		value INTEGER
	)`)
	require.NoError(t, err)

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
	require.Error(t, err)
}

// RED: Teste para GetLastInsertId quando não há resultado
func TestDatabase_GetLastInsertId_WithoutExecution_ShouldReturnZero(t *testing.T) {
	// Arrange
	db := createTestDB(t)
	defer db.Close()

	// Act
	id := db.GetLastInsertId()

	// Assert
	require.Equal(t, uint64(0), id)
}

// RED: Teste para Exec com INSERT válido
func TestDatabase_Exec_WithValidInsert_ShouldSucceed(t *testing.T) {
	// Arrange
	db := createTestDB(t)
	defer db.Close()

	// Act
	err := db.Exec("INSERT INTO test_table (name, value) VALUES (?, ?)", "test", 123)

	// Assert
	require.NoError(t, err)
}

// RED: Teste para GetLastInsertId após INSERT
func TestDatabase_GetLastInsertId_AfterInsert_ShouldReturnValidId(t *testing.T) {
	// Arrange
	db := createTestDB(t)
	defer db.Close()

	// Act
	err := db.Exec("INSERT INTO test_table (name, value) VALUES (?, ?)", "test", 123)
	require.NoError(t, err)
	id := db.GetLastInsertId()

	// Assert
	require.Equal(t, uint64(1), id)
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
	require.NoError(t, err1)
	require.NoError(t, err2)
	require.Equal(t, uint64(2), id)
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
	require.NoError(t, err)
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
	require.NoError(t, err)
}

// RED: Teste para Exec com SQL inválido
func TestDatabase_Exec_WithInvalidSQL_ShouldReturnError(t *testing.T) {
	// Arrange
	db := createTestDB(t)
	defer db.Close()

	// Act
	err := db.Exec("INVALID SQL STATEMENT")

	// Assert
	require.Error(t, err)
}

// RED: Teste para Exec sem parâmetros
func TestDatabase_Exec_WithoutParams_ShouldSucceed(t *testing.T) {
	// Arrange
	db := createTestDB(t)
	defer db.Close()

	// Act
	err := db.Exec("DELETE FROM test_table")

	// Assert
	require.NoError(t, err)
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
	require.NoError(t, err)
	require.NotNil(t, result)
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
	require.NoError(t, err)
	require.NotNil(t, stmt)
}

// RED: Teste para GetStmt com SQL inválido
func TestDatabase_GetStmt_WithInvalidSQL_ShouldReturnError(t *testing.T) {
	// Arrange
	db := createTestDB(t)
	defer db.Close()

	// Act
	stmt, err := db.GetStmt("INVALID SQL")

	// Assert
	require.Error(t, err)
	require.Nil(t, stmt)
}
