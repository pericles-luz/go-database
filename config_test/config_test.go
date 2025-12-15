package config_test

import (
	"testing"

	"github.com/pericles-luz/go-database"
	"github.com/stretchr/testify/require"
)

// RED: Teste para validar que Config pode ser criada com valores válidos
func TestConfig_New_WithValidValues_ShouldCreateConfig(t *testing.T) {
	// Arrange & Act
	cfg := &database.Config{
		Host:     "localhost",
		Port:     3306,
		User:     "root",
		Password: "password",
		DBName:   "testdb",
		Engine:   "mysql",
		Name:     "main",
	}

	// Assert
	require.Equal(t, "localhost", cfg.Host)
	require.Equal(t, 3306, cfg.Port)
	require.Equal(t, "root", cfg.User)
	require.Equal(t, "testdb", cfg.DBName)
	require.Equal(t, "mysql", cfg.Engine)
}

// RED: Teste para GetDSN com MySQL e configuração válida
func TestConfig_GetDSN_MySQL_WithValidConfig_ShouldReturnValidDSN(t *testing.T) {
	// Arrange
	cfg := &database.Config{
		Host:     "localhost",
		Port:     3306,
		User:     "root",
		Password: "password",
		DBName:   "testdb",
		Engine:   "mysql",
	}

	// Act
	dsn, err := cfg.GetDSN()

	// Assert
	require.NoError(t, err)
	require.Equal(t, "root:password@tcp(localhost:3306)/testdb?parseTime=true", dsn)
}

// RED: Teste para GetDSN com MySQL sem senha
func TestConfig_GetDSN_MySQL_WithoutPassword_ShouldReturnValidDSN(t *testing.T) {
	// Arrange
	cfg := &database.Config{
		Host:     "localhost",
		Port:     3306,
		User:     "root",
		Password: "",
		DBName:   "testdb",
		Engine:   "mysql",
	}

	// Act
	dsn, err := cfg.GetDSN()

	// Assert
	require.NoError(t, err)
	require.Equal(t, "root@tcp(localhost:3306)/testdb?parseTime=true", dsn)
}

// RED: Teste para GetDSN com configuração inválida (sem host)
func TestConfig_GetDSN_WithoutHost_ShouldReturnError(t *testing.T) {
	// Arrange
	cfg := &database.Config{
		Host:     "",
		Port:     3306,
		User:     "root",
		Password: "password",
		DBName:   "testdb",
		Engine:   "mysql",
	}

	// Act
	_, err := cfg.GetDSN()

	// Assert
	require.Error(t, err)
}

// RED: Teste para GetDSN com configuração inválida (sem user)
func TestConfig_GetDSN_WithoutUser_ShouldReturnError(t *testing.T) {
	// Arrange
	cfg := &database.Config{
		Host:     "localhost",
		Port:     3306,
		User:     "",
		Password: "password",
		DBName:   "testdb",
		Engine:   "mysql",
	}

	// Act
	_, err := cfg.GetDSN()

	// Assert
	require.Error(t, err)
}

// RED: Teste para GetDSN com configuração inválida (sem dbname)
func TestConfig_GetDSN_WithoutDBName_ShouldReturnError(t *testing.T) {
	// Arrange
	cfg := &database.Config{
		Host:     "localhost",
		Port:     3306,
		User:     "root",
		Password: "password",
		DBName:   "",
		Engine:   "mysql",
	}

	// Act
	_, err := cfg.GetDSN()

	// Assert
	require.Error(t, err)
}

// RED: Teste para GetDSN com engine inválida
func TestConfig_GetDSN_WithInvalidEngine_ShouldReturnError(t *testing.T) {
	// Arrange
	cfg := &database.Config{
		Host:     "localhost",
		Port:     3306,
		User:     "root",
		Password: "password",
		DBName:   "testdb",
		Engine:   "invalid",
	}

	// Act
	_, err := cfg.GetDSN()

	// Assert
	require.Error(t, err)
}

// RED: Teste para GetDSN com PostgreSQL e configuração válida
func TestConfig_GetDSN_PostgreSQL_WithValidConfig_ShouldReturnValidDSN(t *testing.T) {
	// Arrange
	cfg := &database.Config{
		Host:     "localhost",
		Port:     5432,
		User:     "postgres",
		Password: "password",
		DBName:   "testdb",
		Engine:   "postgres",
	}

	// Act
	dsn, err := cfg.GetDSN()

	// Assert
	require.NoError(t, err)
	require.Equal(t, "host=localhost port=5432 user=postgres password=password dbname=testdb sslmode=disable", dsn)
}

// RED: Teste para GetDSN com PostgreSQL sem senha
func TestConfig_GetDSN_PostgreSQL_WithoutPassword_ShouldReturnValidDSN(t *testing.T) {
	// Arrange
	cfg := &database.Config{
		Host:     "localhost",
		Port:     5432,
		User:     "postgres",
		Password: "",
		DBName:   "testdb",
		Engine:   "postgres",
	}

	// Act
	dsn, err := cfg.GetDSN()

	// Assert
	require.NoError(t, err)
	require.Equal(t, "host=localhost port=5432 user=postgres dbname=testdb sslmode=disable", dsn)
}

// RED: Teste para GetDSN com SQLite e configuração válida
func TestConfig_GetDSN_SQLite_WithValidConfig_ShouldReturnValidDSN(t *testing.T) {
	// Arrange
	cfg := &database.Config{
		DBName: "/tmp/test.db",
		Engine: "sqlite3",
	}

	// Act
	dsn, err := cfg.GetDSN()

	// Assert
	require.NoError(t, err)
	require.Equal(t, "/tmp/test.db", dsn)
}

// RED: Teste para GetDSN com SQLite sem DBName
func TestConfig_GetDSN_SQLite_WithoutDBName_ShouldReturnError(t *testing.T) {
	// Arrange
	cfg := &database.Config{
		DBName: "",
		Engine: "sqlite3",
	}

	// Act
	_, err := cfg.GetDSN()

	// Assert
	require.Error(t, err)
}
