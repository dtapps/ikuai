package initialize

import (
	"context"
	"database/sql"
	"encoding/json"
	"ikuai/internal/core"
	"ikuai/internal/global"
	"ikuai/internal/handlers"
	"ikuai/internal/helper/sys_env"
	"ikuai/internal/sqlc_log"
	"ikuai/internal/sqlc_log/sqlite"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"go.dtapp.net/library/contrib/http_log"
)

// 实现 LogSaver 接口
type SqlcHttpLogSaver struct {
	logger *slog.Logger
	db     *sqlc_log.Store
}

func (s *SqlcHttpLogSaver) HandleLog(ctx context.Context, data *http_log.LogData) error {
	if !sys_env.GvaEnv.ENABLE_LOG {
		return nil
	}
	s.logger.DebugContext(ctx, "[接口方式]准备保存日志",
		slog.String("Hostname", data.Hostname),
		slog.String("Method", data.Method),
		slog.String("URL", data.URL),
	)
	if s.db == nil || data == nil {
		return nil
	}

	// 转换 headers 为 json
	reqHeaders, _ := json.Marshal(data.RequestHeaders)
	respHeaders, _ := json.Marshal(data.ResponseHeaders)

	go func(asyncCtx context.Context, asyncDb *sqlc_log.Store, syncData *http_log.LogData) {
		_, err := asyncDb.Queries.CreateHttpLog(asyncCtx, sqlite.CreateHttpLogParams{
			Hostname:        sql.NullString{String: syncData.Hostname, Valid: syncData.Hostname != ""},
			Method:          sql.NullString{String: syncData.Method, Valid: syncData.Method != ""},
			Url:             sql.NullString{String: syncData.URL, Valid: syncData.URL != ""},
			RequestHeaders:  reqHeaders,
			RequestBody:     syncData.RequestBody,
			StatusCode:      sql.NullInt64{Int64: int64(syncData.StatusCode), Valid: syncData.StatusCode != 0},
			ResponseHeaders: respHeaders,
			ResponseBody:    syncData.ResponseBody,
			ElapseTime:      sql.NullInt64{Int64: syncData.ElapseTime, Valid: true},
			IsError:         sql.NullBool{Bool: syncData.IsError, Valid: true},
			CreatedAt:       time.Now(),
			GoVersion:       sql.NullString{String: syncData.GoVersion, Valid: syncData.GoVersion != ""},
			PluginVersion:   sql.NullString{String: syncData.PluginVersion, Valid: syncData.PluginVersion != ""},
		})
		if err != nil {
			s.logger.ErrorContext(asyncCtx, "[接口方式]保存日志失败",
				slog.Any("err", err),
			)
		}
	}(context.WithoutCancel(ctx), s.db, data)

	return nil
}

var sqlcHttpLogMutex sync.Once

// InitSqlcHttpLog 初始化 sqlc http 日志
func InitSqlcHttpLog(logger *slog.Logger) {

	sqlcHttpLogMutex.Do(func() {
		originalTransport := http.DefaultTransport

		// 定义回调函数
		callbackFunc := func(ctx context.Context, data *http_log.LogData) error {
			if !sys_env.GvaEnv.ENABLE_LOG {
				return nil
			}
			logger.DebugContext(ctx, "[回调方式]准备保存日志",
				slog.String("Hostname", data.Hostname),
				slog.String("Method", data.Method),
				slog.String("URL", data.URL),
			)
			if global.GvaSqlcLogStore == nil || data == nil {
				return nil
			}

			// 转换 headers 为 json
			reqHeaders, _ := json.Marshal(data.RequestHeaders)
			respHeaders, _ := json.Marshal(data.ResponseHeaders)

			go func(asyncCtx context.Context, asyncDb *sqlc_log.Store, syncData *http_log.LogData) {
				_, err := asyncDb.Queries.CreateHttpLog(asyncCtx, sqlite.CreateHttpLogParams{
					Hostname:        sql.NullString{String: syncData.Hostname, Valid: syncData.Hostname != ""},
					Method:          sql.NullString{String: syncData.Method, Valid: syncData.Method != ""},
					Url:             sql.NullString{String: syncData.URL, Valid: syncData.URL != ""},
					RequestHeaders:  reqHeaders,
					RequestBody:     syncData.RequestBody,
					StatusCode:      sql.NullInt64{Int64: int64(syncData.StatusCode), Valid: syncData.StatusCode != 0},
					ResponseHeaders: respHeaders,
					ResponseBody:    syncData.ResponseBody,
					ElapseTime:      sql.NullInt64{Int64: syncData.ElapseTime, Valid: true},
					IsError:         sql.NullBool{Bool: syncData.IsError, Valid: true},
					CreatedAt:       time.Now(),
					GoVersion:       sql.NullString{String: syncData.GoVersion, Valid: syncData.GoVersion != ""},
					PluginVersion:   sql.NullString{String: syncData.PluginVersion, Valid: syncData.PluginVersion != ""},
				})
				if err != nil {
					logger.ErrorContext(asyncCtx, "[回调方式]保存日志失败",
						slog.Any("err", err),
					)
				}
			}(context.WithoutCancel(ctx), global.GvaSqlcLogStore, data)

			return nil
		}

		// 创建 LogSaver 实现
		saver := &SqlcHttpLogSaver{
			logger: logger,
		}
		if global.GvaSqlcLogStore != nil {
			saver.db = global.GvaSqlcLogStore
		}

		// 初始化 Logger，传入回调和接口（回调优先）
		global.GvaHttpLog = http_log.NewLoggingRoundTripper(originalTransport, saver, callbackFunc)

		// 设置全局默认的 Transport
		http.DefaultTransport = global.GvaHttpLog

		// 设置全局 DefaultClient
		http.DefaultClient = &http.Client{
			Transport: global.GvaHttpLog,
		}

		// 注入
		core.InjectHttpTransport(global.GvaHttpLog)
		handlers.InjectHttpTransport(global.GvaHttpLog)
	})
}
