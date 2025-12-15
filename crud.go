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
	} else if data["id"] != nil {
		keyName = "id"
	} else if data[tableName+"UD"] != nil {
		keyName = tableName + "UD"
	} else if data["ud"] != nil {
		keyName = "ud"
	} else {
		return errors.New("no id or ud provided for update")
	}

	keyValue := data[keyName]

	// Detectar qual coluna de chave primária usar na tabela
	pkColumn, err := db.getPrimaryKeyColumn(tableName)
	if err != nil {
		return fmt.Errorf("failed to detect primary key column: %w", err)
	}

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

	// Usar a coluna detectada no WHERE
	sqlQuery := fmt.Sprintf(
		"UPDATE %s SET %s WHERE %s = ?",
		tableName,
		strings.Join(setClauses, ", "),
		pkColumn,
	)

	err = db.Exec(sqlQuery, values...)
	if err != nil {
		return err
	}

	return nil
}

// getPrimaryKeyColumn detecta qual coluna de chave primária usar (id ou ud)
func (db *Database) getPrimaryKeyColumn(tableName string) (string, error) {
	var query string

	switch {
	case db.IsSQLite():
		query = fmt.Sprintf("PRAGMA table_info(%s)", tableName)
	case db.IsMySQL():
		query = fmt.Sprintf("SHOW COLUMNS FROM %s WHERE `Key` = 'PRI'", tableName)
	case db.IsPostgres():
		query = fmt.Sprintf(`
			SELECT a.attname
			FROM pg_index i
			JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = ANY(i.indkey)
			WHERE i.indrelid = '%s'::regclass AND i.indisprimary
		`, tableName)
	default:
		return "id", nil // fallback para id
	}

	rows, err := db.database.Query(query)
	if err != nil {
		// Se falhar, usa "id" como padrão
		return "id", nil
	}
	defer rows.Close()

	if db.IsSQLite() {
		// PRAGMA table_info retorna: cid, name, type, notnull, dflt_value, pk
		for rows.Next() {
			var cid int
			var name, colType string
			var notnull, pk int
			var dfltValue interface{}

			err := rows.Scan(&cid, &name, &colType, &notnull, &dfltValue, &pk)
			if err != nil {
				continue
			}

			if pk == 1 {
				return name, nil
			}
		}
	} else if db.IsMySQL() {
		// SHOW COLUMNS retorna: Field, Type, Null, Key, Default, Extra
		for rows.Next() {
			var field, colType, null, key string
			var defaultVal, extra interface{}

			err := rows.Scan(&field, &colType, &null, &key, &defaultVal, &extra)
			if err != nil {
				continue
			}

			if key == "PRI" {
				return field, nil
			}
		}
	} else if db.IsPostgres() {
		// Query customizada retorna apenas attname
		for rows.Next() {
			var name string
			err := rows.Scan(&name)
			if err != nil {
				continue
			}
			return name, nil
		}
	}

	return "id", nil // fallback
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

	// Detectar qual coluna de chave primária usar
	pkColumn, err := db.getPrimaryKeyColumn(tableName)
	if err != nil {
		return fmt.Errorf("failed to detect primary key column: %w", err)
	}

	sqlQuery := fmt.Sprintf("DELETE FROM %s WHERE %s = ?", tableName, pkColumn)

	err = db.Exec(sqlQuery, id)
	if err != nil {
		return err
	}

	return nil
}
