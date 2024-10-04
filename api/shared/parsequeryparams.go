package shared

import (
	"fmt"
	"net/url"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// ParseQueryParams parses the query parameters from the URL and fills the
// fields of the given struct.
func ParseQueryParams(q url.Values, v any) error {
	if v == nil {
		return nil
	}

	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Ptr {
		return fmt.Errorf("v must be a pointer")
	}

	rv = rv.Elem()
	if rv.Kind() != reflect.Struct {
		return fmt.Errorf("v must be a pointer to a struct")
	}

	rt := rv.Type()

	for i := 0; i < rv.NumField(); i++ {
		field := rt.Field(i)
		fieldKind := field.Type.Kind()

		if fieldKind == reflect.Struct {
			if err := ParseQueryParams(q, rv.Field(i).Addr().Interface()); err != nil {
				return err
			}
			continue
		}

		if fieldKind == reflect.Ptr && field.Type.Elem().Kind() == reflect.Struct {
			if rv.Field(i).IsNil() {
				rv.Field(i).Set(reflect.New(field.Type.Elem()))
			}
			if err := ParseQueryParams(q, rv.Field(i).Interface()); err != nil {
				return err
			}
			continue
		}

		tag := field.Tag.Get("query")
		if tag == "" {
			continue
		}

		tagFields := strings.Split(tag, ",")
		queryTag := tagFields[0]
		omitEmpty := slices.Contains(tagFields, "omitempty")

		value := q.Get(queryTag)
		emptyValue := value == ""

		if emptyValue && omitEmpty {
			continue
		}

		fieldValue := rv.Field(i)
		if !fieldValue.CanSet() {
			return fmt.Errorf("Field %s is not settable", field.Name)
		}

		if fieldKind == reflect.Ptr {
			fieldValue.Set(reflect.New(field.Type.Elem()))
			fieldValue = fieldValue.Elem()

			if emptyValue {
				continue
			}

			fieldKind = field.Type.Elem().Kind()
		}

		// nolint:exhaustive
		switch fieldKind {
		case reflect.String:
			fieldValue.SetString(value)
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			n, err := strconv.ParseInt(value, 10, 64)
			if err != nil {
				return fmt.Errorf("Failed to parse %s as int: %w", tag, err)
			}
			fieldValue.SetInt(n)
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			n, err := strconv.ParseUint(value, 10, 64)
			if err != nil {
				return fmt.Errorf("Failed to parse %s as uint: %w", tag, err)
			}
			fieldValue.SetUint(n)
		case reflect.Float32, reflect.Float64:
			n, err := strconv.ParseFloat(value, 64)
			if err != nil {
				return fmt.Errorf("Failed to parse %s as float: %w", tag, err)
			}
			fieldValue.SetFloat(n)
		case reflect.Bool:
			b, err := strconv.ParseBool(value)
			if err != nil {
				return fmt.Errorf("Failed to parse %s as bool: %w", tag, err)
			}
			fieldValue.SetBool(b)
		default:
			return fmt.Errorf("Unsupported type %s", field.Type)
		}
	}

	return nil
}
