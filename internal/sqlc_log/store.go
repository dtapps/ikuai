package sqlc_log

import (
	"database/sql"
	"fmt"

	"ikuai/internal/sqlc_log/generated"
	"ikuai/internal/sqlc_log/sqlite"
)

// Store 统一的数据存储接口
type Store struct {
	db        *sql.DB
	Queries   *sqlite.Queries
	Generated *generated.Queries
}

// NewStore 创建存储
func NewStore(db *sql.DB) (*Store, error) {
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping db failed: %w", err)
	}

	return &Store{
		db:        db,
		Queries:   sqlite.New(db),
		Generated: generated.New(db),
	}, nil
}

// DB 获取底层数据库连接
func (s *Store) DB() *sql.DB {
	return s.db
}

// Close 关闭数据库连接
func (s *Store) Close() error {
	return s.db.Close()
}
