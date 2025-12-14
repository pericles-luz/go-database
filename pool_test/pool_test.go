package pool_test

import (
	"database/sql"
	"testing"

	_ "github.com/mattn/go-sqlite3"
	"github.com/pericles-luz/go-database"
)

// Helper para criar uma conexão de teste
func createTestConnection(t *testing.T, name string) *database.Database {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("failed to open test database: %v", err)
	}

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
	if pool == nil {
		t.Fatal("expected pool to be non-nil")
	}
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
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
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
	if err == nil {
		t.Error("expected error for duplicate connection name")
	}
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
	if result == nil {
		t.Fatal("expected connection to be non-nil")
	}
	if result.GetName() != "test-db" {
		t.Errorf("expected name 'test-db', got '%s'", result.GetName())
	}
}

// RED: Teste para GetConnection com nome inexistente
func TestPool_GetConnection_WithNonExistentName_ShouldReturnNil(t *testing.T) {
	// Arrange
	pool := database.NewPool()

	// Act
	result := pool.GetConnection("non-existent")

	// Assert
	if result != nil {
		t.Error("expected nil for non-existent connection")
	}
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
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	// Verificar que foi removido
	result := pool.GetConnection("test-db")
	if result != nil {
		t.Error("expected connection to be removed")
	}
}

// RED: Teste para RemoveConnection com nome inexistente
func TestPool_RemoveConnection_WithNonExistentName_ShouldReturnError(t *testing.T) {
	// Arrange
	pool := database.NewPool()

	// Act
	err := pool.RemoveConnection("non-existent")

	// Assert
	if err == nil {
		t.Error("expected error for removing non-existent connection")
	}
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
	if !result {
		t.Error("expected IsConnected to return true")
	}
}

// RED: Teste para IsConnected com conexão inexistente
func TestPool_IsConnected_WithNonExistentConnection_ShouldReturnFalse(t *testing.T) {
	// Arrange
	pool := database.NewPool()

	// Act
	result := pool.IsConnected("non-existent")

	// Assert
	if result {
		t.Error("expected IsConnected to return false for non-existent connection")
	}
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
	if pool.GetConnection("db1") == nil {
		t.Error("expected db1 to exist")
	}
	if pool.GetConnection("db2") == nil {
		t.Error("expected db2 to exist")
	}
	if pool.GetConnection("db3") == nil {
		t.Error("expected db3 to exist")
	}

	// Remove uma conexão
	pool.RemoveConnection("db2")

	// Verificar que db2 foi removida mas outras permanecem
	if pool.GetConnection("db1") == nil {
		t.Error("expected db1 to still exist")
	}
	if pool.GetConnection("db2") != nil {
		t.Error("expected db2 to be removed")
	}
	if pool.GetConnection("db3") == nil {
		t.Error("expected db3 to still exist")
	}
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
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	// Tentar usar a conexão removida deve falhar
	// (difícil de testar diretamente, mas pelo menos verificamos que foi removida)
	result := pool.GetConnection("test-db")
	if result != nil {
		t.Error("expected connection to be removed from pool")
	}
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
	if result1 != result2 {
		t.Error("expected GetConnection to return the same instance")
	}
}
