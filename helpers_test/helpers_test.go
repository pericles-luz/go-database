package helpers_test

import (
	"testing"

	"github.com/pericles-luz/go-database"
)

// RED: Testes para convertPlaceholders

func TestConvertPlaceholders_MySQL_ShouldKeepQuestionMarks(t *testing.T) {
	// Arrange
	sqlQuery := "SELECT * FROM users WHERE id = ? AND name = ?"
	engine := database.ENGINE_MYSQL

	// Act
	result := database.ConvertPlaceholders(sqlQuery, engine)

	// Assert
	expected := "SELECT * FROM users WHERE id = ? AND name = ?"
	if result != expected {
		t.Errorf("expected %s, got %s", expected, result)
	}
}

func TestConvertPlaceholders_PostgreSQL_ShouldConvertToDollarSigns(t *testing.T) {
	// Arrange
	sqlQuery := "SELECT * FROM users WHERE id = ? AND name = ?"
	engine := database.ENGINE_POSTGRES

	// Act
	result := database.ConvertPlaceholders(sqlQuery, engine)

	// Assert
	expected := "SELECT * FROM users WHERE id = $1 AND name = $2"
	if result != expected {
		t.Errorf("expected %s, got %s", expected, result)
	}
}

func TestConvertPlaceholders_PostgreSQL_MultipleOccurrences(t *testing.T) {
	// Arrange
	sqlQuery := "INSERT INTO users (name, email, age) VALUES (?, ?, ?)"
	engine := database.ENGINE_POSTGRES

	// Act
	result := database.ConvertPlaceholders(sqlQuery, engine)

	// Assert
	expected := "INSERT INTO users (name, email, age) VALUES ($1, $2, $3)"
	if result != expected {
		t.Errorf("expected %s, got %s", expected, result)
	}
}

func TestConvertPlaceholders_SQLite_ShouldKeepQuestionMarks(t *testing.T) {
	// Arrange
	sqlQuery := "DELETE FROM users WHERE id = ?"
	engine := database.ENGINE_SQLITE

	// Act
	result := database.ConvertPlaceholders(sqlQuery, engine)

	// Assert
	expected := "DELETE FROM users WHERE id = ?"
	if result != expected {
		t.Errorf("expected %s, got %s", expected, result)
	}
}

func TestConvertPlaceholders_PostgreSQL_ComplexQuery(t *testing.T) {
	// Arrange
	sqlQuery := "UPDATE users SET name = ?, email = ?, age = ? WHERE id = ? AND status = ?"
	engine := database.ENGINE_POSTGRES

	// Act
	result := database.ConvertPlaceholders(sqlQuery, engine)

	// Assert
	expected := "UPDATE users SET name = $1, email = $2, age = $3 WHERE id = $4 AND status = $5"
	if result != expected {
		t.Errorf("expected %s, got %s", expected, result)
	}
}

// RED: Testes para sanitizeIdentifier

func TestSanitizeIdentifier_ValidName_ShouldPass(t *testing.T) {
	// Arrange
	validNames := []string{"users", "user_table", "users123", "_private", "Table1"}

	for _, name := range validNames {
		// Act
		err := database.SanitizeIdentifier(name)

		// Assert
		if err != nil {
			t.Errorf("expected no error for valid identifier '%s', got: %v", name, err)
		}
	}
}

func TestSanitizeIdentifier_InvalidName_WithSemicolon_ShouldReturnError(t *testing.T) {
	// Arrange
	invalidName := "users; DROP TABLE users"

	// Act
	err := database.SanitizeIdentifier(invalidName)

	// Assert
	if err == nil {
		t.Errorf("expected error for SQL injection attempt, got nil")
	}
}

func TestSanitizeIdentifier_InvalidName_WithDashes_ShouldReturnError(t *testing.T) {
	// Arrange
	invalidName := "users--comment"

	// Act
	err := database.SanitizeIdentifier(invalidName)

	// Assert
	if err == nil {
		t.Errorf("expected error for SQL comment injection, got nil")
	}
}

func TestSanitizeIdentifier_InvalidName_WithSlashAsterisk_ShouldReturnError(t *testing.T) {
	// Arrange
	invalidName := "users/*comment*/"

	// Act
	err := database.SanitizeIdentifier(invalidName)

	// Assert
	if err == nil {
		t.Errorf("expected error for SQL comment injection, got nil")
	}
}

func TestSanitizeIdentifier_InvalidName_WithSpaces_ShouldReturnError(t *testing.T) {
	// Arrange
	invalidName := "user table"

	// Act
	err := database.SanitizeIdentifier(invalidName)

	// Assert
	if err == nil {
		t.Errorf("expected error for identifier with spaces, got nil")
	}
}

func TestSanitizeIdentifier_InvalidName_StartingWithNumber_ShouldReturnError(t *testing.T) {
	// Arrange
	invalidName := "123users"

	// Act
	err := database.SanitizeIdentifier(invalidName)

	// Assert
	if err == nil {
		t.Errorf("expected error for identifier starting with number, got nil")
	}
}

func TestSanitizeIdentifier_InvalidName_WithQuotes_ShouldReturnError(t *testing.T) {
	// Arrange
	invalidNames := []string{"users'", `users"`, "users`"}

	for _, name := range invalidNames {
		// Act
		err := database.SanitizeIdentifier(name)

		// Assert
		if err == nil {
			t.Errorf("expected error for identifier with quotes '%s', got nil", name)
		}
	}
}

func TestSanitizeIdentifier_EmptyString_ShouldReturnError(t *testing.T) {
	// Arrange
	invalidName := ""

	// Act
	err := database.SanitizeIdentifier(invalidName)

	// Assert
	if err == nil {
		t.Errorf("expected error for empty identifier, got nil")
	}
}
