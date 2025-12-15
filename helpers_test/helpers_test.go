package helpers_test

import (
	"testing"

	"github.com/pericles-luz/go-database"
	"github.com/stretchr/testify/require"
)

// RED: Testes para convertPlaceholders

func TestConvertPlaceholders_MySQL_ShouldKeepQuestionMarks(t *testing.T) {
	// Arrange
	sqlQuery := "SELECT * FROM users WHERE id = ? AND name = ?"
	engine := database.ENGINE_MYSQL

	// Act
	result := database.ConvertPlaceholders(sqlQuery, engine)

	// Assert
	require.Equal(t, "SELECT * FROM users WHERE id = ? AND name = ?", result)
}

func TestConvertPlaceholders_PostgreSQL_ShouldConvertToDollarSigns(t *testing.T) {
	// Arrange
	sqlQuery := "SELECT * FROM users WHERE id = ? AND name = ?"
	engine := database.ENGINE_POSTGRES

	// Act
	result := database.ConvertPlaceholders(sqlQuery, engine)

	// Assert
	require.Equal(t, "SELECT * FROM users WHERE id = $1 AND name = $2", result)
}

func TestConvertPlaceholders_PostgreSQL_MultipleOccurrences(t *testing.T) {
	// Arrange
	sqlQuery := "INSERT INTO users (name, email, age) VALUES (?, ?, ?)"
	engine := database.ENGINE_POSTGRES

	// Act
	result := database.ConvertPlaceholders(sqlQuery, engine)

	// Assert
	require.Equal(t, "INSERT INTO users (name, email, age) VALUES ($1, $2, $3)", result)
}

func TestConvertPlaceholders_SQLite_ShouldKeepQuestionMarks(t *testing.T) {
	// Arrange
	sqlQuery := "DELETE FROM users WHERE id = ?"
	engine := database.ENGINE_SQLITE

	// Act
	result := database.ConvertPlaceholders(sqlQuery, engine)

	// Assert
	require.Equal(t, "DELETE FROM users WHERE id = ?", result)
}

func TestConvertPlaceholders_PostgreSQL_ComplexQuery(t *testing.T) {
	// Arrange
	sqlQuery := "UPDATE users SET name = ?, email = ?, age = ? WHERE id = ? AND status = ?"
	engine := database.ENGINE_POSTGRES

	// Act
	result := database.ConvertPlaceholders(sqlQuery, engine)

	// Assert
	require.Equal(t, "UPDATE users SET name = $1, email = $2, age = $3 WHERE id = $4 AND status = $5", result)
}

// RED: Testes para sanitizeIdentifier

func TestSanitizeIdentifier_ValidName_ShouldPass(t *testing.T) {
	// Arrange
	validNames := []string{"users", "user_table", "users123", "_private", "Table1"}

	for _, name := range validNames {
		// Act
		err := database.SanitizeIdentifier(name)

		// Assert
		require.NoError(t, err, "identifier '%s' should be valid", name)
	}
}

func TestSanitizeIdentifier_InvalidName_WithSemicolon_ShouldReturnError(t *testing.T) {
	// Arrange
	invalidName := "users; DROP TABLE users"

	// Act
	err := database.SanitizeIdentifier(invalidName)

	// Assert
	require.Error(t, err)
}

func TestSanitizeIdentifier_InvalidName_WithDashes_ShouldReturnError(t *testing.T) {
	// Arrange
	invalidName := "users--comment"

	// Act
	err := database.SanitizeIdentifier(invalidName)

	// Assert
	require.Error(t, err)
}

func TestSanitizeIdentifier_InvalidName_WithSlashAsterisk_ShouldReturnError(t *testing.T) {
	// Arrange
	invalidName := "users/*comment*/"

	// Act
	err := database.SanitizeIdentifier(invalidName)

	// Assert
	require.Error(t, err)
}

func TestSanitizeIdentifier_InvalidName_WithSpaces_ShouldReturnError(t *testing.T) {
	// Arrange
	invalidName := "user table"

	// Act
	err := database.SanitizeIdentifier(invalidName)

	// Assert
	require.Error(t, err)
}

func TestSanitizeIdentifier_InvalidName_StartingWithNumber_ShouldReturnError(t *testing.T) {
	// Arrange
	invalidName := "123users"

	// Act
	err := database.SanitizeIdentifier(invalidName)

	// Assert
	require.Error(t, err)
}

func TestSanitizeIdentifier_InvalidName_WithQuotes_ShouldReturnError(t *testing.T) {
	// Arrange
	invalidNames := []string{"users'", `users"`, "users`"}

	for _, name := range invalidNames {
		// Act
		err := database.SanitizeIdentifier(name)

		// Assert
		require.Error(t, err, "identifier with quotes '%s' should be invalid", name)
	}
}

func TestSanitizeIdentifier_EmptyString_ShouldReturnError(t *testing.T) {
	// Arrange
	invalidName := ""

	// Act
	err := database.SanitizeIdentifier(invalidName)

	// Assert
	require.Error(t, err)
}
