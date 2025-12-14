package database

import (
	"fmt"
	"regexp"
	"strings"
)

// ConvertPlaceholders converte placeholders ? para formato específico da engine.
// MySQL/SQLite: mantém ?
// PostgreSQL: converte para $1, $2, $3...
//
// Esta função é exportada para permitir testes e uso externo se necessário.
func ConvertPlaceholders(sqlQuery string, engine string) string {
	if engine != ENGINE_POSTGRES {
		return sqlQuery
	}

	// Converter ? para $1, $2, $3...
	result := sqlQuery
	counter := 1
	for strings.Contains(result, "?") {
		result = strings.Replace(result, "?", fmt.Sprintf("$%d", counter), 1)
		counter++
	}

	return result
}

// SanitizeIdentifier valida nomes de tabela/coluna para prevenir SQL injection.
// Permite apenas identificadores que começam com letra ou underscore,
// seguidos de letras, números ou underscores.
//
// Retorna erro se o identificador for inválido.
func SanitizeIdentifier(identifier string) error {
	if identifier == "" {
		return fmt.Errorf("identifier cannot be empty")
	}

	// Permitir apenas letras, números e underscore
	// Deve começar com letra ou underscore
	matched, err := regexp.MatchString(`^[a-zA-Z_][a-zA-Z0-9_]*$`, identifier)
	if err != nil {
		return err
	}

	if !matched {
		return fmt.Errorf("invalid identifier: %s (only letters, numbers and underscore allowed)", identifier)
	}

	return nil
}
