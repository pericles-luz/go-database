package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// GetOne busca um único valor do banco de dados
func (db *Database) GetOne(sqlQuery string, data ...interface{}) ([]byte, error) {
	if db.database == nil {
		return nil, errors.New("no database connection available")
	}

	// Adiciona LIMIT 1 se não estiver presente
	if !strings.HasSuffix(strings.ToUpper(strings.TrimSpace(sqlQuery)), "LIMIT 1") {
		sqlQuery = fmt.Sprintf("%s LIMIT 1", sqlQuery)
	}

	ctx, cancelfunc := context.WithTimeout(context.Background(), 50*time.Second)
	defer cancelfunc()

	stmt, err := db.GetStmt(sqlQuery)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	query, err := stmt.QueryContext(ctx, data...)
	if err != nil {
		return nil, err
	}
	defer query.Close()

	if !query.Next() {
		return nil, nil
	}

	var result []byte
	if err = query.Scan(&result); err != nil {
		return nil, err
	}

	return result, nil
}

// GetRecord busca um único registro do banco de dados
func (db *Database) GetRecord(sqlQuery string, data ...interface{}) (map[string]interface{}, error) {
	if db.database == nil {
		return nil, errors.New("no database connection available")
	}

	// Adiciona LIMIT 1 se não estiver presente
	if !strings.HasSuffix(strings.ToUpper(strings.TrimSpace(sqlQuery)), "LIMIT 1") {
		sqlQuery = fmt.Sprintf("%s LIMIT 1", sqlQuery)
	}

	ctx, cancelfunc := context.WithTimeout(context.Background(), 50*time.Second)
	defer cancelfunc()

	stmt, err := db.GetStmt(sqlQuery)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	query, err := stmt.QueryContext(ctx, data...)
	if err != nil {
		return nil, err
	}
	defer query.Close()

	return db.GetLine(query)
}

// GetRecords busca múltiplos registros do banco de dados
func (db *Database) GetRecords(sqlQuery string, data ...interface{}) ([]map[string]interface{}, error) {
	if db.database == nil {
		return nil, errors.New("no database connection available")
	}

	ctx, cancelfunc := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelfunc()

	stmt, err := db.GetStmt(sqlQuery)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	query, err := stmt.QueryContext(ctx, data...)
	if err != nil {
		return nil, err
	}
	defer query.Close()

	if err := query.Err(); err == sql.ErrNoRows {
		return make([]map[string]interface{}, 0), nil
	}
	if err := query.Err(); err != nil {
		return nil, err
	}
	if query == nil {
		return nil, errors.New("query is nil")
	}

	result := make([]map[string]interface{}, 0)
	var line map[string]interface{}
	for query.Next() {
		if line, err = db.makeRecord(query); err != nil {
			return nil, err
		}
		result = append(result, line)
	}

	return result, nil
}

// GetLine processa uma linha de resultado da query
func (db *Database) GetLine(query *sql.Rows) (map[string]interface{}, error) {
	if query == nil {
		return nil, errors.New("query is nil")
	}

	if err := query.Err(); err == sql.ErrNoRows {
		return nil, err
	}
	if err := query.Err(); err != nil {
		return nil, err
	}

	if !query.Next() {
		return nil, nil
	}

	return db.makeRecord(query)
}

// makeRecord converte uma linha de sql.Rows em um map[string]interface{}
func (db *Database) makeRecord(query *sql.Rows) (map[string]interface{}, error) {
	columns, err := query.Columns()
	if err != nil {
		return nil, err
	}

	line := make([]sql.NullString, len(columns))
	scanArgs := make([]interface{}, len(columns))
	for i := range line {
		scanArgs[i] = &line[i]
	}

	if err := query.Scan(scanArgs...); err != nil {
		return nil, err
	}

	result := make(map[string]interface{})
	for i := range line {
		if line[i].Valid {
			result[columns[i]] = line[i].String
		} else {
			result[columns[i]] = nil
		}
	}

	return result, nil
}
