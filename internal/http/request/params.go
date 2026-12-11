package request // import "admin-console/internal/http/request"
import (
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"time"
)

const (
	URL_QSP_TAG                       = "QSP_name"
	QUERY_STRING_PAGE_PARAM_NAME      = "current"
	QUERY_STRING_PAGE_SIZE_PARAM_NAME = "pageSize"
	PAGE_SIZE_MAX_RECORDS             = 10000
)

type Pagination struct {
	Page     uint
	PageSize uint
}

func QueryPaginationInfo(r *http.Request) *Pagination {
	page := QueryIntParam(r, QUERY_STRING_PAGE_PARAM_NAME, 0)
	pageSize := QueryIntParam(r, QUERY_STRING_PAGE_SIZE_PARAM_NAME, 0)

	if page < 0 {
		page = 0
	}

	if pageSize < 0 || pageSize > PAGE_SIZE_MAX_RECORDS {
		pageSize = 0
	}

	return &Pagination{
		Page:     uint(page),
		PageSize: uint(pageSize),
	}
}

// BindQuery binds exact Go field names to pointer fields.
// Time values must use date only format, for example 2026-12-02.
func BindQuery(values url.Values, destination any) error {
	target := reflect.ValueOf(destination)
	if target.Kind() != reflect.Pointer || target.IsNil() || target.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("destination must be a non-nil pointer to a struct")
	}

	result := reflect.New(target.Elem().Type()).Elem()
	resultType := result.Type()
	for i := 0; i < resultType.NumField(); i++ {
		// Get the name of param in url querystring which defined in the field's tag.
		qspName := resultType.Field(i).Tag.Get(URL_QSP_TAG)
		fieldName := resultType.Field(i).Name
		if qspName == "" || qspName == "-" {
			continue
		}
		// Get the first entry of the param in querystring.
		entry := values.Get(qspName)
		if entry == "" {
			continue
		}

		field := result.Field(i)

		if !field.IsValid() || !field.CanSet() {
			return fmt.Errorf("unknown query parameter %q", fieldName)
		}

		if field.Kind() != reflect.Pointer {
			return fmt.Errorf("field %s must be a pointer", fieldName)
		}

		value := reflect.New(field.Type().Elem())
		switch value.Elem().Kind() {
		case reflect.String:
			value.Elem().SetString(entry)
		case reflect.Int8:
			parsed, err := strconv.ParseInt(entry, 10, 8)
			if err != nil {
				return fmt.Errorf("%s must be a valid int64", fieldName)
			}
			value.Elem().SetInt(parsed)
		case reflect.Int16:
			parsed, err := strconv.ParseInt(entry, 10, 16)
			if err != nil {
				return fmt.Errorf("%s must be a valid int64", fieldName)
			}
			value.Elem().SetInt(parsed)
		case reflect.Int32:
			parsed, err := strconv.ParseInt(entry, 10, 32)
			if err != nil {
				return fmt.Errorf("%s must be a valid int64", fieldName)
			}
			value.Elem().SetInt(parsed)
		case reflect.Int64:
			parsed, err := strconv.ParseInt(entry, 10, 64)
			if err != nil {
				return fmt.Errorf("%s must be a valid int64", fieldName)
			}
			value.Elem().SetInt(parsed)
		case reflect.Bool:
			parsed, err := strconv.ParseBool(entry)
			if err != nil {
				return fmt.Errorf("%s must be a valid boolean", fieldName)
			}
			value.Elem().SetBool(parsed)
		case reflect.Struct:
			if value.Elem().Type() != reflect.TypeOf(time.Time{}) {
				return fmt.Errorf("unsupported field type for %s", fieldName)
			}
			parsed, err := time.Parse(time.DateOnly, entry)
			if err != nil {
				return fmt.Errorf("%s must be a valid date only 'yyyy-MM-dd' timestamp: %w", fieldName, err)
			}
			value.Elem().Set(reflect.ValueOf(parsed))
		default:
			return fmt.Errorf("unsupported field type for %s", fieldName)
		}
		field.Set(value)
	}

	target.Elem().Set(result)
	return nil
}

// QueryIntParam returns the named parameter parsed as int, or defaultValue when missing, invalid, or negative.
func QueryIntParam(r *http.Request, param string, defaultValue int) int {
	value := r.URL.Query().Get(param)
	if value == "" {
		return defaultValue
	}

	val, err := strconv.ParseInt(value, 10, 0)
	if err != nil {
		return defaultValue
	}

	if val < 0 {
		return defaultValue
	}

	return int(val)
}
