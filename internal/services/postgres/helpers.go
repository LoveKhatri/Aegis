package postgres

import (
	"fmt"
	"reflect"
	"strings"
)

// getModelFields returns all field names of a model
func getModelFields(model interface{}) map[string]bool {
	fields := make(map[string]bool)
	t := reflect.TypeOf(model)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		// Get the GORM field name from json tag or struct field name
		jsonTag := field.Tag.Get("json")
		name := strings.Split(jsonTag, ",")[0]
		if name == "" {
			name = strings.ToLower(field.Name)
		}

		fields[name] = true

		// Also add the struct field name as valid
		fields[field.Name] = true
	}
	return fields
}

// getModelAssociations returns all association names of a model
func getModelAssociations(model interface{}) map[string]bool {
	associations := make(map[string]bool)
	t := reflect.TypeOf(model)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if _, ok := field.Tag.Lookup("gorm"); ok {
			if field.Type.Kind() == reflect.Slice || field.Type.Kind() == reflect.Ptr {
				associations[field.Name] = true
			}
		}
	}
	return associations
}

// validateColumns checks if all provided columns exist in the model
func validateColumns(columns []string, model interface{}) error {
	validFields := getModelFields(model)
	var invalidColumns []string

	for _, col := range columns {
		if !validFields[col] {
			invalidColumns = append(invalidColumns, col)
		}
	}

	if len(invalidColumns) > 0 {
		return fmt.Errorf("invalid column name(s): %s", strings.Join(invalidColumns, ", "))
	}
	return nil
}

// validateAssociations checks if all provided associations exist in the model
func validateAssociations(associations []string, model interface{}) error {
	validAssociations := getModelAssociations(model)
	var invalidAssociations []string

	for _, assoc := range associations {
		if !validAssociations[assoc] {
			invalidAssociations = append(invalidAssociations, assoc)
		}
	}

	if len(invalidAssociations) > 0 {
		return fmt.Errorf("invalid association name(s): %s", strings.Join(invalidAssociations, ", "))
	}
	return nil
}
