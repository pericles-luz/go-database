package query_test

import (
	"database/sql"
	"testing"

	_ "github.com/mattn/go-sqlite3"
	"github.com/pericles-luz/go-database"
	"github.com/stretchr/testify/require"
)

// Helper para criar um banco SQLite em memória com dados de teste
func createTestDBWithData(t *testing.T) *database.Database {
	db, err := sql.Open("sqlite3", ":memory:")
	require.NoError(t, err)

	// Criar tabela de teste
	_, err = db.Exec(`CREATE TABLE users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		email TEXT,
		age INTEGER
	)`)
	require.NoError(t, err)

	// Inserir dados de teste
	_, err = db.Exec("INSERT INTO users (name, email, age) VALUES (?, ?, ?)", "John Doe", "john@example.com", 30)
	require.NoError(t, err)
	_, err = db.Exec("INSERT INTO users (name, email, age) VALUES (?, ?, ?)", "Jane Smith", "jane@example.com", 25)
	require.NoError(t, err)
	_, err = db.Exec("INSERT INTO users (name, email, age) VALUES (?, ?, ?)", "Bob Wilson", nil, 35)
	require.NoError(t, err)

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
	require.NoError(t, err)
	require.NotNil(t, result)
	expected := "John Doe"
	require.Equal(t, expected, string(result))
}

// RED: Teste para GetOne sem resultado
func TestDatabase_GetOne_WithNoResults_ShouldReturnNil(t *testing.T) {
	// Arrange
	db := createTestDBWithData(t)
	defer db.Close()

	// Act
	result, err := db.GetOne("SELECT name FROM users WHERE id = ?", 999)

	// Assert
	require.NoError(t, err)
	require.Nil(t, result)
}

// RED: Teste para GetOne com query inválida
func TestDatabase_GetOne_WithInvalidQuery_ShouldReturnError(t *testing.T) {
	// Arrange
	db := createTestDBWithData(t)
	defer db.Close()

	// Act
	_, err := db.GetOne("INVALID SQL QUERY")

	// Assert
	require.Error(t, err)
}

// RED: Teste para GetRecord com resultado válido
func TestDatabase_GetRecord_WithValidQuery_ShouldReturnRecord(t *testing.T) {
	// Arrange
	db := createTestDBWithData(t)
	defer db.Close()

	// Act
	record, err := db.GetRecord("SELECT * FROM users WHERE id = ?", 1)

	// Assert
	require.NoError(t, err)
	require.NotNil(t, record)
	require.Equal(t, "John Doe", record["name"])
	require.Equal(t, "john@example.com", record["email"])
}

// RED: Teste para GetRecord com valor NULL
func TestDatabase_GetRecord_WithNullValue_ShouldReturnRecordWithNil(t *testing.T) {
	// Arrange
	db := createTestDBWithData(t)
	defer db.Close()

	// Act
	record, err := db.GetRecord("SELECT * FROM users WHERE id = ?", 3)

	// Assert
	require.NoError(t, err)
	require.NotNil(t, record)
	require.Equal(t, "Bob Wilson", record["name"])
	require.Nil(t, record["email"])
}

// RED: Teste para GetRecord sem resultado
func TestDatabase_GetRecord_WithNoResults_ShouldReturnNil(t *testing.T) {
	// Arrange
	db := createTestDBWithData(t)
	defer db.Close()

	// Act
	record, err := db.GetRecord("SELECT * FROM users WHERE id = ?", 999)

	// Assert
	require.NoError(t, err)
	require.Nil(t, record)
}

// RED: Teste para GetRecord com query inválida
func TestDatabase_GetRecord_WithInvalidQuery_ShouldReturnError(t *testing.T) {
	// Arrange
	db := createTestDBWithData(t)
	defer db.Close()

	// Act
	_, err := db.GetRecord("INVALID SQL QUERY")

	// Assert
	require.Error(t, err)
}

// RED: Teste para GetRecords com múltiplos resultados
func TestDatabase_GetRecords_WithValidQuery_ShouldReturnRecords(t *testing.T) {
	// Arrange
	db := createTestDBWithData(t)
	defer db.Close()

	// Act
	records, err := db.GetRecords("SELECT * FROM users ORDER BY id")

	// Assert
	require.NoError(t, err)
	require.NotNil(t, records)
	require.Equal(t, 3, len(records))
	require.Equal(t, "John Doe", records[0]["name"])
	require.Equal(t, "Jane Smith", records[1]["name"])
}

// RED: Teste para GetRecords com filtro
func TestDatabase_GetRecords_WithFilter_ShouldReturnFilteredRecords(t *testing.T) {
	// Arrange
	db := createTestDBWithData(t)
	defer db.Close()

	// Act
	records, err := db.GetRecords("SELECT * FROM users WHERE age > ? ORDER BY age", 25)

	// Assert
	require.NoError(t, err)
	require.Equal(t, 2, len(records))
	require.Equal(t, "John Doe", records[0]["name"])
}

// RED: Teste para GetRecords sem resultados
func TestDatabase_GetRecords_WithNoResults_ShouldReturnEmptySlice(t *testing.T) {
	// Arrange
	db := createTestDBWithData(t)
	defer db.Close()

	// Act
	records, err := db.GetRecords("SELECT * FROM users WHERE age > ?", 100)

	// Assert
	require.NoError(t, err)
	require.NotNil(t, records)
	require.Equal(t, 0, len(records))
}

// RED: Teste para GetRecords com query inválida
func TestDatabase_GetRecords_WithInvalidQuery_ShouldReturnError(t *testing.T) {
	// Arrange
	db := createTestDBWithData(t)
	defer db.Close()

	// Act
	_, err := db.GetRecords("INVALID SQL QUERY")

	// Assert
	require.Error(t, err)
}

// RED: Teste para verificar que GetOne adiciona LIMIT 1
func TestDatabase_GetOne_ShouldAddLimitOne(t *testing.T) {
	// Arrange
	db := createTestDBWithData(t)
	defer db.Close()

	// Act - mesmo com múltiplos resultados possíveis, deve retornar apenas 1
	result, err := db.GetOne("SELECT name FROM users")

	// Assert
	require.NoError(t, err)
	require.NotNil(t, result)
	// Deve retornar apenas um resultado
	require.Equal(t, "John Doe", string(result))
}

// RED: Teste para verificar que GetRecord adiciona LIMIT 1
func TestDatabase_GetRecord_ShouldAddLimitOne(t *testing.T) {
	// Arrange
	db := createTestDBWithData(t)
	defer db.Close()

	// Act - mesmo com múltiplos resultados possíveis, deve retornar apenas 1
	record, err := db.GetRecord("SELECT * FROM users")

	// Assert
	require.NoError(t, err)
	require.NotNil(t, record)
	// Deve retornar apenas um registro
	require.Equal(t, "John Doe", record["name"])
}
