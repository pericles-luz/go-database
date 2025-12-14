package database

import (
	"errors"
	"fmt"
	"strings"
)

// Insert insere um novo registro na tabela especificada
func (db *Database) Insert(tableName string, data map[string]interface{}) error {
	if db.database == nil {
		return errors.New("no database connection available")
	}

	// Validar nome da tabela para prevenir SQL injection
	if err := SanitizeIdentifier(tableName); err != nil {
		return fmt.Errorf("invalid table name: %w", err)
	}

	if len(data) == 0 {
		return errors.New("no data provided for insert")
	}

	var keys []string
	var values []interface{}
	var placeholders []string

	for key, value := range data {
		keys = append(keys, key)
		values = append(values, value)
		placeholders = append(placeholders, "?")
	}

	sqlQuery := fmt.Sprintf(
		"INSERT INTO %s (%s) VALUES (%s)",
		tableName,
		strings.Join(keys, ", "),
		strings.Join(placeholders, ", "),
	)

	err := db.Exec(sqlQuery, values...)
	if err != nil {
		return err
	}

	return nil
}

// Update atualiza um registro existente na tabela especificada
func (db *Database) Update(tableName string, data map[string]interface{}) error {
	if db.database == nil {
		return errors.New("no database connection available")
	}

	// Validar nome da tabela para prevenir SQL injection
	if err := SanitizeIdentifier(tableName); err != nil {
		return fmt.Errorf("invalid table name: %w", err)
	}

	if len(data) == 0 {
		return errors.New("no data provided for update")
	}

	// Determinar qual campo usar como ID no map de dados
	keyName := "id"
	if data[tableName+"ID"] != nil {
		keyName = tableName + "ID"
	} else if data[tableName+"UD"] != nil {
		keyName = tableName + "UD"
	} else if data["id"] == nil {
		return errors.New("no id provided for update")
	}

	keyValue := data[keyName]

	var setClauses []string
	var values []interface{}

	for key, value := range data {
		// Excluir o campo de identificação do SET
		if key != keyName {
			setClauses = append(setClauses, fmt.Sprintf("%s = ?", key))
			values = append(values, value)
		}
	}

	// Adicionar o ID ao final dos valores
	values = append(values, keyValue)

	// A coluna WHERE sempre é "id" na tabela
	sqlQuery := fmt.Sprintf(
		"UPDATE %s SET %s WHERE id = ?",
		tableName,
		strings.Join(setClauses, ", "),
	)

	err := db.Exec(sqlQuery, values...)
	if err != nil {
		return err
	}

	return nil
}

// Delete remove um registro da tabela especificada
func (db *Database) Delete(tableName string, id interface{}) error {
	if db.database == nil {
		return errors.New("no database connection available")
	}

	// Validar nome da tabela para prevenir SQL injection
	if err := SanitizeIdentifier(tableName); err != nil {
		return fmt.Errorf("invalid table name: %w", err)
	}

	sqlQuery := fmt.Sprintf("DELETE FROM %s WHERE id = ?", tableName)

	err := db.Exec(sqlQuery, id)
	if err != nil {
		return err
	}

	return nil
}
