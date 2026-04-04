package repository_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/stretchr/testify/require"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"
	"github.com/wb-go/wbf/logger"
)

var testDB pgxdriver.QueryExecuter

func truncate(t *testing.T) {
	t.Helper()
	_, err := testDB.Exec(context.Background(), "TRUNCATE comments RESTART IDENTITY")
	require.NoError(t, err)
}

func TestMain(m *testing.M) {
	ctx := context.Background()

	ctr, err := tcpostgres.Run(ctx,
		"postgres:16-alpine",
		tcpostgres.WithDatabase("testdb"),
		tcpostgres.WithUsername("test"),
		tcpostgres.WithPassword("test"),
		tcpostgres.BasicWaitStrategies(),
	)
	if err != nil {
		panic("start postgres container: " + err.Error())
	}
	defer ctr.Terminate(context.Background())

	dsn, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		panic("connection string: " + err.Error())
	}

	db, err := pgxdriver.New(dsn, &noopLogger{})
	if err != nil {
		panic("pgxdriver.New: " + err.Error())
	}
	defer db.Close()
	testDB = db

	mg, err := migrate.New("file://../../migrations", dsn)
	if err != nil {
		panic("create migrator: " + err.Error())
	}
	if err = mg.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		panic("run migrations: " + err.Error())
	}
	srcErr, dbErr := mg.Close()
	if srcErr != nil || dbErr != nil {
		panic("close migrator")
	}

	os.Exit(m.Run())
}

type noopLogger struct{}

func (n *noopLogger) Debug(msg string, args ...any)                                          {}
func (n *noopLogger) Info(msg string, args ...any)                                           {}
func (n *noopLogger) Warn(msg string, args ...any)                                           {}
func (n *noopLogger) Error(msg string, args ...any)                                          {}
func (n *noopLogger) Debugw(msg string, keysAndValues ...any)                                {}
func (n *noopLogger) Infow(msg string, keysAndValues ...any)                                 {}
func (n *noopLogger) Warnw(msg string, keysAndValues ...any)                                 {}
func (n *noopLogger) Errorw(msg string, keysAndValues ...any)                                {}
func (n *noopLogger) Ctx(ctx context.Context) logger.Logger                                  { return n }
func (n *noopLogger) With(args ...any) logger.Logger                                         { return n }
func (n *noopLogger) WithGroup(name string) logger.Logger                                    { return n }
func (n *noopLogger) LogRequest(_ context.Context, _, _ string, _ int, _ time.Duration)      {}
func (n *noopLogger) Log(_ logger.Level, _ string, _ ...logger.Attr)                         {}
func (n *noopLogger) LogAttrs(_ context.Context, _ logger.Level, _ string, _ ...logger.Attr) {}
