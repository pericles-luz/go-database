/*
Package database fornece uma abstração simplificada para operações de banco de dados relacionais.

Este pacote facilita conexões com MySQL, PostgreSQL e SQLite, oferecendo:
  - Pool de conexões gerenciado automaticamente
  - Operações CRUD simplificadas
  - Prepared statements automáticos
  - Timeout configurável para todas operações
  - Conversão automática de placeholders (? → $1,$2 para PostgreSQL)
  - Gerenciamento de múltiplas conexões via Pool
  - Validação contra SQL injection em identificadores

# Exemplo Básico

	cfg := &database.Config{
		Host:     "localhost",
		Port:     3306,
		User:     "root",
		Password: "senha",
		DBName:   "meudb",
		Engine:   database.ENGINE_MYSQL,
	}

	db, err := database.NewDatabase(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Inserir registro
	data := map[string]interface{}{
		"name":  "João",
		"email": "joao@example.com",
	}
	err = db.Insert("users", data)
	if err != nil {
		log.Fatal(err)
	}

	// Buscar registro
	record, err := db.GetRecord("SELECT * FROM users WHERE id = ?", 1)
	if err != nil {
		log.Fatal(err)
	}

# Engines Suportadas

O pacote suporta três engines de banco de dados:
  - MySQL (ENGINE_MYSQL): engine padrão, porta 3306
  - PostgreSQL (ENGINE_POSTGRES): com conversão automática de placeholders, porta 5432
  - SQLite (ENGINE_SQLITE): ideal para testes e desenvolvimento

# Conversão de Placeholders

Ao usar PostgreSQL, o pacote converte automaticamente placeholders ? para $1, $2, $3...
Você sempre usa ? em suas queries, independente da engine:

	// Esta query funciona em MySQL, PostgreSQL e SQLite
	db.GetRecord("SELECT * FROM users WHERE name = ? AND age > ?", "João", 18)

	// No PostgreSQL, internamente é convertida para:
	// SELECT * FROM users WHERE name = $1 AND age > $2

# Pool de Conexões

Para gerenciar múltiplas conexões nomeadas:

	pool := database.NewPool()
	pool.AddConnection("main", mainDB)
	pool.AddConnection("reports", reportsDB)

	conn := pool.GetConnection("main")
	if conn != nil {
		records, _ := conn.GetRecords("SELECT * FROM users")
	}

# Segurança

O pacote valida automaticamente nomes de tabelas e colunas em operações CRUD
para prevenir SQL injection. Apenas letras, números e underscores são permitidos:

	// Válido
	db.Insert("users", data)
	db.Insert("user_profiles", data)

	// Inválido - retorna erro
	db.Insert("users; DROP TABLE users", data)  // SQL injection bloqueado

Valores de parâmetros são sempre seguros através de prepared statements.

# Timeouts

Todas as operações têm timeouts configuráveis:
  - Conexão inicial: 10 segundos (DefaultConnTimeout)
  - Queries: 50 segundos (DefaultQueryTimeout)
  - Queries longas (GetRecords): 30 segundos

# Configuração do Pool de Conexões

O pool é configurado automaticamente com valores padrão:
  - MaxOpenConns: 25 conexões
  - MaxIdleConns: 5 conexões
  - ConnMaxLifetime: 5 minutos

Para mais informações e exemplos, consulte: https://github.com/pericles-luz/go-database
*/
package database
