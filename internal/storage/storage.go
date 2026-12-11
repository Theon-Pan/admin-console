package storage // import "admin-console/internal/storage"
import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"math"
	"reflect"
	"strings"
	"time"

	"github.com/casbin/casbin/v3"
	pg "github.com/lib/pq"
	goredis "github.com/redis/go-redis/v9"
)

const (
	DB_COLUMN_NAME_TAG = "db_column"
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

// BuildWHEREClause maps postgres tags on a non-nil pointer to a struct to
// equality conditions. Time fields may append >=, >, <=, or < to the column
// name to select a comparison operator.
func BuildWHEREClause(filter any, needKeyWord bool) (string, []any, error) {
	var args []any
	var conditions []string
	var whereClause string = ""
	value := reflect.ValueOf(filter)
	if value.Kind() != reflect.Pointer || value.IsNil() || value.Elem().Kind() != reflect.Struct {
		return "", nil, fmt.Errorf("filter must be a non-nil pointer to a struct")
	}
	value = value.Elem()
	typ := value.Type()
	for i := 0; i < value.NumField(); i++ {
		column := typ.Field(i).Tag.Get(DB_COLUMN_NAME_TAG)
		if column == "" || column == "-" {
			continue
		}
		field := value.Field(i)
		if field.IsNil() {
			continue
		}

		fieldType := field.Type()
		if fieldType.Kind() == reflect.Pointer {
			fieldType = fieldType.Elem()
		}

		operator := "="
		s := strings.TrimSpace(column)
		switch {
		case strings.HasSuffix(s, "~~*"):
			operator = "~~*"
			column = strings.TrimSpace(strings.TrimSuffix(s, operator))
		case strings.HasSuffix(s, "~~"):
			operator = "~~"
			column = strings.TrimSpace(strings.TrimSuffix(s, operator))
		}

		value := field.Elem().Interface()
		if field.Elem().Kind() == reflect.String &&
			(strings.EqualFold(operator, "~~") || strings.EqualFold(operator, "~~*")) {
			value = "%" + field.Elem().String() + "%"
		}
		args = append(args, value)

		if fieldType == reflect.TypeOf(time.Time{}) {
			column = strings.TrimSpace(column)
			for _, suffix := range []string{">=", "<=", ">", "<"} {
				if strings.HasSuffix(column, suffix) {
					operator = suffix
					column = strings.TrimSpace(strings.TrimSuffix(column, suffix))
					break
				}
			}
		}
		conditions = append(conditions, fmt.Sprintf("%s %s $%d", pg.QuoteIdentifier(column), operator, len(args)))
	}
	if len(conditions) > 0 {
		conditionString := strings.Join(conditions, " AND ")
		if needKeyWord {
			whereClause += " WHERE " + conditionString
		} else {
			whereClause += " AND" + conditionString
		}
	}

	return whereClause, args, nil
}

func BuildQuery(selectClause string, criterion *any, page, pageSize *uint, orderClause string) (*string, []any, error) {
	if selectClause == "" {
		return nil, nil, fmt.Errorf("The select clause can not be absent")
	}

	query := selectClause
	var args = []any{}

	needWhereKeyword := !strings.Contains(strings.ToUpper(selectClause), "WHERE")

	if criterion != nil {
		whereClause, whereArgs, err := BuildWHEREClause(*criterion, needWhereKeyword)
		if err != nil {
			return nil, nil, err
		}
		args = whereArgs
		query += whereClause
	}

	if orderClause != "" && strings.HasPrefix(strings.ToUpper(strings.TrimSpace(orderClause)), "ORDER BY") {
		query += orderClause
	}

	paginationClause := ""
	if page != nil && pageSize != nil && *page > 0 && *pageSize > 0 {
		size := uint64(*pageSize)
		pageIndex := uint64(*page - 1)
		if size > math.MaxInt64 || pageIndex > uint64(math.MaxInt64)/size {
			return nil, nil, fmt.Errorf("pagination limit or offset exceeds PostgreSQL bigint range")
		}
		paginationClause = fmt.Sprintf(" LIMIT $%d OFFSET $%d ", len(args)+1, len(args)+2)
		args = append(args, int64(size), int64(pageIndex*size))
	}
	query += paginationClause

	return &query, args, nil
}
