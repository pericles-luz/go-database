package crud_test

import (
	"database/sql"
	"testing"

	_ "github.com/mattn/go-sqlite3"
	"github.com/pericles-luz/go-database"
)

// Helper para criar um banco SQLite em memória para testes CRUD
func createTestDB(t *testing.T) *database.Database {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("failed to open test database: %v", err)
	}

	// Criar tabela de teste
	_, err = db.Exec(`CREATE TABLE products (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		price INTEGER NOT NULL,
		description TEXT
	)`)
	if err != nil {
		t.Fatalf("failed to create test table: %v", err)
	}

	dbInstance := database.NewDatabaseWithConnection(db)
	dbInstance.SetEngine(database.ENGINE_SQLITE)
	return dbInstance
}

// RED: Teste para Insert com dados válidos
func TestDatabase_Insert_WithValidData_ShouldInsertRecord(t *testing.T) {
	// Arrange
	db := createTestDB(t)
	defer db.Close()

	data := map[string]interface{}{
		"name":        "Product A",
		"price":       100,
		"description": "A great product",
	}

	// Act
	err := db.Insert("products", data)

	// Assert
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	// Verificar se foi inserido
	record, err := db.GetRecord("SELECT * FROM products WHERE name = ?", "Product A")
	if err != nil {
		t.Fatalf("failed to verify insert: %v", err)
	}
	if record == nil {
		t.Fatal("expected record to exist after insert")
	}
	if record["name"] != "Product A" {
		t.Errorf("expected name 'Product A', got '%v'", record["name"])
	}
}

// RED: Teste para Insert e verificar ID retornado
func TestDatabase_Insert_ShouldReturnLastInsertId(t *testing.T) {
	// Arrange
	db := createTestDB(t)
	defer db.Close()

	data := map[string]interface{}{
		"name":  "Product B",
		"price": 200,
	}

	// Act
	err := db.Insert("products", data)
	if err != nil {
		t.Fatalf("insert failed: %v", err)
	}
	id := db.GetLastInsertId()

	// Assert
	if id == 0 {
		t.Error("expected last insert id to be non-zero")
	}
	if id != 1 {
		t.Errorf("expected id to be 1, got %d", id)
	}
}

// RED: Teste para Insert com dados vazios
func TestDatabase_Insert_WithEmptyData_ShouldReturnError(t *testing.T) {
	// Arrange
	db := createTestDB(t)
	defer db.Close()

	data := map[string]interface{}{}

	// Act
	err := db.Insert("products", data)

	// Assert
	if err == nil {
		t.Error("expected error for empty data")
	}
}

// RED: Teste para Insert com campo NULL
func TestDatabase_Insert_WithNullField_ShouldSucceed(t *testing.T) {
	// Arrange
	db := createTestDB(t)
	defer db.Close()

	data := map[string]interface{}{
		"name":        "Product C",
		"price":       300,
		"description": nil,
	}

	// Act
	err := db.Insert("products", data)

	// Assert
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	// Verificar que o NULL foi inserido corretamente
	record, err := db.GetRecord("SELECT * FROM products WHERE name = ?", "Product C")
	if err != nil {
		t.Fatalf("failed to verify insert: %v", err)
	}
	if record["description"] != nil {
		t.Errorf("expected description to be nil, got '%v'", record["description"])
	}
}

// RED: Teste para Update com dados válidos
func TestDatabase_Update_WithValidData_ShouldUpdateRecord(t *testing.T) {
	// Arrange
	db := createTestDB(t)
	defer db.Close()

	// Inserir um registro primeiro
	db.Insert("products", map[string]interface{}{
		"name":  "Product D",
		"price": 400,
	})
	id := db.GetLastInsertId()

	// Dados para update
	data := map[string]interface{}{
		"id":    id,
		"name":  "Product D Updated",
		"price": 450,
	}

	// Act
	err := db.Update("products", data)

	// Assert
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	// Verificar se foi atualizado
	record, err := db.GetRecord("SELECT * FROM products WHERE id = ?", id)
	if err != nil {
		t.Fatalf("failed to verify update: %v", err)
	}
	if record["name"] != "Product D Updated" {
		t.Errorf("expected name 'Product D Updated', got '%v'", record["name"])
	}
	if record["price"] != "450" {
		t.Errorf("expected price '450', got '%v'", record["price"])
	}
}

// RED: Teste para Update sem ID
func TestDatabase_Update_WithoutId_ShouldReturnError(t *testing.T) {
	// Arrange
	db := createTestDB(t)
	defer db.Close()

	data := map[string]interface{}{
		"name":  "Product E",
		"price": 500,
	}

	// Act
	err := db.Update("products", data)

	// Assert
	if err == nil {
		t.Error("expected error for update without id")
	}
}

// RED: Teste para Update com tabela+ID (productsID)
func TestDatabase_Update_WithTableNameId_ShouldWork(t *testing.T) {
	// Arrange
	db := createTestDB(t)
	defer db.Close()

	// Inserir um registro
	db.Insert("products", map[string]interface{}{
		"name":  "Product F",
		"price": 600,
	})
	id := db.GetLastInsertId()

	// Dados com productsID
	data := map[string]interface{}{
		"productsID": id,
		"name":       "Product F Updated",
		"price":      650,
	}

	// Act
	err := db.Update("products", data)

	// Assert
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	// Verificar update
	record, err := db.GetRecord("SELECT * FROM products WHERE id = ?", id)
	if err != nil {
		t.Fatalf("failed to verify update: %v", err)
	}
	if record["name"] != "Product F Updated" {
		t.Errorf("expected updated name, got '%v'", record["name"])
	}
}

// RED: Teste para Delete com ID válido
func TestDatabase_Delete_WithValidId_ShouldDeleteRecord(t *testing.T) {
	// Arrange
	db := createTestDB(t)
	defer db.Close()

	// Inserir um registro
	db.Insert("products", map[string]interface{}{
		"name":  "Product G",
		"price": 700,
	})
	id := db.GetLastInsertId()

	// Act
	err := db.Delete("products", id)

	// Assert
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	// Verificar que foi deletado
	record, err := db.GetRecord("SELECT * FROM products WHERE id = ?", id)
	if err != nil {
		t.Fatalf("failed to verify delete: %v", err)
	}
	if record != nil {
		t.Error("expected record to be deleted")
	}
}

// RED: Teste para Delete sem afetar outros registros
func TestDatabase_Delete_ShouldOnlyDeleteSpecifiedRecord(t *testing.T) {
	// Arrange
	db := createTestDB(t)
	defer db.Close()

	// Inserir múltiplos registros
	db.Insert("products", map[string]interface{}{
		"name":  "Product H1",
		"price": 800,
	})
	id1 := db.GetLastInsertId()

	db.Insert("products", map[string]interface{}{
		"name":  "Product H2",
		"price": 801,
	})
	id2 := db.GetLastInsertId()

	// Act - deletar apenas o primeiro
	err := db.Delete("products", id1)

	// Assert
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	// Verificar que id1 foi deletado
	record1, _ := db.GetRecord("SELECT * FROM products WHERE id = ?", id1)
	if record1 != nil {
		t.Error("expected first record to be deleted")
	}

	// Verificar que id2 ainda existe
	record2, err := db.GetRecord("SELECT * FROM products WHERE id = ?", id2)
	if err != nil {
		t.Fatalf("failed to verify second record: %v", err)
	}
	if record2 == nil {
		t.Error("expected second record to still exist")
	}
}

// RED: Teste para Delete com ID inexistente (não deve dar erro)
func TestDatabase_Delete_WithNonExistentId_ShouldNotError(t *testing.T) {
	// Arrange
	db := createTestDB(t)
	defer db.Close()

	// Act
	err := db.Delete("products", 9999)

	// Assert
	if err != nil {
		t.Errorf("expected no error for deleting non-existent record, got %v", err)
	}
}

// RED: Teste para múltiplos Inserts seguidos
func TestDatabase_Insert_MultipleInserts_ShouldAllSucceed(t *testing.T) {
	// Arrange
	db := createTestDB(t)
	defer db.Close()

	// Act
	for i := 1; i <= 5; i++ {
		data := map[string]interface{}{
			"name":  "Product " + string(rune(64+i)),
			"price": i * 100,
		}
		err := db.Insert("products", data)
		if err != nil {
			t.Errorf("insert %d failed: %v", i, err)
		}
	}

	// Assert
	records, err := db.GetRecords("SELECT * FROM products")
	if err != nil {
		t.Fatalf("failed to get records: %v", err)
	}
	if len(records) != 5 {
		t.Errorf("expected 5 records, got %d", len(records))
	}
}
