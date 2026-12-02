package request // import "admin-console/internal/http/request"
import (
	"fmt"
	"net/url"
	"reflect"
	"strconv"
	"time"
)

// BindQuery binds exact Go field names to pointer fields.
// Time values must use date only format, for example 2026-12-02.
func BindQuery(values url.Values, destination any) error {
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
		case reflect.Int8:
			parsed, err := strconv.ParseInt(entries[0], 10, 8)
			if err != nil {
				return fmt.Errorf("%s must be a valid int64", name)
			}
			value.Elem().SetInt(parsed)
		case reflect.Int16:
			parsed, err := strconv.ParseInt(entries[0], 10, 16)
			if err != nil {
				return fmt.Errorf("%s must be a valid int64", name)
			}
			value.Elem().SetInt(parsed)
		case reflect.Int32:
			parsed, err := strconv.ParseInt(entries[0], 10, 32)
			if err != nil {
				return fmt.Errorf("%s must be a valid int64", name)
			}
			value.Elem().SetInt(parsed)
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
		case reflect.Struct:
			if value.Elem().Type() != reflect.TypeOf(time.Time{}) {
				return fmt.Errorf("unsupported field type for %s", name)
			}
			parsed, err := time.Parse(time.DateOnly, entries[0])
			if err != nil {
				return fmt.Errorf("%s must be a valid date only 'yyyy-MM-dd' timestamp: %w", name, err)
			}
			value.Elem().Set(reflect.ValueOf(parsed))
		default:
			return fmt.Errorf("unsupported field type for %s", name)
		}
		field.Set(value)
	}
	target.Elem().Set(result)
	return nil
}
