# go-database

Pacote Go para facilitar o acesso a bancos de dados relacionais, fornecendo uma interface simplificada e reutilizável para operações comuns de banco de dados.

## Objetivo

Este pacote tem como objetivo fornecer uma abstração sobre o `database/sql` do Go, facilitando:

- Conexão com múltiplos bancos de dados (MySQL, PostgreSQL, SQLite)
- Pool de conexões gerenciado
- Operações CRUD simplificadas
- Tratamento consistente de erros
- Suporte a prepared statements
- Timeout configurável para operações

## Princípios de Desenvolvimento

### Test-Driven Development (TDD)

**IMPORTANTE**: O desenvolvimento deste pacote DEVE seguir rigorosamente a metodologia TDD.

#### Ciclo TDD

1. **Red**: Escreva um teste que falha
   - Escreva o teste para a funcionalidade desejada
   - Execute o teste e confirme que ele falha
   - O teste deve falhar pela razão correta (funcionalidade não implementada)

2. **Green**: Faça o teste passar
   - Escreva o código mínimo necessário para fazer o teste passar
   - Não se preocupe com elegância neste momento
   - Execute todos os testes e confirme que passam

3. **Refactor**: Melhore o código
   - Refatore o código mantendo os testes passando
   - Melhore a qualidade, legibilidade e estrutura
   - Execute os testes após cada refatoração

#### Diretrizes para Testes

- **Isolamento**: Testes em diretórios separados (`xxx_test/`) para melhor organização
- **Cobertura**: Todos os métodos públicos devem ter testes
- **Independência**: Cada teste deve ser independente
- **Clareza**: Use nomes descritivos (ex: `TestDatabase_Connect_WithValidConfig_ShouldSucceed`)
- **Mocks**: Use mocks e stubs para isolar dependências externas
- **Edge Cases**: Teste casos de borda e condições de erro

#### Estrutura de Testes

```go
func TestComponent_Method_Scenario_ExpectedBehavior(t *testing.T) {
    // Arrange: Configure o ambiente de teste

    // Act: Execute a ação sendo testada

    // Assert: Verifique os resultados
}
```

## Arquitetura

### Componentes Principais

1. **Database** (`database.go`)
   - Estrutura principal e interface
   - Gerenciamento de conexão
   - Constantes de engines
   - Getters e setters básicos

2. **Config** (`config.go`)
   - Estrutura de configuração
   - Geração de DSN por engine
   - Validação de parâmetros

3. **Query** (`query.go`)
   - Operações de leitura (SELECT)
   - GetOne, GetRecord, GetRecords
   - Parsing de resultados

4. **Exec** (`exec.go`)
   - Operações de execução genéricas
   - Prepared statements
   - Gerenciamento de resultados

5. **CRUD** (`crud.go`)
   - Insert, Update, Delete
   - Operações específicas de manipulação

6. **Pool** (`pool.go`)
   - Gerenciamento de múltiplas conexões
   - Pool nomeado de conexões
   - Ciclo de vida das conexões

7. **Helpers** (`helpers.go`)
   - Funções auxiliares compartilhadas
   - Conversões de tipos
   - Parsing de dados

### Engines Suportadas

- **MySQL**: Engine padrão
- **PostgreSQL**: Suporte completo
- **SQLite**: Para desenvolvimento e testes

## Estrutura do Projeto

```
go-database/
├── CLAUDE.md                  # Este arquivo - documentação e diretrizes
├── go.mod                     # Módulo Go
│
├── database.go                # Core: estrutura, interface, conexão
├── config.go                  # Configuração e DSN
├── query.go                   # Operações de leitura (SELECT)
├── exec.go                    # Operações de execução genéricas
├── crud.go                    # Operações CRUD
├── pool.go                    # Gerenciamento de pool
├── helpers.go                 # Funções auxiliares
│
├── database_test/             # Testes do core
│   └── database_test.go       # Testes de conexão, interface, getters
│
├── config_test/               # Testes de configuração
│   └── config_test.go         # Testes de DSN, validação
│
├── query_test/                # Testes de queries
│   └── query_test.go          # Testes de SELECT, parsing
│
├── exec_test/                 # Testes de execução
│   └── exec_test.go           # Testes de Exec, prepared statements
│
├── crud_test/                 # Testes CRUD
│   └── crud_test.go           # Testes de Insert, Update, Delete
│
└── pool_test/                 # Testes do pool
    └── pool_test.go           # Testes de pool de conexões
```

### Responsabilidades por Arquivo

#### `database.go`
- Interface `IDatabase`
- Constantes de engines (`ENGINE_MYSQL`, `ENGINE_POSTGRES`, `ENGINE_SQLITE`)
- Estrutura `Database`
- `NewDatabase()`, `NewDatabaseWithConnection()`
- `connect()`, `open()`, `openDBWithStartupWait()`
- `configureConnectionPool()`
- `IsConnected()`, `Close()`
- `GetDatabase()`, `SetEngine()`
- `IsMySQL()`, `IsPostgres()`, `IsSQLite()`
- `GetName()`

#### `config.go`
- Estrutura `Config`
- `GetDSN()` por engine
- Validação de configuração
- Constantes de configuração padrão

#### `query.go`
- `GetOne()` - busca um único valor
- `GetRecord()` - busca um registro
- `GetRecords()` - busca múltiplos registros
- `GetLine()` - processa uma linha do resultado
- `makeRecord()` - converte sql.Rows para map

#### `exec.go`
- `Exec()` - executa comandos SQL
- `GetStmt()` - cria prepared statement
- `GetResult()` - retorna resultado da última execução
- `GetLastInsertId()` - retorna último ID inserido

#### `crud.go`
- `Insert()` - insere registro
- `Update()` - atualiza registro
- `Delete()` - remove registro
- Helpers específicos de CRUD

#### `pool.go`
- Estrutura `Pool`
- `NewPool()` - cria novo pool
- `GetConnection()` - busca conexão por nome
- `AddConnection()` - adiciona nova conexão
- `RemoveConnection()` - remove e fecha conexão
- `IsConnected()` - verifica status da conexão

#### `helpers.go`
- Funções de conversão de tipos
- Parsing de valores
- Utilidades compartilhadas

## Convenções de Código

### Nomenclatura

1. **Interfaces**: Começam com `I` (ex: `IDatabase`)
2. **Constantes**: UPPER_CASE com underscore (ex: `ENGINE_MYSQL`)
3. **Funções exportadas**: PascalCase (ex: `NewDatabase`)
4. **Funções privadas**: camelCase (ex: `makeRecord`)
5. **Estruturas**: PascalCase (ex: `Database`, `Pool`)

### Tratamento de Erros

1. Sempre retorne erros descritivos e contextualizados
2. Use `errors.New()` para erros simples e estáticos
3. Use `fmt.Errorf()` para erros formatados com contexto
4. Use `errors.Wrap()` para adicionar contexto a erros existentes
5. Log antes de retornar erros críticos (ex: falha de conexão)
6. Não use `log.Fatal()` em bibliotecas (apenas em `main`)

### Contexto e Timeout

1. Use `context.WithTimeout` para todas as operações de banco
2. Timeout padrão para queries: 50 segundos
3. Timeout para queries longas: 30 segundos (bulk operations)
4. Timeout de inicialização: 10 segundos
5. Sempre use `defer cancelfunc()` após criar contexto

### Organização de Imports

```go
import (
    // Standard library
    "context"
    "database/sql"
    "errors"

    // Third-party
    _ "github.com/go-sql-driver/mysql"

    // Internal
    "go-database/config"
)
```

## Roadmap de Desenvolvimento

### Fase 1: Fundação (TDD)
- [ ] `config.go`: Estrutura de configuração e DSN
  - [ ] Testes: `config_test/config_test.go`
- [ ] `database.go`: Estrutura core e conexão
  - [ ] Testes: `database_test/database_test.go`
- [ ] `helpers.go`: Funções auxiliares básicas
  - [ ] Testes integrados nos testes de cada componente

### Fase 2: Operações Básicas (TDD)
- [ ] `exec.go`: Execução e prepared statements
  - [ ] Testes: `exec_test/exec_test.go`
- [ ] `query.go`: Operações de leitura
  - [ ] Testes: `query_test/query_test.go`

### Fase 3: CRUD (TDD)
- [ ] `crud.go`: Insert, Update, Delete
  - [ ] Testes: `crud_test/crud_test.go`

### Fase 4: Pool (TDD)
- [ ] `pool.go`: Gerenciamento de pool
  - [ ] Testes: `pool_test/pool_test.go`

### Fase 5: Recursos Avançados
- [ ] Transações
- [ ] Batch operations
- [ ] Query builder
- [ ] Migrations helper

### Fase 6: Observabilidade
- [ ] Métricas de performance
- [ ] Logging estruturado
- [ ] Tracing distribuído
- [ ] Health checks

## Workflow TDD Recomendado

### Exemplo: Implementando `config.go`

1. **Criar estrutura de teste**
   ```bash
   mkdir config_test
   touch config_test/config_test.go
   ```

2. **Escrever primeiro teste** (RED)
   ```go
   func TestConfig_GetDSN_MySQL_WithValidConfig_ShouldReturnValidDSN(t *testing.T) {
       // Arrange
       cfg := &Config{...}

       // Act
       dsn, err := cfg.GetDSN()

       // Assert
       if err != nil { t.Errorf("expected no error, got %v", err) }
       expected := "user:pass@tcp(localhost:3306)/dbname"
       if dsn != expected { t.Errorf("expected %s, got %s", expected, dsn) }
   }
   ```

3. **Executar teste** (deve falhar)
   ```bash
   go test ./config_test/
   ```

4. **Implementar código mínimo** (GREEN)
   ```go
   // config.go
   func (c *Config) GetDSN() (string, error) {
       return "user:pass@tcp(localhost:3306)/dbname", nil
   }
   ```

5. **Executar teste** (deve passar)
   ```bash
   go test ./config_test/
   ```

6. **Refatorar** (REFACTOR)
   - Melhorar implementação
   - Manter testes passando

7. **Repetir** para próxima funcionalidade

## Uso Básico

```go
package main

import (
    "log"
    "go-database"
)

func main() {
    // Criar configuração
    cfg := &database.Config{
        Host:     "localhost",
        Port:     3306,
        User:     "root",
        Password: "password",
        DBName:   "mydb",
        Engine:   database.ENGINE_MYSQL,
    }

    // Criar conexão
    db, err := database.NewDatabase(cfg)
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    // Executar query
    err = db.Exec("INSERT INTO users (name, email) VALUES (?, ?)", "John", "john@example.com")
    if err != nil {
        log.Fatal(err)
    }

    // Buscar registro
    record, err := db.GetRecord("SELECT * FROM users WHERE id = ?", 1)
    if err != nil {
        log.Fatal(err)
    }

    // Usar pool
    pool := database.NewPool()
    pool.AddConnection("main", db)

    conn := pool.GetConnection("main")
    // usar conn...
}
```

## Comandos Úteis

```bash
# Executar todos os testes
go test ./...

# Executar testes de um componente específico
go test ./config_test/
go test ./database_test/

# Cobertura de testes
go test -cover ./...

# Cobertura detalhada
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Executar testes com race detector
go test -race ./...

# Executar testes em modo verbose
go test -v ./...

# Executar um teste específico
go test -v ./config_test/ -run TestConfig_GetDSN
```

## Regras de Contribuição

### ANTES de escrever qualquer código:

1. Crie o diretório de teste correspondente
2. Escreva o teste que falha
3. Execute e confirme que falha
4. Só então implemente o código

### NUNCA:

- Escrever código sem teste correspondente
- Commitar código com testes falhando
- Pular a etapa de refatoração
- Diminuir a cobertura de testes

### SEMPRE:

- Seguir o ciclo RED-GREEN-REFACTOR
- Manter cobertura > 80%
- Executar `go fmt` antes de commitar
- Executar todos os testes antes de commitar
- Escrever mensagens de commit descritivas seguindo padrão:
  - `test: adiciona testes para Config.GetDSN`
  - `feat: implementa Config.GetDSN para MySQL`
  - `refactor: melhora parsing de DSN`
  - `fix: corrige timeout em queries longas`

## Referências

### Documentação Go
- [database/sql](https://pkg.go.dev/database/sql)
- [testing](https://pkg.go.dev/testing)
- [context](https://pkg.go.dev/context)

### Test-Driven Development
- [Test-Driven Development by Example - Kent Beck](https://www.amazon.com/Test-Driven-Development-Kent-Beck/dp/0321146530)
- [Growing Object-Oriented Software, Guided by Tests](https://www.amazon.com/Growing-Object-Oriented-Software-Guided-Tests/dp/0321503627)

### Go Testing
- [Learn Go with Tests](https://quii.gitbook.io/learn-go-with-tests/)
- [Advanced Testing in Go](https://www.youtube.com/watch?v=8hQG7QlcLBk)

### Database Patterns
- [Go database/sql tutorial](http://go-database-sql.org/)
- [Organizing Database Access in Go](https://www.alexedwards.net/blog/organising-database-access)
