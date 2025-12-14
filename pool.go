package database

import "errors"

// Pool gerencia múltiplas conexões de banco de dados
type Pool struct {
	connections map[string]*Database
}

// NewPool cria uma nova instância de Pool
func NewPool() *Pool {
	return &Pool{
		connections: make(map[string]*Database),
	}
}

// GetConnection retorna uma conexão do pool pelo nome
func (p *Pool) GetConnection(name string) *Database {
	if conn, ok := p.connections[name]; ok {
		return conn
	}
	return nil
}

// AddConnection adiciona uma nova conexão ao pool
func (p *Pool) AddConnection(name string, conn *Database) error {
	if _, ok := p.connections[name]; ok {
		return errors.New("connection already exists")
	}
	p.connections[name] = conn
	return nil
}

// RemoveConnection remove uma conexão do pool e a fecha
func (p *Pool) RemoveConnection(name string) error {
	conn, ok := p.connections[name]
	if !ok {
		return errors.New("connection not found")
	}

	if conn != nil {
		conn.Close()
	}

	delete(p.connections, name)
	return nil
}

// IsConnected verifica se uma conexão está ativa
func (p *Pool) IsConnected(name string) bool {
	conn, ok := p.connections[name]
	if !ok {
		return false
	}
	if conn == nil {
		return false
	}
	return conn.IsConnected()
}
