package initialize

import (
	"cmp"
	"context"
	"database/sql"
	"ikuai/internal/core"
	"ikuai/internal/ent"
	_ "ikuai/internal/ent/runtime"
	"ikuai/internal/ent_log"
	_ "ikuai/internal/ent_log/runtime"
	"ikuai/internal/global"
	"ikuai/internal/handlers"
	"ikuai/internal/helper/ent_slog"
	"ikuai/internal/helper/sys_env"
	"log/slog"
	"os"
	"sync"

	"entgo.io/ent/dialect"
	entSql "entgo.io/ent/dialect/sql"
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
	_ "github.com/mattn/go-sqlite3"
	"modernc.org/sqlite"
)

func init() {
	sql.Register(dialect.SQLite, &sqlite.Driver{})
}

var entMutex sync.Once

// getEntDriver 根据数据库类型创建对应的驱动
func getEntDriver(dbType, dsn string) (*entSql.Driver, error) {
	switch dbType {
	case "postgres", "postgresql":
		sqlDB, err := sql.Open("postgres", dsn)
		if err != nil {
			return nil, err
		}
		sqlDB.SetMaxOpenConns(25)
		sqlDB.SetMaxIdleConns(5)
		return entSql.OpenDB(dialect.Postgres, sqlDB), nil
	case "mysql":
		sqlDB, err := sql.Open("mysql", dsn)
		if err != nil {
			return nil, err
		}
		sqlDB.SetMaxOpenConns(25)
		sqlDB.SetMaxIdleConns(5)
		return entSql.OpenDB(dialect.MySQL, sqlDB), nil
	case "sqlite":
		// 确保数据目录存在
		dataDir := "data"
		if err := os.MkdirAll(dataDir, 0750); err != nil {
			return nil, err
		}
		sqlDB, err := sql.Open("sqlite", dsn)
		if err != nil {
			return nil, err
		}
		sqlDB.SetMaxOpenConns(1)
		sqlDB.SetMaxIdleConns(1)
		return entSql.OpenDB(dialect.SQLite, sqlDB), nil
	default:
		return nil, nil
	}
}

// getEntDialect 根据数据库类型返回方言名称
func getEntDialect(dbType string) string {
	switch dbType {
	case "postgres", "postgresql":
		return dialect.Postgres
	case "mysql":
		return dialect.MySQL
	default:
		return dialect.SQLite
	}
}

// InitEntDb 初始化 业务数据库
func InitEntDb(ctx context.Context, logger *slog.Logger) {

	entMutex.Do(func() {

		logger.InfoContext(ctx, "Ent 服务正在启动")

		// 从环境变量获取数据库类型和 DSN，默认使用 SQLite
		dbType := cmp.Or(os.Getenv("DB_TYPE"), "sqlite")
		dsn := cmp.Or(os.Getenv("DB_DSN"), "file:data/ent.db?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout=5000")

		logger.InfoContext(ctx, "数据库配置",
			slog.String("type", dbType),
			slog.String("dsn", dsn),
		)

		var err error

		// 创建驱动
		driver, err := getEntDriver(dbType, dsn)
		if err != nil {
			logger.ErrorContext(ctx, "[初始化 业务数据库] 打开数据库失败",
				slog.Any("err", err),
			)
			panic(err)
		}

		// 让 Ent 使用这个 DB
		opts := make([]ent.Option, 0, 4)
		opts = append(
			opts,
			ent.Driver(driver),
		)
		opts = append(
			opts,
			ent.Log(ent_slog.NewSlogLogger(logger, "ent").Log),
		)
		if sys_env.GvaEnv.DEBUG {
			opts = append(
				opts,
				ent.Debug(),
			)
		}
		global.GvaEntDb = ent.NewClient(opts...)

		// 错误日志
		global.GvaEntDb.Use(func(next ent.Mutator) ent.Mutator {
			return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
				v, err := next.Mutate(ctx, m)
				if err != nil {
					logger.Error("ent mutation error",
						"type", m.Type(),
						"op", m.Op(),
						"err", err,
					)
				}
				return v, err
			})
		})

		// 自动迁移
		err = global.GvaEntDb.Schema.Create(ctx)
		if err != nil {
			logger.ErrorContext(ctx, "[初始化 业务数据库] 自动迁移失败",
				slog.Any("err", err),
			)
			panic(err)
		}

		// 注入
		core.InjectDb(global.GvaEntDb)
		handlers.InjectDb(global.GvaEntDb)

		logger.InfoContext(ctx, "Ent 服务启动成功")

	})
}

// CloseEntDb 关闭 业务数据库
func CloseEntDb(ctx context.Context, logger *slog.Logger) {
	if global.GvaEntDb != nil {
		if err := global.GvaEntDb.Close(); err != nil {
			logger.ErrorContext(ctx, "[关闭 业务数据库] 关闭错误",
				slog.Any("err", err),
			)
			panic(err)
		}
	}
}

var entLogMutex sync.Once

// getEntLogDriver 根据数据库类型创建日志数据库对应的驱动
func getEntLogDriver(dbType, dsn string) (*entSql.Driver, error) {
	switch dbType {
	case "postgres", "postgresql":
		sqlDB, err := sql.Open("postgres", dsn)
		if err != nil {
			return nil, err
		}
		sqlDB.SetMaxOpenConns(25)
		sqlDB.SetMaxIdleConns(5)
		return entSql.OpenDB(dialect.Postgres, sqlDB), nil
	case "mysql":
		sqlDB, err := sql.Open("mysql", dsn)
		if err != nil {
			return nil, err
		}
		sqlDB.SetMaxOpenConns(25)
		sqlDB.SetMaxIdleConns(5)
		return entSql.OpenDB(dialect.MySQL, sqlDB), nil
	case "sqlite":
		// 确保数据目录存在
		dataDir := "data"
		if err := os.MkdirAll(dataDir, 0750); err != nil {
			return nil, err
		}
		sqlDB, err := sql.Open("sqlite", dsn)
		if err != nil {
			return nil, err
		}
		sqlDB.SetMaxOpenConns(1)
		sqlDB.SetMaxIdleConns(1)
		return entSql.OpenDB(dialect.SQLite, sqlDB), nil
	default:
		return nil, nil
	}
}

// InitEntLogDb 初始化 日志数据库
func InitEntLogDb(ctx context.Context) {

	entLogMutex.Do(func() {

		// 从环境变量获取日志数据库类型和 DSN，默认使用 SQLite
		dbType := cmp.Or(os.Getenv("LOG_DB_TYPE"), "sqlite")
		dsn := cmp.Or(os.Getenv("LOG_DB_DSN"), "file:data/ent_log.db?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout=5000")

		var err error

		// 创建驱动
		driver, err := getEntLogDriver(dbType, dsn)
		if err != nil {
			panic(err)
		}

		// 让 Ent 使用这个 DB
		opts := make([]ent_log.Option, 0, 4)
		opts = append(
			opts,
			ent_log.Driver(driver),
		)
		global.GvaEntLogDb = ent_log.NewClient(opts...)

		// 自动迁移
		err = global.GvaEntLogDb.Schema.Create(ctx)
		if err != nil {
			panic(err)
		}

		// 注入
		core.InjectLogDb(global.GvaEntLogDb)
		handlers.InjectLogDb(global.GvaEntLogDb)

	})
}

// CloseEntLogDb 关闭 日志数据库
func CloseEntLogDb(ctx context.Context) {
	if global.GvaEntLogDb != nil {
		if err := global.GvaEntLogDb.Close(); err != nil {
			panic(err)
		}
	}
}

// 迁移旧数据
// func MigrateOldData(ctx context.Context, logger *slog.Logger) {

// 	allDnsDnsCache := global.GvaEntDb.DnsDnsCache.Query().
// 		Select(
// 			dnsdnscache.FieldID,
// 			dnsdnscache.FieldHitAPIValue,
// 			dnsdnscache.FieldLastHit,
// 			dnsdnscache.FieldMissAPIValue,
// 			dnsdnscache.FieldLastMiss,
// 			dnsdnscache.FieldRequestAPIValue,
// 			dnsdnscache.FieldLastRequest,
// 		).
// 		AllX(ctx)
// 	for _, dnsDnsCache := range allDnsDnsCache {
// 		logger.InfoContext(ctx, "[迁移旧数据] 迁移 DnsDnsCache",
// 			slog.Any("dnsDnsCache", dnsDnsCache),
// 		)
// 		isUpdate := false
// 		update := global.GvaEntDb.DnsDnsCache.UpdateOne(dnsDnsCache)
// 		if dnsDnsCache.HitAPIValue == 0 && dnsDnsCache.LastHit != 0 {
// 			update.SetHitAPIValue(dnsDnsCache.LastHit)
// 			isUpdate = true
// 		}
// 		if dnsDnsCache.MissAPIValue == 0 && dnsDnsCache.LastMiss != 0 {
// 			update.SetMissAPIValue(dnsDnsCache.LastMiss)
// 			isUpdate = true
// 		}
// 		if dnsDnsCache.RequestAPIValue == 0 && dnsDnsCache.LastRequest != 0 {
// 			update.SetRequestAPIValue(dnsDnsCache.LastRequest)
// 			isUpdate = true
// 		}
// 		if isUpdate {
// 			update.ExecX(ctx)
// 			logger.InfoContext(ctx, "[迁移旧数据] 迁移 DnsDnsCache 成功",
// 				slog.Any("dnsDnsCache", dnsDnsCache),
// 			)
// 		}
// 	}

// 	allDnsDnsCacheTotal := global.GvaEntDb.DnsDnsCacheTotal.Query().
// 		Select(
// 			dnsdnscachetotal.FieldID,
// 			dnsdnscachetotal.FieldHitAPIValue,
// 			dnsdnscachetotal.FieldLastHit,
// 			dnsdnscachetotal.FieldMissAPIValue,
// 			dnsdnscachetotal.FieldLastMiss,
// 			dnsdnscachetotal.FieldRequestAPIValue,
// 			dnsdnscachetotal.FieldLastRequest,
// 		).
// 		AllX(ctx)
// 	for _, dnsDnsCacheTotal := range allDnsDnsCacheTotal {
// 		logger.InfoContext(ctx, "[迁移旧数据] 迁移 DnsDnsCacheTotal",
// 			slog.Any("dnsDnsCacheTotal", dnsDnsCacheTotal),
// 		)
// 		isUpdate := false
// 		update := global.GvaEntDb.DnsDnsCacheTotal.UpdateOne(dnsDnsCacheTotal)
// 		if dnsDnsCacheTotal.HitAPIValue == 0 && dnsDnsCacheTotal.LastHit != 0 {
// 			update.SetHitAPIValue(dnsDnsCacheTotal.LastHit)
// 			isUpdate = true
// 		}
// 		if dnsDnsCacheTotal.MissAPIValue == 0 && dnsDnsCacheTotal.LastMiss != 0 {
// 			update.SetMissAPIValue(dnsDnsCacheTotal.LastMiss)
// 			isUpdate = true
// 		}
// 		if dnsDnsCacheTotal.RequestAPIValue == 0 && dnsDnsCacheTotal.LastRequest != 0 {
// 			update.SetRequestAPIValue(dnsDnsCacheTotal.LastRequest)
// 			isUpdate = true
// 		}
// 		if isUpdate {
// 			update.ExecX(ctx)
// 			logger.InfoContext(ctx, "[迁移旧数据] 迁移 DnsDnsCacheTotal 成功",
// 				slog.Any("dnsDnsCacheTotal", dnsDnsCacheTotal),
// 			)
// 		}
// 	}

// 	allHomepageWanStat := global.GvaEntDb.HomepageWanStat.Query().
// 		Select(
// 			homepagewanstat.FieldID,
// 			homepagewanstat.FieldTotalAPIValue,
// 			homepagewanstat.FieldLastRawTotal,
// 		).
// 		AllX(ctx)
// 	for _, homepageWanStat := range allHomepageWanStat {
// 		logger.InfoContext(ctx, "[迁移旧数据] 迁移 HomepageWanStat",
// 			slog.Any("homepageWanStat", homepageWanStat),
// 		)
// 		isUpdate := false
// 		update := global.GvaEntDb.HomepageWanStat.UpdateOne(homepageWanStat)
// 		if homepageWanStat.TotalAPIValue == 0 && homepageWanStat.LastRawTotal != 0 {
// 			update.SetTotalAPIValue(homepageWanStat.LastRawTotal)
// 			isUpdate = true
// 		}
// 		if isUpdate {
// 			update.ExecX(ctx)
// 			logger.InfoContext(ctx, "[迁移旧数据] 迁移 HomepageWanStat 成功",
// 				slog.Any("homepageWanStat", homepageWanStat),
// 			)
// 		}
// 	}

// 	allIpv6Stream := global.GvaEntDb.Ipv6Stream.Query().
// 		Select(
// 			ipv6stream.FieldID,
// 			ipv6stream.FieldTotalUploadAPIValue,
// 			ipv6stream.FieldLastRawUpload,
// 			ipv6stream.FieldTotalDownloadAPIValue,
// 			ipv6stream.FieldLastRawDownload,
// 		).
// 		AllX(ctx)
// 	for _, ipv6Stream := range allIpv6Stream {
// 		logger.InfoContext(ctx, "[迁移旧数据] 迁移 Ipv6Stream",
// 			slog.Any("ipv6Stream", ipv6Stream),
// 		)
// 		isUpdate := false
// 		update := global.GvaEntDb.Ipv6Stream.UpdateOne(ipv6Stream)
// 		if ipv6Stream.TotalUploadAPIValue == 0 && ipv6Stream.LastRawUpload != 0 {
// 			update.SetTotalUploadAPIValue(ipv6Stream.LastRawUpload)
// 			isUpdate = true
// 		}
// 		if ipv6Stream.TotalDownloadAPIValue == 0 && ipv6Stream.LastRawDownload != 0 {
// 			update.SetTotalDownloadAPIValue(ipv6Stream.LastRawDownload)
// 			isUpdate = true
// 		}
// 		if isUpdate {
// 			update.ExecX(ctx)
// 			logger.InfoContext(ctx, "[迁移旧数据] 迁移 Ipv6Stream 成功",
// 				slog.Any("ipv6Stream", ipv6Stream),
// 			)
// 		}
// 	}

// 	allMonitorAppFlowProto3List := global.GvaEntDb.MonitorAppFlowProto3List.Query().
// 		Select(
// 			monitorappflowproto3list.FieldID,
// 			monitorappflowproto3list.FieldTotalUpAPIValue,
// 			monitorappflowproto3list.FieldLastRawUp,
// 			monitorappflowproto3list.FieldTotalDownAPIValue,
// 			monitorappflowproto3list.FieldLastRawDown,
// 			monitorappflowproto3list.FieldTotalAPIValue,
// 			monitorappflowproto3list.FieldLastRawTotal,
// 		).
// 		AllX(ctx)
// 	for _, monitorAppFlowProto3List := range allMonitorAppFlowProto3List {
// 		logger.InfoContext(ctx, "[迁移旧数据] 迁移 MonitorAppFlowProto3List",
// 			slog.Any("monitorAppFlowProto3List", monitorAppFlowProto3List),
// 		)
// 		isUpdate := false
// 		update := global.GvaEntDb.MonitorAppFlowProto3List.UpdateOne(monitorAppFlowProto3List)
// 		if monitorAppFlowProto3List.TotalUpAPIValue == 0 && monitorAppFlowProto3List.LastRawUp != 0 {
// 			update.SetTotalUpAPIValue(monitorAppFlowProto3List.LastRawUp)
// 			isUpdate = true
// 		}
// 		if monitorAppFlowProto3List.TotalDownAPIValue == 0 && monitorAppFlowProto3List.LastRawDown != 0 {
// 			update.SetTotalDownAPIValue(monitorAppFlowProto3List.LastRawDown)
// 			isUpdate = true
// 		}
// 		if monitorAppFlowProto3List.TotalAPIValue == 0 && monitorAppFlowProto3List.LastRawTotal != 0 {
// 			update.SetTotalAPIValue(monitorAppFlowProto3List.LastRawTotal)
// 			isUpdate = true
// 		}
// 		if isUpdate {
// 			update.ExecX(ctx)
// 			logger.InfoContext(ctx, "[迁移旧数据] 迁移 MonitorAppFlowProto3List 成功",
// 				slog.Any("monitorAppFlowProto3List", monitorAppFlowProto3List),
// 			)
// 		}
// 	}

// 	allMonitorIfaceIfaceStream := global.GvaEntDb.MonitorIfaceIfaceStream.Query().
// 		Select(
// 			monitorifaceifacestream.FieldID,
// 			monitorifaceifacestream.FieldTotalUpAPIValue,
// 			monitorifaceifacestream.FieldLastRawUp,
// 			monitorifaceifacestream.FieldTotalDownAPIValue,
// 			monitorifaceifacestream.FieldLastRawDown,
// 		).
// 		AllX(ctx)
// 	for _, monitorIfaceIfaceStream := range allMonitorIfaceIfaceStream {
// 		logger.InfoContext(ctx, "[迁移旧数据] 迁移 MonitorIfaceIfaceStream",
// 			slog.Any("monitorIfaceIfaceStream", monitorIfaceIfaceStream),
// 		)
// 		isUpdate := false
// 		update := global.GvaEntDb.MonitorIfaceIfaceStream.UpdateOne(monitorIfaceIfaceStream)
// 		if monitorIfaceIfaceStream.TotalUpAPIValue == 0 && monitorIfaceIfaceStream.LastRawUp != 0 {
// 			update.SetTotalUpAPIValue(monitorIfaceIfaceStream.LastRawUp)
// 			isUpdate = true
// 		}
// 		if monitorIfaceIfaceStream.TotalDownAPIValue == 0 && monitorIfaceIfaceStream.LastRawDown != 0 {
// 			update.SetTotalDownAPIValue(monitorIfaceIfaceStream.LastRawDown)
// 			isUpdate = true
// 		}
// 		if isUpdate {
// 			update.ExecX(ctx)
// 			logger.InfoContext(ctx, "[迁移旧数据] 迁移 MonitorIfaceIfaceStream 成功",
// 				slog.Any("monitorIfaceIfaceStream", monitorIfaceIfaceStream),
// 			)
// 		}
// 	}

// 	allMonitorSystemConnNum := global.GvaEntDb.MonitorSystemConnNum.Query().
// 		Select(
// 			monitorsystemconnnum.FieldID,
// 			monitorsystemconnnum.FieldDate,
// 			monitorsystemconnnum.FieldSyncAt,
// 		).
// 		AllX(ctx)
// 	for _, monitorSystemConnNum := range allMonitorSystemConnNum {
// 		logger.InfoContext(ctx, "[迁移旧数据] 迁移 MonitorSystemConnNum",
// 			slog.Any("monitorSystemConnNum", monitorSystemConnNum),
// 		)
// 		isUpdate := false
// 		update := global.GvaEntDb.MonitorSystemConnNum.UpdateOne(monitorSystemConnNum)
// 		if monitorSystemConnNum.Date.IsZero() && !monitorSystemConnNum.SyncAt.IsZero() {
// 			update.SetDate(monitorSystemConnNum.SyncAt)
// 			isUpdate = true
// 		}
// 		if isUpdate {
// 			update.ExecX(ctx)
// 			logger.InfoContext(ctx, "[迁移旧数据] 迁移 MonitorSystemConnNum 成功",
// 				slog.Any("monitorSystemConnNum", monitorSystemConnNum),
// 			)
// 		}
// 	}

// 	allMonitorSystemOnTerminal := global.GvaEntDb.MonitorSystemOnTerminal.Query().
// 		Select(
// 			monitorsystemonterminal.FieldID,
// 			monitorsystemonterminal.FieldDate,
// 			monitorsystemonterminal.FieldSyncAt,
// 		).
// 		AllX(ctx)
// 	for _, monitorSystemOnTerminal := range allMonitorSystemOnTerminal {
// 		logger.InfoContext(ctx, "[迁移旧数据] 迁移 MonitorSystemOnTerminal",
// 			slog.Any("monitorSystemOnTerminal", monitorSystemOnTerminal),
// 		)
// 		isUpdate := false
// 		update := global.GvaEntDb.MonitorSystemOnTerminal.UpdateOne(monitorSystemOnTerminal)
// 		if monitorSystemOnTerminal.Date.IsZero() && !monitorSystemOnTerminal.SyncAt.IsZero() {
// 			update.SetDate(monitorSystemOnTerminal.SyncAt)
// 			isUpdate = true
// 		}
// 		if isUpdate {
// 			update.ExecX(ctx)
// 			logger.InfoContext(ctx, "[迁移旧数据] 迁移 MonitorSystemOnTerminal 成功",
// 				slog.Any("monitorSystemOnTerminal", monitorSystemOnTerminal),
// 			)
// 		}
// 	}

// 	allSmartDnsClientTop := global.GvaEntDb.SmartDnsClientTop.Query().
// 		Select(
// 			smartdnsclienttop.FieldID,
// 			smartdnsclienttop.FieldQueryCountAPIValue,
// 			smartdnsclienttop.FieldLastQueryCount,
// 		).
// 		AllX(ctx)
// 	for _, smartDnsClientTop := range allSmartDnsClientTop {
// 		logger.InfoContext(ctx, "[迁移旧数据] 迁移 SmartDnsClientTop",
// 			slog.Any("smartDnsClientTop", smartDnsClientTop),
// 		)
// 		isUpdate := false
// 		update := global.GvaEntDb.SmartDnsClientTop.UpdateOne(smartDnsClientTop)
// 		if smartDnsClientTop.QueryCountAPIValue == 0 && smartDnsClientTop.LastQueryCount != 0 {
// 			update.SetQueryCountAPIValue(smartDnsClientTop.LastQueryCount)
// 			isUpdate = true
// 		}
// 		if isUpdate {
// 			update.ExecX(ctx)
// 			logger.InfoContext(ctx, "[迁移旧数据] 迁移 SmartDnsClientTop 成功",
// 				slog.Any("smartDnsClientTop", smartDnsClientTop),
// 			)
// 		}
// 	}

// 	allSmartDnsDnsQuery := global.GvaEntDb.SmartDnsDnsQuery.Query().
// 		Select(
// 			smartdnsdnsquery.FieldID,
// 			smartdnsdnsquery.FieldQueryCountAPIValue,
// 			smartdnsdnsquery.FieldLastQueryCount,
// 			smartdnsdnsquery.FieldQueryCountDailyDelta,
// 			smartdnsdnsquery.FieldDailyGrowth,
// 		).
// 		AllX(ctx)
// 	for _, smartDnsDnsQuery := range allSmartDnsDnsQuery {
// 		logger.InfoContext(ctx, "[迁移旧数据] 迁移 SmartDnsDnsQuery",
// 			slog.Any("smartDnsDnsQuery", smartDnsDnsQuery),
// 		)
// 		isUpdate := false
// 		update := global.GvaEntDb.SmartDnsDnsQuery.UpdateOne(smartDnsDnsQuery)
// 		if smartDnsDnsQuery.QueryCountAPIValue == 0 && smartDnsDnsQuery.LastQueryCount != 0 {
// 			update.SetQueryCountAPIValue(smartDnsDnsQuery.LastQueryCount)
// 			isUpdate = true
// 		}
// 		if smartDnsDnsQuery.QueryCountDailyDelta == 0 && smartDnsDnsQuery.DailyGrowth != 0 {
// 			update.SetQueryCountDailyDelta(smartDnsDnsQuery.DailyGrowth)
// 			isUpdate = true
// 		}
// 		if isUpdate {
// 			update.ExecX(ctx)
// 			logger.InfoContext(ctx, "[迁移旧数据] 迁移 SmartDnsDnsQuery 成功",
// 				slog.Any("smartDnsDnsQuery", smartDnsDnsQuery),
// 			)
// 		}
// 	}

// 	allSmartDnsDomainTop := global.GvaEntDb.SmartDnsDomainTop.Query().
// 		Select(
// 			smartdnsdomaintop.FieldID,
// 			smartdnsdomaintop.FieldQueryCountAPIValue,
// 			smartdnsdomaintop.FieldLastQueryCount,
// 		).
// 		AllX(ctx)
// 	for _, smartDnsDomainTop := range allSmartDnsDomainTop {
// 		logger.InfoContext(ctx, "[迁移旧数据] 迁移 SmartDnsDomainTop",
// 			slog.Any("smartDnsDomainTop", smartDnsDomainTop),
// 		)
// 		isUpdate := false
// 		update := global.GvaEntDb.SmartDnsDomainTop.UpdateOne(smartDnsDomainTop)
// 		if smartDnsDomainTop.QueryCountAPIValue == 0 && smartDnsDomainTop.LastQueryCount != 0 {
// 			update.SetQueryCountAPIValue(smartDnsDomainTop.LastQueryCount)
// 			isUpdate = true
// 		}
// 		if isUpdate {
// 			update.ExecX(ctx)
// 			logger.InfoContext(ctx, "[迁移旧数据] 迁移 SmartDnsDomainTop 成功",
// 				slog.Any("smartDnsDomainTop", smartDnsDomainTop),
// 			)
// 		}
// 	}
// }
