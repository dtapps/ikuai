package sqlc_log

import (
	"database/sql"
	"fmt"

	"ikuai/internal/sqlc_log/mysql"
	"ikuai/internal/sqlc_log/postgresql"
	"ikuai/internal/sqlc_log/sqlite"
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
	dbType DBType
	db     *sql.DB
	// 各个数据库的查询器
	sqliteQuerier *sqlite.Queries
	mysqlQuerier  *mysql.Queries
	pgQuerier     *postgresql.Queries
}

// NewStore 创建存储
func NewStore(dbType DBType, db *sql.DB) (*Store, error) {
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping %s failed: %w", dbType, err)
	}

	store := &Store{
		dbType: dbType,
		db:     db,
	}

	switch dbType {
	case DBTypeSQLite:
		store.sqliteQuerier = sqlite.New(db)
	case DBTypeMySQL:
		store.mysqlQuerier = mysql.New(db)
	case DBTypePostgreSQL:
		store.pgQuerier = postgresql.New(db)
	default:
		return nil, fmt.Errorf("unsupported db type: %s", dbType)
	}

	return store, nil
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

// SQLite 获取 SQLite 查询器（仅在 SQLite 模式下可用）
func (s *Store) SQLite() *sqlite.Queries {
	if s.dbType != DBTypeSQLite {
		panic("SQLite querier not available for db type: " + s.dbType)
	}
	return s.sqliteQuerier
}

// MySQL 获取 MySQL 查询器（仅在 MySQL 模式下可用）
func (s *Store) MySQL() *mysql.Queries {
	if s.dbType != DBTypeMySQL {
		panic("MySQL querier not available for db type: " + s.dbType)
	}
	return s.mysqlQuerier
}

// PostgreSQL 获取 PostgreSQL 查询器（仅在 PostgreSQL 模式下可用）
func (s *Store) PostgreSQL() *postgresql.Queries {
	if s.dbType != DBTypePostgreSQL {
		panic("PostgreSQL querier not available for db type: " + s.dbType)
	}
	return s.pgQuerier
}
