package sqlc_log

import (
	"context"
	"database/sql"
	"fmt"
)

// DBType 数据库类型
type DBType string

const (
	DBTypeSQLite     DBType = "sqlite"
	DBTypeMySQL      DBType = "mysql"
	DBTypePostgreSQL DBType = "postgresql"
)

// Store 统一的数据存储接口
type Store struct {
	querier Querier
	dbType  DBType
	db      *sql.DB
}

// NewStore 创建存储（通用，使用 database/sql）
func NewStore(dbType DBType, db *sql.DB) (*Store, error) {
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping %s failed: %w", dbType, err)
	}
	return &Store{
		querier: New(db),
		dbType:  dbType,
		db:      db,
	}, nil
}

// Querier 获取查询接口
func (s *Store) Querier() Querier {
	return s.querier
}

// DBType 获取数据库类型
func (s *Store) DBType() DBType {
	return s.dbType
}

// DB 获取底层数据库连接
func (s *Store) DB() *sql.DB {
	return s.db
}

// Close 关闭数据库连接
func (s *Store) Close() error {
	return s.db.Close()
}

// BeginTx 开始事务
func (s *Store) BeginTx(ctx context.Context) (*Tx, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	return &Tx{tx: tx, queries: New(tx)}, nil
}

// Tx 事务包装器
type Tx struct {
	tx      *sql.Tx
	queries *Queries
}

// Querier 获取事务中的查询接口
func (t *Tx) Querier() Querier {
	return t.queries
}

// Commit 提交事务
func (t *Tx) Commit() error {
	return t.tx.Commit()
}

// Rollback 回滚事务
func (t *Tx) Rollback() error {
	return t.tx.Rollback()
}
