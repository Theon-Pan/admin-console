package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/lib/pq"
)

// Pointer fields distinguish an omitted parameter from values such as false or 0.
type UserQuery struct {
	UserID   *int64  `db:"user_id"`
	DeptID   *int64  `db:"dept_id"`
	Username *string `db:"username"`
	Email    *string `db:"email"`
	IsAdmin  *bool   `db:"is_admin"`
	Status   *string `db:"status"`
}

type User struct {
	UserID   int64   `json:"user_id"`
	DeptID   *int64  `json:"dept_id"`
	Username string  `json:"username"`
	Email    *string `json:"email"`
	IsAdmin  *bool   `json:"is_admin"`
	Status   *string `json:"status"`
}

// bindQuery supports exported *string, *int64, and *bool fields.
// Parameter names are case-sensitive and must exactly match Go field names.
func bindQuery(values url.Values, destination any) error {
	target := reflect.ValueOf(destination)
	if target.Kind() != reflect.Pointer || target.IsNil() || target.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("destination must be a non-nil pointer to a struct")
	}

	result := reflect.New(target.Elem().Type()).Elem()
	for name, entries := range values {
		field := result.FieldByName(name)
		if !field.IsValid() || !field.CanSet() {
			return fmt.Errorf("unknown query parameter %q", name)
		}
		if len(entries) != 1 {
			return fmt.Errorf("query parameter %q must occur exactly once", name)
		}
		if field.Kind() != reflect.Pointer {
			return fmt.Errorf("field %s must be a pointer", name)
		}

		value := reflect.New(field.Type().Elem())
		switch value.Elem().Kind() {
		case reflect.String:
			value.Elem().SetString(entries[0])
		case reflect.Int64:
			parsed, err := strconv.ParseInt(entries[0], 10, 64)
			if err != nil {
				return fmt.Errorf("%s must be a valid int64", name)
			}
			value.Elem().SetInt(parsed)
		case reflect.Bool:
			parsed, err := strconv.ParseBool(entries[0])
			if err != nil {
				return fmt.Errorf("%s must be a valid boolean", name)
			}
			value.Elem().SetBool(parsed)
		default:
			return fmt.Errorf("unsupported field type for %s", name)
		}
		field.Set(value)
	}
	target.Elem().Set(result)
	return nil
}

func buildUserQuery(filter UserQuery) (string, []any) {
	query := `SELECT user_id, dept_id, username, email, is_admin, status FROM sys_users`
	var conditions []string
	var args []any
	value := reflect.ValueOf(filter)
	typ := value.Type()
	for i := 0; i < value.NumField(); i++ {
		column := typ.Field(i).Tag.Get("db")
		if column == "" || column == "-" {
			continue
		}
		field := value.Field(i)
		if field.IsNil() {
			continue
		}
		args = append(args, field.Elem().Interface())
		conditions = append(conditions, fmt.Sprintf("%s = $%d", pq.QuoteIdentifier(column), len(args)))
	}
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	return query + " ORDER BY user_id LIMIT 100", args
}

func findUsers(ctx context.Context, db *sql.DB, filter UserQuery) ([]User, error) {
	query, args := buildUserQuery(filter)
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query users: %w", err)
	}
	defer rows.Close()

	users := make([]User, 0)
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.UserID, &user.DeptID, &user.Username, &user.Email, &user.IsAdmin, &user.Status); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read users: %w", err)
	}
	return users, nil
}

func usersHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		values, err := url.ParseQuery(r.URL.RawQuery)
		if err != nil {
			http.Error(w, "invalid query string", http.StatusBadRequest)
			return
		}
		var filter UserQuery
		if err := bindQuery(values, &filter); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		users, err := findUsers(ctx, db, filter)
		if err != nil {
			log.Printf("find users failed: %v", err)
			http.Error(w, "unable to query users", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(users); err != nil {
			log.Printf("encode users failed: %v", err)
		}
	}
}

func run() error {
	connection := os.Getenv("DATABASE_URL_AC")
	if strings.TrimSpace(connection) == "" {
		return fmt.Errorf("set DATABASE_URL_AC before running the example")
	}
	db, err := sql.Open("postgres", connection)
	if err != nil {
		return fmt.Errorf("unable to initialize PostgreSQL connection; check DATABASE_URL_AC")
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("unable to connect to PostgreSQL; check DATABASE_URL_AC and server availability")
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /users", usersHandler(db))
	server := &http.Server{
		Addr:              "127.0.0.1:8085",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      10 * time.Second,
	}
	log.Printf("Example only: no authentication. Listening at http://%s/users", server.Addr)
	return server.ListenAndServe()
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
