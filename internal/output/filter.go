package output

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
)

// Sentinel errors for filter parsing.
var (
	ErrInvalidFilter    = errors.New("invalid filter: expected key=value")
	ErrUnknownFilterKey = errors.New("unknown filter key")
)

// ApplyFilters filters a slice of structs by key=value pairs.
// Keys are matched against table/json struct tags (case-insensitive).
// Values use case-insensitive substring matching.
// Multiple filters are AND-ed together.
// Empty filters returns data unchanged.
func ApplyFilters(data any, filters []string) (any, error) {
	if len(filters) == 0 {
		return data, nil
	}

	val := reflect.ValueOf(data)
	if val.Kind() == reflect.Pointer {
		val = val.Elem()
	}

	if val.Kind() != reflect.Slice {
		return data, nil
	}

	if val.Len() == 0 {
		return data, nil
	}

	elemType := val.Type().Elem()
	if elemType.Kind() == reflect.Pointer {
		elemType = elemType.Elem()
	}

	parsed, err := parseFilters(filters, elemType)
	if err != nil {
		return nil, err
	}

	result := reflect.MakeSlice(val.Type(), 0, val.Len())

	for i := range val.Len() {
		elem := val.Index(i)
		actual := elem
		if actual.Kind() == reflect.Pointer {
			actual = actual.Elem()
		}

		if matchesAllFilters(actual, parsed) {
			result = reflect.Append(result, elem)
		}
	}

	return result.Interface(), nil
}

type parsedFilter struct {
	fieldIndex int
	value      string // lowercase
}

func parseFilters(filters []string, elemType reflect.Type) ([]parsedFilter, error) {
	parsed := make([]parsedFilter, 0, len(filters))

	for _, f := range filters {
		eqIdx := strings.Index(f, "=")
		if eqIdx < 1 {
			return nil, fmt.Errorf("%q: %w", f, ErrInvalidFilter)
		}

		key := strings.ToLower(f[:eqIdx])
		value := strings.ToLower(f[eqIdx+1:])

		idx, ok := findFieldIndex(elemType, key)
		if !ok {
			return nil, fmt.Errorf("%q: %w", key, ErrUnknownFilterKey)
		}

		parsed = append(parsed, parsedFilter{fieldIndex: idx, value: value})
	}

	return parsed, nil
}

func findFieldIndex(t reflect.Type, key string) (int, bool) {
	for i := range t.NumField() {
		field := t.Field(i)
		if !field.IsExported() {
			continue
		}

		tag := field.Tag.Get("table")
		if tag != "-" && tag != "" && strings.EqualFold(tag, key) {
			return i, true
		}

		jsonTag := field.Tag.Get("json")
		if idx := strings.Index(jsonTag, ","); idx > 0 {
			jsonTag = jsonTag[:idx]
		}

		if jsonTag != "-" && jsonTag != "" && strings.EqualFold(jsonTag, key) {
			return i, true
		}

		if strings.EqualFold(field.Name, key) {
			return i, true
		}
	}

	return 0, false
}

func matchesAllFilters(v reflect.Value, filters []parsedFilter) bool {
	for _, f := range filters {
		fieldVal := fmt.Sprintf("%v", v.Field(f.fieldIndex).Interface())
		if !strings.Contains(strings.ToLower(fieldVal), f.value) {
			return false
		}
	}

	return true
}
