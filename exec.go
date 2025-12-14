package database

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// GetResult retorna o resultado da última execução
func (db *Database) GetResult() (sql.Result, error) {
	if db.res == nil {
		return nil, errors.New("no result to return")
	}
	return db.res, nil
}

// GetLastInsertId retorna o ID do último registro inserido
func (db *Database) GetLastInsertId() uint64 {
	result, err := db.GetResult()
	if err != nil {
		return 0
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0
	}

	return uint64(id)
}

// GetStmt cria e retorna um prepared statement
func (db *Database) GetStmt(sqlQuery string) (*sql.Stmt, error) {
	if db.database == nil {
		return nil, errors.New("no database connection available")
	}

	// Converter placeholders conforme engine
	convertedQuery := ConvertPlaceholders(sqlQuery, db.engine)

	ctx, cancelfunc := context.WithTimeout(context.Background(), 50*time.Second)
	defer cancelfunc()

	stmt, err := db.database.PrepareContext(ctx, convertedQuery)
	if err != nil {
		return nil, err
	}

	return stmt, nil
}

// Exec executa um comando SQL (INSERT, UPDATE, DELETE, etc.)
func (db *Database) Exec(sqlQuery string, data ...interface{}) error {
	if db.database == nil {
		return errors.New("no database connection available")
	}

	ctx, cancelfunc := context.WithTimeout(context.Background(), 50*time.Second)
	defer cancelfunc()

	stmt, err := db.GetStmt(sqlQuery)
	if err != nil {
		return err
	}
	defer stmt.Close()

	if len(data) == 0 {
		result, err := stmt.ExecContext(ctx)
		if err != nil {
			return err
		}
		db.res = result
	} else {
		result, err := stmt.ExecContext(ctx, data...)
		if err != nil {
			return err
		}
		db.res = result
	}

	return nil
}
