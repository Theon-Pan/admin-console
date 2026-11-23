package storage // import "admin-console/internal/storage"
import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"github.com/casbin/casbin/v3"
	goredis "github.com/redis/go-redis/v9"
)

// Storage handles all operations related to the database
type Storage struct {
	db                   *sql.DB
	redisClient          *goredis.Client
	syncedCasbinEnforcer *casbin.SyncedEnforcer
}

// NewStorage returns a new Storage.
func NewStorage(db *sql.DB, redisClient *goredis.Client) *Storage {
	syncedCasbinEnforcer, err := newCasbinEnforcer(db)
	if err != nil {
		slog.Error("Error when initializing casbin enforcer")
		syncedCasbinEnforcer = nil
	}
	return &Storage{db: db, redisClient: redisClient, syncedCasbinEnforcer: syncedCasbinEnforcer}
}

// DatabaseVersion returns the version of the database which is in use.
func (s *Storage) DatabaseVersion() string {
	var dbVersion string
	err := s.db.QueryRow(`SELECT current_setting('server_version')`).Scan(&dbVersion)
	if err != nil {
		return err.Error()
	}

	return dbVersion
}

// DatabaseVersionContext does the same things as DatabaseVersion, but should be under a specified context.
func (s *Storage) DatabaseVersionContext(ctx context.Context) string {
	var dbVersion string
	stmt, err := s.db.PrepareContext(ctx, `SELECT current_setting('server_version')`)
	if err != nil {
		return err.Error()
	}
	defer stmt.Close()

	err = stmt.QueryRowContext(ctx).Scan(&dbVersion)
	if err != nil {
		return err.Error()
	}

	return dbVersion
}

// Ping checks if the database connection and Redis/Valkey works.
func (s *Storage) Ping() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var err error
	err = s.redisClient.Ping(ctx).Err()
	err = s.db.PingContext(ctx)
	if s.syncedCasbinEnforcer == nil {
		err = fmt.Errorf("The casbin enforcer is not initialized.")
	}
	return err
}

// DBStats returns database statistics.
func (s *Storage) DBStats() sql.DBStats {
	return s.db.Stats()
}

// DBSize returns how much size the database is using a pretty way.
func (s *Storage) DBSize() (string, error) {
	var size string

	err := s.db.QueryRow("SELECT pg_size_pretty(pg_database_size(current_database()))").Scan(&size)
	if err != nil {
		return "", err
	}

	return size, nil
}

// DBSizeContext does the same things as DBSize, but should be under a specified context.
func (s *Storage) DBSizeContext(ctx context.Context) (string, error) {
	var size string

	stmt, err := s.db.PrepareContext(ctx, `SELECT pg_size_pretty(pg_database_size(current_database()))`)
	if err != nil {
		return "", err
	}

	err = stmt.QueryRowContext(ctx).Scan(&size)
	if err != nil {
		return "", err
	}

	return size, nil
}
