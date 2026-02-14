package output

import (
	"fmt"
	"io"
	"reflect"
	"strings"
	"text/tabwriter"
)

// TableFormatter outputs data as an aligned table using text/tabwriter.
type TableFormatter struct{}

// Format renders the data as a formatted table.
// Data should be a slice of structs or a single struct. Struct field tags control headers.
// Fields with table:"-" are skipped.
func (f *TableFormatter) Format(w io.Writer, data any) error {
	val := reflect.ValueOf(data)

	// Handle pointer.
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	// Single struct → wrap in slice for uniform handling.
	if val.Kind() == reflect.Struct {
		slice := reflect.MakeSlice(reflect.SliceOf(val.Type()), 1, 1)
		slice.Index(0).Set(val)
		val = slice
	}

	if val.Kind() != reflect.Slice {
		_, err := fmt.Fprintf(w, "%v\n", data)

		return err
	}

	if val.Len() == 0 {
		_, err := fmt.Fprintln(w, "No results found.")

		return err
	}

	elemType := val.Type().Elem()
	if elemType.Kind() == reflect.Ptr {
		elemType = elemType.Elem()
	}

	headers, fieldIndices := extractTableFields(elemType)

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)

	// Write header.
	fmt.Fprintln(tw, strings.Join(headers, "\t"))

	// Write rows.
	for i := range val.Len() {
		elem := val.Index(i)
		if elem.Kind() == reflect.Ptr {
			elem = elem.Elem()
		}

		row := extractRowByIndices(elem, fieldIndices)
		fmt.Fprintln(tw, strings.Join(row, "\t"))
	}

	return tw.Flush()
}

// extractTableFields returns headers and field indices for visible table columns.
func extractTableFields(t reflect.Type) ([]string, []int) {
	var headers []string

	var indices []int

	for i := range t.NumField() {
		field := t.Field(i)

		if !field.IsExported() {
			continue
		}

		tag := field.Tag.Get("table")
		if tag == "-" {
			continue
		}

		name := tag
		if name == "" {
			name = field.Tag.Get("json")
			if idx := strings.Index(name, ","); idx > 0 {
				name = name[:idx]
			}
		}

		if name == "" || name == "-" {
			name = field.Name
		}

		headers = append(headers, strings.ToUpper(name))
		indices = append(indices, i)
	}

	return headers, indices
}

func extractRowByIndices(v reflect.Value, indices []int) []string {
	row := make([]string, 0, len(indices))

	for _, idx := range indices {
		row = append(row, fmt.Sprintf("%v", v.Field(idx).Interface()))
	}

	return row
}
