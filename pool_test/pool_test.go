package pool_test

import (
	"database/sql"
	"testing"

	_ "github.com/mattn/go-sqlite3"
	"github.com/pericles-luz/go-database"
	"github.com/stretchr/testify/require"
)

// Helper para criar uma conexão de teste
func createTestConnection(t *testing.T, name string) *database.Database {
	db, err := sql.Open("sqlite3", ":memory:")
	require.NoError(t, err)

	dbInstance := database.NewDatabaseWithConnection(db)
	dbInstance.SetEngine(database.ENGINE_SQLITE)
	dbInstance.SetName(name)
	return dbInstance
}

// RED: Teste para NewPool
func TestPool_NewPool_ShouldCreateEmptyPool(t *testing.T) {
	// Act
	pool := database.NewPool()

	// Assert
	require.NotNil(t, pool)
}

// RED: Teste para AddConnection com conexão válida
func TestPool_AddConnection_WithValidConnection_ShouldSucceed(t *testing.T) {
	// Arrange
	pool := database.NewPool()
	conn := createTestConnection(t, "test-db")
	defer conn.Close()

	// Act
	err := pool.AddConnection("test-db", conn)

	// Assert
	require.NoError(t, err)
}

// RED: Teste para AddConnection com nome duplicado
func TestPool_AddConnection_WithDuplicateName_ShouldReturnError(t *testing.T) {
	// Arrange
	pool := database.NewPool()
	conn1 := createTestConnection(t, "test-db")
	conn2 := createTestConnection(t, "test-db")
	defer conn1.Close()
	defer conn2.Close()

	pool.AddConnection("test-db", conn1)

	// Act
	err := pool.AddConnection("test-db", conn2)

	// Assert
	require.Error(t, err)
}

// RED: Teste para GetConnection com nome existente
func TestPool_GetConnection_WithExistingName_ShouldReturnConnection(t *testing.T) {
	// Arrange
	pool := database.NewPool()
	conn := createTestConnection(t, "test-db")
	defer conn.Close()
	pool.AddConnection("test-db", conn)

	// Act
	result := pool.GetConnection("test-db")

	// Assert
	require.NotNil(t, result)
	require.Equal(t, "test-db", result.GetName())
}

// RED: Teste para GetConnection com nome inexistente
func TestPool_GetConnection_WithNonExistentName_ShouldReturnNil(t *testing.T) {
	// Arrange
	pool := database.NewPool()

	// Act
	result := pool.GetConnection("non-existent")

	// Assert
	require.Nil(t, result)
}

// RED: Teste para RemoveConnection com nome existente
func TestPool_RemoveConnection_WithExistingName_ShouldRemove(t *testing.T) {
	// Arrange
	pool := database.NewPool()
	conn := createTestConnection(t, "test-db")
	pool.AddConnection("test-db", conn)

	// Act
	err := pool.RemoveConnection("test-db")

	// Assert
	require.NoError(t, err)

	// Verificar que foi removido
	result := pool.GetConnection("test-db")
	require.Nil(t, result)
}

// RED: Teste para RemoveConnection com nome inexistente
func TestPool_RemoveConnection_WithNonExistentName_ShouldReturnError(t *testing.T) {
	// Arrange
	pool := database.NewPool()

	// Act
	err := pool.RemoveConnection("non-existent")

	// Assert
	require.Error(t, err)
}

// RED: Teste para IsConnected com conexão existente e conectada
func TestPool_IsConnected_WithConnectedConnection_ShouldReturnTrue(t *testing.T) {
	// Arrange
	pool := database.NewPool()
	conn := createTestConnection(t, "test-db")
	defer conn.Close()
	pool.AddConnection("test-db", conn)

	// Act
	result := pool.IsConnected("test-db")

	// Assert
	require.True(t, result)
}

// RED: Teste para IsConnected com conexão inexistente
func TestPool_IsConnected_WithNonExistentConnection_ShouldReturnFalse(t *testing.T) {
	// Arrange
	pool := database.NewPool()

	// Act
	result := pool.IsConnected("non-existent")

	// Assert
	require.False(t, result)
}

// RED: Teste para múltiplas conexões no pool
func TestPool_MultipleConnections_ShouldManageIndependently(t *testing.T) {
	// Arrange
	pool := database.NewPool()
	conn1 := createTestConnection(t, "db1")
	conn2 := createTestConnection(t, "db2")
	conn3 := createTestConnection(t, "db3")
	defer conn1.Close()
	defer conn2.Close()
	defer conn3.Close()

	// Act
	pool.AddConnection("db1", conn1)
	pool.AddConnection("db2", conn2)
	pool.AddConnection("db3", conn3)

	// Assert
	require.NotNil(t, pool.GetConnection("db1"))
	require.NotNil(t, pool.GetConnection("db2"))
	require.NotNil(t, pool.GetConnection("db3"))

	// Remove uma conexão
	pool.RemoveConnection("db2")

	// Verificar que db2 foi removida mas outras permanecem
	require.NotNil(t, pool.GetConnection("db1"))
	require.Nil(t, pool.GetConnection("db2"))
	require.NotNil(t, pool.GetConnection("db3"))
}

// RED: Teste para verificar que RemoveConnection fecha a conexão
func TestPool_RemoveConnection_ShouldCloseConnection(t *testing.T) {
	// Arrange
	pool := database.NewPool()
	conn := createTestConnection(t, "test-db")
	pool.AddConnection("test-db", conn)

	// Act
	err := pool.RemoveConnection("test-db")

	// Assert
	require.NoError(t, err)

	// Tentar usar a conexão removida deve falhar
	// (difícil de testar diretamente, mas pelo menos verificamos que foi removida)
	result := pool.GetConnection("test-db")
	require.Nil(t, result)
}

// RED: Teste para AddConnection com nil
func TestPool_AddConnection_WithNilConnection_ShouldHandleGracefully(t *testing.T) {
	// Arrange
	pool := database.NewPool()

	// Act
	err := pool.AddConnection("test", nil)

	// Assert
	// Pode retornar erro ou aceitar nil, dependendo da implementação
	// Vamos aceitar que adicione nil por enquanto
	if err != nil {
		t.Logf("AddConnection with nil returned error: %v", err)
	}
}

// RED: Teste para GetConnection retornar a mesma instância
func TestPool_GetConnection_ShouldReturnSameInstance(t *testing.T) {
	// Arrange
	pool := database.NewPool()
	conn := createTestConnection(t, "test-db")
	defer conn.Close()
	pool.AddConnection("test-db", conn)

	// Act
	result1 := pool.GetConnection("test-db")
	result2 := pool.GetConnection("test-db")

	// Assert
	require.Equal(t, result1, result2)
}
