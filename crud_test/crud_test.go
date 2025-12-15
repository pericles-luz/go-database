package crud_test

import (
	"database/sql"
	"testing"

	"github.com/google/uuid"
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

// Helper para criar banco SQLite em memória com UUID como chave primária
func createTestDBWithUUID(t *testing.T) *database.Database {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("failed to open test database: %v", err)
	}

	// Criar tabela de teste com UUID (sufixo UD)
	_, err = db.Exec(`CREATE TABLE users (
		ud TEXT PRIMARY KEY NOT NULL,
		name TEXT NOT NULL,
		email TEXT NOT NULL,
		age INTEGER
	)`)
	if err != nil {
		t.Fatalf("failed to create test table with uuid: %v", err)
	}

	dbInstance := database.NewDatabaseWithConnection(db)
	dbInstance.SetEngine(database.ENGINE_SQLITE)
	return dbInstance
}

// RED: Teste para Insert com UUID fornecido
func TestDatabase_Insert_WithUUID_ShouldInsertRecord(t *testing.T) {
	// Arrange
	db := createTestDBWithUUID(t)
	defer db.Close()

	userUD := uuid.New().String()
	data := map[string]interface{}{
		"ud":    userUD,
		"name":  "John Doe",
		"email": "john@example.com",
		"age":   30,
	}

	// Act
	err := db.Insert("users", data)

	// Assert
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	// Verificar se foi inserido
	record, err := db.GetRecord("SELECT * FROM users WHERE ud = ?", userUD)
	if err != nil {
		t.Fatalf("failed to verify insert: %v", err)
	}
	if record == nil {
		t.Fatal("expected record to exist after insert")
	}
	if record["name"] != "John Doe" {
		t.Errorf("expected name 'John Doe', got '%v'", record["name"])
	}
	if record["ud"] != userUD {
		t.Errorf("expected ud '%s', got '%v'", userUD, record["ud"])
	}
}

// RED: Teste para Insert com UUID - sem fornecer UUID deve retornar erro
func TestDatabase_Insert_WithUUID_WithoutProvidingUD_ShouldReturnError(t *testing.T) {
	// Arrange
	db := createTestDBWithUUID(t)
	defer db.Close()

	data := map[string]interface{}{
		"name":  "Jane Doe",
		"email": "jane@example.com",
		"age":   25,
	}

	// Act
	err := db.Insert("users", data)

	// Assert
	// SQLite deve retornar erro porque 'ud' é NOT NULL e PRIMARY KEY
	if err == nil {
		t.Error("expected error when inserting without UUID, got nil")
	}
}

// RED: Teste para Update com UUID usando sufixo UD
func TestDatabase_Update_WithUUID_UsingUD_ShouldUpdateRecord(t *testing.T) {
	// Arrange
	db := createTestDBWithUUID(t)
	defer db.Close()

	// Inserir um registro primeiro
	userUD := uuid.New().String()
	db.Insert("users", map[string]interface{}{
		"ud":    userUD,
		"name":  "Original Name",
		"email": "original@example.com",
		"age":   20,
	})

	// Dados para update usando 'ud' (minúsculo)
	data := map[string]interface{}{
		"ud":    userUD,
		"name":  "Updated Name",
		"email": "updated@example.com",
		"age":   21,
	}

	// Act
	err := db.Update("users", data)

	// Assert
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	// Verificar se foi atualizado
	record, err := db.GetRecord("SELECT * FROM users WHERE ud = ?", userUD)
	if err != nil {
		t.Fatalf("failed to verify update: %v", err)
	}
	if record["name"] != "Updated Name" {
		t.Errorf("expected name 'Updated Name', got '%v'", record["name"])
	}
	if record["email"] != "updated@example.com" {
		t.Errorf("expected email 'updated@example.com', got '%v'", record["email"])
	}
}

// RED: Teste para Update com UUID usando tabela+UD (usersUD)
func TestDatabase_Update_WithUUID_UsingTableNameUD_ShouldUpdateRecord(t *testing.T) {
	// Arrange
	db := createTestDBWithUUID(t)
	defer db.Close()

	// Inserir um registro
	userUD := uuid.New().String()
	db.Insert("users", map[string]interface{}{
		"ud":    userUD,
		"name":  "Alice",
		"email": "alice@example.com",
		"age":   28,
	})

	// Dados usando usersUD (tabela + sufixo UD)
	data := map[string]interface{}{
		"usersUD": userUD,
		"name":    "Alice Updated",
		"email":   "alice.updated@example.com",
		"age":     29,
	}

	// Act
	err := db.Update("users", data)

	// Assert
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	// Verificar update
	record, err := db.GetRecord("SELECT * FROM users WHERE ud = ?", userUD)
	if err != nil {
		t.Fatalf("failed to verify update: %v", err)
	}
	if record["name"] != "Alice Updated" {
		t.Errorf("expected updated name, got '%v'", record["name"])
	}
	if record["email"] != "alice.updated@example.com" {
		t.Errorf("expected updated email, got '%v'", record["email"])
	}
}

// RED: Teste para Update com UUID - sem fornecer UD deve retornar erro
func TestDatabase_Update_WithUUID_WithoutUD_ShouldReturnError(t *testing.T) {
	// Arrange
	db := createTestDBWithUUID(t)
	defer db.Close()

	data := map[string]interface{}{
		"name":  "Bob",
		"email": "bob@example.com",
	}

	// Act
	err := db.Update("users", data)

	// Assert
	if err == nil {
		t.Error("expected error for update without UD")
	}
}

// RED: Teste para Delete com UUID
func TestDatabase_Delete_WithUUID_ShouldDeleteRecord(t *testing.T) {
	// Arrange
	db := createTestDBWithUUID(t)
	defer db.Close()

	// Inserir um registro
	userUD := uuid.New().String()
	db.Insert("users", map[string]interface{}{
		"ud":    userUD,
		"name":  "Charlie",
		"email": "charlie@example.com",
		"age":   35,
	})

	// Act
	err := db.Delete("users", userUD)

	// Assert
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	// Verificar que foi deletado
	record, err := db.GetRecord("SELECT * FROM users WHERE ud = ?", userUD)
	if err != nil {
		t.Fatalf("failed to verify delete: %v", err)
	}
	if record != nil {
		t.Error("expected record to be deleted")
	}
}

// RED: Teste para Delete com UUID - não deve afetar outros registros
func TestDatabase_Delete_WithUUID_ShouldOnlyDeleteSpecifiedRecord(t *testing.T) {
	// Arrange
	db := createTestDBWithUUID(t)
	defer db.Close()

	// Inserir múltiplos registros
	userUD1 := uuid.New().String()
	db.Insert("users", map[string]interface{}{
		"ud":    userUD1,
		"name":  "User 1",
		"email": "user1@example.com",
		"age":   25,
	})

	userUD2 := uuid.New().String()
	db.Insert("users", map[string]interface{}{
		"ud":    userUD2,
		"name":  "User 2",
		"email": "user2@example.com",
		"age":   30,
	})

	// Act - deletar apenas o primeiro
	err := db.Delete("users", userUD1)

	// Assert
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	// Verificar que userUD1 foi deletado
	record1, _ := db.GetRecord("SELECT * FROM users WHERE ud = ?", userUD1)
	if record1 != nil {
		t.Error("expected first record to be deleted")
	}

	// Verificar que userUD2 ainda existe
	record2, err := db.GetRecord("SELECT * FROM users WHERE ud = ?", userUD2)
	if err != nil {
		t.Fatalf("failed to verify second record: %v", err)
	}
	if record2 == nil {
		t.Error("expected second record to still exist")
	}
}

// RED: Teste para Delete com UUID inexistente (não deve dar erro)
func TestDatabase_Delete_WithUUID_WithNonExistentUD_ShouldNotError(t *testing.T) {
	// Arrange
	db := createTestDBWithUUID(t)
	defer db.Close()

	nonExistentUD := uuid.New().String()

	// Act
	err := db.Delete("users", nonExistentUD)

	// Assert
	if err != nil {
		t.Errorf("expected no error for deleting non-existent record, got %v", err)
	}
}

// RED: Teste para múltiplos Inserts com UUID
func TestDatabase_Insert_WithUUID_MultipleInserts_ShouldAllSucceed(t *testing.T) {
	// Arrange
	db := createTestDBWithUUID(t)
	defer db.Close()

	// Act
	uuids := make([]string, 5)
	for i := 0; i < 5; i++ {
		uuids[i] = uuid.New().String()
		data := map[string]interface{}{
			"ud":    uuids[i],
			"name":  "User " + string(rune(65+i)),
			"email": "user" + string(rune(65+i)) + "@example.com",
			"age":   20 + i,
		}
		err := db.Insert("users", data)
		if err != nil {
			t.Errorf("insert %d failed: %v", i, err)
		}
	}

	// Assert
	records, err := db.GetRecords("SELECT * FROM users")
	if err != nil {
		t.Fatalf("failed to get records: %v", err)
	}
	if len(records) != 5 {
		t.Errorf("expected 5 records, got %d", len(records))
	}

	// Verificar que todos os UUIDs foram inseridos corretamente
	for i, expectedUD := range uuids {
		found := false
		for _, record := range records {
			if record["ud"] == expectedUD {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("UUID %d (%s) not found in records", i, expectedUD)
		}
	}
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

// Helper para criar banco SQLite com coluna PK nomeada como tableName+ID
func createTestDBWithTableNameID(t *testing.T) *database.Database {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("failed to open test database: %v", err)
	}

	// Criar tabela onde a coluna PK se chama "ordersID"
	_, err = db.Exec(`CREATE TABLE orders (
		ordersID INTEGER PRIMARY KEY AUTOINCREMENT,
		customer TEXT NOT NULL,
		total INTEGER NOT NULL,
		status TEXT
	)`)
	if err != nil {
		t.Fatalf("failed to create test table: %v", err)
	}

	dbInstance := database.NewDatabaseWithConnection(db)
	dbInstance.SetEngine(database.ENGINE_SQLITE)
	return dbInstance
}

// Helper para criar banco SQLite com coluna PK UUID nomeada como tableName+UD
func createTestDBWithTableNameUD(t *testing.T) *database.Database {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("failed to open test database: %v", err)
	}

	// Criar tabela onde a coluna PK se chama "customersUD"
	_, err = db.Exec(`CREATE TABLE customers (
		customersUD TEXT PRIMARY KEY NOT NULL,
		name TEXT NOT NULL,
		email TEXT NOT NULL,
		phone TEXT
	)`)
	if err != nil {
		t.Fatalf("failed to create test table with uuid: %v", err)
	}

	dbInstance := database.NewDatabaseWithConnection(db)
	dbInstance.SetEngine(database.ENGINE_SQLITE)
	return dbInstance
}

// RED: Teste para Insert em tabela com PK nomeada como tableName+ID
func TestDatabase_Insert_WithTableNameIDColumn_ShouldInsertRecord(t *testing.T) {
	// Arrange
	db := createTestDBWithTableNameID(t)
	defer db.Close()

	data := map[string]interface{}{
		"customer": "John Smith",
		"total":    1000,
		"status":   "pending",
	}

	// Act
	err := db.Insert("orders", data)

	// Assert
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	// Verificar se foi inserido
	record, err := db.GetRecord("SELECT * FROM orders WHERE customer = ?", "John Smith")
	if err != nil {
		t.Fatalf("failed to verify insert: %v", err)
	}
	if record == nil {
		t.Fatal("expected record to exist after insert")
	}
	if record["customer"] != "John Smith" {
		t.Errorf("expected customer 'John Smith', got '%v'", record["customer"])
	}
}

// RED: Teste para Update em tabela com PK nomeada como tableName+ID
func TestDatabase_Update_WithTableNameIDColumn_ShouldUpdateRecord(t *testing.T) {
	// Arrange
	db := createTestDBWithTableNameID(t)
	defer db.Close()

	// Inserir um registro
	db.Insert("orders", map[string]interface{}{
		"customer": "Jane Doe",
		"total":    2000,
		"status":   "pending",
	})
	id := db.GetLastInsertId()

	// Dados para update usando ordersID
	data := map[string]interface{}{
		"ordersID": id,
		"customer": "Jane Doe",
		"total":    2500,
		"status":   "completed",
	}

	// Act
	err := db.Update("orders", data)

	// Assert
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	// Verificar se foi atualizado
	record, err := db.GetRecord("SELECT * FROM orders WHERE ordersID = ?", id)
	if err != nil {
		t.Fatalf("failed to verify update: %v", err)
	}
	if record["status"] != "completed" {
		t.Errorf("expected status 'completed', got '%v'", record["status"])
	}
	if record["total"] != "2500" {
		t.Errorf("expected total '2500', got '%v'", record["total"])
	}
}

// RED: Teste para Delete em tabela com PK nomeada como tableName+ID
func TestDatabase_Delete_WithTableNameIDColumn_ShouldDeleteRecord(t *testing.T) {
	// Arrange
	db := createTestDBWithTableNameID(t)
	defer db.Close()

	// Inserir um registro
	db.Insert("orders", map[string]interface{}{
		"customer": "Bob Johnson",
		"total":    3000,
		"status":   "pending",
	})
	id := db.GetLastInsertId()

	// Act
	err := db.Delete("orders", id)

	// Assert
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	// Verificar que foi deletado
	record, err := db.GetRecord("SELECT * FROM orders WHERE ordersID = ?", id)
	if err != nil {
		t.Fatalf("failed to verify delete: %v", err)
	}
	if record != nil {
		t.Error("expected record to be deleted")
	}
}

// RED: Teste para Insert em tabela com PK UUID nomeada como tableName+UD
func TestDatabase_Insert_WithTableNameUDColumn_ShouldInsertRecord(t *testing.T) {
	// Arrange
	db := createTestDBWithTableNameUD(t)
	defer db.Close()

	customerUD := uuid.New().String()
	data := map[string]interface{}{
		"customersUD": customerUD,
		"name":        "Alice Cooper",
		"email":       "alice@example.com",
		"phone":       "555-1234",
	}

	// Act
	err := db.Insert("customers", data)

	// Assert
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	// Verificar se foi inserido
	record, err := db.GetRecord("SELECT * FROM customers WHERE customersUD = ?", customerUD)
	if err != nil {
		t.Fatalf("failed to verify insert: %v", err)
	}
	if record == nil {
		t.Fatal("expected record to exist after insert")
	}
	if record["name"] != "Alice Cooper" {
		t.Errorf("expected name 'Alice Cooper', got '%v'", record["name"])
	}
}

// RED: Teste para Update em tabela com PK UUID nomeada como tableName+UD
func TestDatabase_Update_WithTableNameUDColumn_ShouldUpdateRecord(t *testing.T) {
	// Arrange
	db := createTestDBWithTableNameUD(t)
	defer db.Close()

	// Inserir um registro
	customerUD := uuid.New().String()
	db.Insert("customers", map[string]interface{}{
		"customersUD": customerUD,
		"name":        "Charlie Brown",
		"email":       "charlie@example.com",
		"phone":       "555-5678",
	})

	// Dados para update usando customersUD
	data := map[string]interface{}{
		"customersUD": customerUD,
		"name":        "Charlie Brown Jr",
		"email":       "charlie.jr@example.com",
		"phone":       "555-9999",
	}

	// Act
	err := db.Update("customers", data)

	// Assert
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	// Verificar se foi atualizado
	record, err := db.GetRecord("SELECT * FROM customers WHERE customersUD = ?", customerUD)
	if err != nil {
		t.Fatalf("failed to verify update: %v", err)
	}
	if record["name"] != "Charlie Brown Jr" {
		t.Errorf("expected name 'Charlie Brown Jr', got '%v'", record["name"])
	}
	if record["email"] != "charlie.jr@example.com" {
		t.Errorf("expected email 'charlie.jr@example.com', got '%v'", record["email"])
	}
}

// RED: Teste para Delete em tabela com PK UUID nomeada como tableName+UD
func TestDatabase_Delete_WithTableNameUDColumn_ShouldDeleteRecord(t *testing.T) {
	// Arrange
	db := createTestDBWithTableNameUD(t)
	defer db.Close()

	// Inserir um registro
	customerUD := uuid.New().String()
	db.Insert("customers", map[string]interface{}{
		"customersUD": customerUD,
		"name":        "Diana Prince",
		"email":       "diana@example.com",
		"phone":       "555-0000",
	})

	// Act
	err := db.Delete("customers", customerUD)

	// Assert
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	// Verificar que foi deletado
	record, err := db.GetRecord("SELECT * FROM customers WHERE customersUD = ?", customerUD)
	if err != nil {
		t.Fatalf("failed to verify delete: %v", err)
	}
	if record != nil {
		t.Error("expected record to be deleted")
	}
}

// RED: Teste para múltiplos Updates com tableName+ID
func TestDatabase_Update_WithTableNameIDColumn_MultipleUpdates_ShouldSucceed(t *testing.T) {
	// Arrange
	db := createTestDBWithTableNameID(t)
	defer db.Close()

	// Inserir 3 registros
	ids := make([]uint64, 3)
	for i := 0; i < 3; i++ {
		db.Insert("orders", map[string]interface{}{
			"customer": "Customer " + string(rune(65+i)),
			"total":    (i + 1) * 1000,
			"status":   "pending",
		})
		ids[i] = db.GetLastInsertId()
	}

	// Act - atualizar todos os registros
	for i, id := range ids {
		data := map[string]interface{}{
			"ordersID": id,
			"customer": "Customer " + string(rune(65+i)),
			"total":    (i + 1) * 1500,
			"status":   "completed",
		}
		err := db.Update("orders", data)
		if err != nil {
			t.Errorf("update %d failed: %v", i, err)
		}
	}

	// Assert - verificar que todos foram atualizados
	records, err := db.GetRecords("SELECT * FROM orders WHERE status = ?", "completed")
	if err != nil {
		t.Fatalf("failed to get records: %v", err)
	}
	if len(records) != 3 {
		t.Errorf("expected 3 completed records, got %d", len(records))
	}
}

// RED: Teste para verificar que Update com ID errado não atualiza nenhum registro
func TestDatabase_Update_WithTableNameIDColumn_WithWrongID_ShouldNotUpdateAnything(t *testing.T) {
	// Arrange
	db := createTestDBWithTableNameID(t)
	defer db.Close()

	// Inserir um registro
	db.Insert("orders", map[string]interface{}{
		"customer": "Test Customer",
		"total":    1000,
		"status":   "pending",
	})

	// Tentar atualizar com ID inexistente
	data := map[string]interface{}{
		"ordersID": 9999,
		"customer": "Updated Customer",
		"total":    2000,
		"status":   "completed",
	}

	// Act
	err := db.Update("orders", data)

	// Assert - não deve dar erro (UPDATE sem WHERE match não é erro)
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	// Verificar que o registro original não foi alterado
	record, err := db.GetRecord("SELECT * FROM orders WHERE customer = ?", "Test Customer")
	if err != nil {
		t.Fatalf("failed to get record: %v", err)
	}
	if record == nil {
		t.Fatal("expected original record to still exist")
	}
	if record["status"] != "pending" {
		t.Errorf("expected status 'pending', got '%v'", record["status"])
	}
}

// RED: Teste para múltiplos Updates com tableName+UD
func TestDatabase_Update_WithTableNameUDColumn_MultipleUpdates_ShouldSucceed(t *testing.T) {
	// Arrange
	db := createTestDBWithTableNameUD(t)
	defer db.Close()

	// Inserir 3 registros
	uuids := make([]string, 3)
	for i := 0; i < 3; i++ {
		uuids[i] = uuid.New().String()
		db.Insert("customers", map[string]interface{}{
			"customersUD": uuids[i],
			"name":        "Customer " + string(rune(65+i)),
			"email":       "customer" + string(rune(65+i)) + "@example.com",
			"phone":       "555-000" + string(rune(48+i)),
		})
	}

	// Act - atualizar todos os registros
	for i, customerUD := range uuids {
		data := map[string]interface{}{
			"customersUD": customerUD,
			"name":        "Updated Customer " + string(rune(65+i)),
			"email":       "updated" + string(rune(65+i)) + "@example.com",
			"phone":       "555-999" + string(rune(48+i)),
		}
		err := db.Update("customers", data)
		if err != nil {
			t.Errorf("update %d failed: %v", i, err)
		}
	}

	// Assert - verificar que todos foram atualizados
	for i, customerUD := range uuids {
		record, err := db.GetRecord("SELECT * FROM customers WHERE customersUD = ?", customerUD)
		if err != nil {
			t.Fatalf("failed to get record %d: %v", i, err)
		}
		expectedName := "Updated Customer " + string(rune(65+i))
		if record["name"] != expectedName {
			t.Errorf("expected name '%s', got '%v'", expectedName, record["name"])
		}
	}
}

// RED: Teste para verificar Insert e Update em sequência com tableName+ID
func TestDatabase_InsertThenUpdate_WithTableNameIDColumn_ShouldWork(t *testing.T) {
	// Arrange
	db := createTestDBWithTableNameID(t)
	defer db.Close()

	// Act - Insert
	err := db.Insert("orders", map[string]interface{}{
		"customer": "John Doe",
		"total":    5000,
		"status":   "pending",
	})
	if err != nil {
		t.Fatalf("insert failed: %v", err)
	}
	id := db.GetLastInsertId()

	// Act - Update
	err = db.Update("orders", map[string]interface{}{
		"ordersID": id,
		"customer": "John Doe",
		"total":    5500,
		"status":   "shipped",
	})
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}

	// Assert
	record, err := db.GetRecord("SELECT * FROM orders WHERE ordersID = ?", id)
	if err != nil {
		t.Fatalf("failed to get record: %v", err)
	}
	if record["status"] != "shipped" {
		t.Errorf("expected status 'shipped', got '%v'", record["status"])
	}
	if record["total"] != "5500" {
		t.Errorf("expected total '5500', got '%v'", record["total"])
	}
}

// RED: Teste para verificar Insert e Update em sequência com tableName+UD
func TestDatabase_InsertThenUpdate_WithTableNameUDColumn_ShouldWork(t *testing.T) {
	// Arrange
	db := createTestDBWithTableNameUD(t)
	defer db.Close()

	customerUD := uuid.New().String()

	// Act - Insert
	err := db.Insert("customers", map[string]interface{}{
		"customersUD": customerUD,
		"name":        "Jane Smith",
		"email":       "jane@example.com",
		"phone":       "555-1111",
	})
	if err != nil {
		t.Fatalf("insert failed: %v", err)
	}

	// Act - Update
	err = db.Update("customers", map[string]interface{}{
		"customersUD": customerUD,
		"name":        "Jane Smith-Johnson",
		"email":       "jane.smith@example.com",
		"phone":       "555-2222",
	})
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}

	// Assert
	record, err := db.GetRecord("SELECT * FROM customers WHERE customersUD = ?", customerUD)
	if err != nil {
		t.Fatalf("failed to get record: %v", err)
	}
	if record["name"] != "Jane Smith-Johnson" {
		t.Errorf("expected name 'Jane Smith-Johnson', got '%v'", record["name"])
	}
	if record["email"] != "jane.smith@example.com" {
		t.Errorf("expected email 'jane.smith@example.com', got '%v'", record["email"])
	}
}

// RED: Teste para verificar que getPrimaryKeyColumn detecta corretamente tableName+ID
func TestDatabase_GetPrimaryKeyColumn_WithTableNameIDColumn_ShouldReturnCorrectName(t *testing.T) {
	// Arrange
	db := createTestDBWithTableNameID(t)
	defer db.Close()

	// Inserir um registro para garantir que a tabela existe
	db.Insert("orders", map[string]interface{}{
		"customer": "Test",
		"total":    100,
		"status":   "test",
	})
	id := db.GetLastInsertId()

	// Act - Delete usa getPrimaryKeyColumn internamente
	err := db.Delete("orders", id)

	// Assert
	if err != nil {
		t.Errorf("expected no error (getPrimaryKeyColumn should work), got %v", err)
	}

	// Verificar que foi deletado
	record, err := db.GetRecord("SELECT * FROM orders WHERE ordersID = ?", id)
	if err != nil {
		t.Fatalf("failed to verify delete: %v", err)
	}
	if record != nil {
		t.Error("expected record to be deleted")
	}
}

// RED: Teste para verificar que getPrimaryKeyColumn detecta corretamente tableName+UD
func TestDatabase_GetPrimaryKeyColumn_WithTableNameUDColumn_ShouldReturnCorrectName(t *testing.T) {
	// Arrange
	db := createTestDBWithTableNameUD(t)
	defer db.Close()

	customerUD := uuid.New().String()

	// Inserir um registro
	db.Insert("customers", map[string]interface{}{
		"customersUD": customerUD,
		"name":        "Test Customer",
		"email":       "test@example.com",
		"phone":       "555-0000",
	})

	// Act - Delete usa getPrimaryKeyColumn internamente
	err := db.Delete("customers", customerUD)

	// Assert
	if err != nil {
		t.Errorf("expected no error (getPrimaryKeyColumn should work), got %v", err)
	}

	// Verificar que foi deletado
	record, err := db.GetRecord("SELECT * FROM customers WHERE customersUD = ?", customerUD)
	if err != nil {
		t.Fatalf("failed to verify delete: %v", err)
	}
	if record != nil {
		t.Error("expected record to be deleted")
	}
}
