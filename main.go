package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Schema struct {
	Type       string            `json:"type"`
	Properties map[string]Schema `json:"properties,omitempty"`
	Required   []string          `json:"required,omitempty"`
	Items      *Schema           `json:"items,omitempty"`
	Minimum    *float64          `json:"minimum,omitempty"`
	Maximum    *float64          `json:"maximum,omitempty"`
	MinLength  *int              `json:"minLength,omitempty"`
	MaxLength  *int              `json:"maxLength,omitempty"`
	Pattern    string            `json:"pattern,omitempty"`
	Enum       []interface{}     `json:"enum,omitempty"`
}

type ValidationError struct {
	Path    string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Path, e.Message)
}

func Validate(data interface{}, schema Schema, path string) []ValidationError {
	var errors []ValidationError

	if len(schema.Enum) > 0 {
		found := false
		for _, v := range schema.Enum {
			if data == v {
				found = true
				break
			}
		}
		if !found {
			errors = append(errors, ValidationError{
				Path:    path,
				Message: fmt.Sprintf("value must be one of %v", schema.Enum),
			})
			return errors
		}
	}

	switch schema.Type {
	case "object":
		obj, ok := data.(map[string]interface{})
		if !ok {
			errors = append(errors, ValidationError{
				Path:    path,
				Message: "expected object",
			})
			return errors
		}

		for _, req := range schema.Required {
			if _, exists := obj[req]; !exists {
				errors = append(errors, ValidationError{
					Path:    path,
					Message: fmt.Sprintf("required property '%s' is missing", req),
				})
			}
		}

		for key, value := range obj {
			if propSchema, exists := schema.Properties[key]; exists {
				propPath := path + "." + key
				errors = append(errors, Validate(value, propSchema, propPath)...)
			}
		}

	case "array":
		arr, ok := data.([]interface{})
		if !ok {
			errors = append(errors, ValidationError{
				Path:    path,
				Message: "expected array",
			})
			return errors
		}

		if schema.Items != nil {
			for i, item := range arr {
				itemPath := fmt.Sprintf("%s[%d]", path, i)
				errors = append(errors, Validate(item, *schema.Items, itemPath)...)
			}
		}

	case "string":
		str, ok := data.(string)
		if !ok {
			errors = append(errors, ValidationError{
				Path:    path,
				Message: "expected string",
			})
			return errors
		}

		if schema.MinLength != nil && len(str) < *schema.MinLength {
			errors = append(errors, ValidationError{
				Path:    path,
				Message: fmt.Sprintf("string length must be at least %d", *schema.MinLength),
			})
		}

		if schema.MaxLength != nil && len(str) > *schema.MaxLength {
			errors = append(errors, ValidationError{
				Path:    path,
				Message: fmt.Sprintf("string length must be at most %d", *schema.MaxLength),
			})
		}

	case "number", "integer":
		var num float64
		switch v := data.(type) {
		case float64:
			num = v
		case int:
			num = float64(v)
		default:
			errors = append(errors, ValidationError{
				Path:    path,
				Message: "expected number",
			})
			return errors
		}

		if schema.Minimum != nil && num < *schema.Minimum {
			errors = append(errors, ValidationError{
				Path:    path,
				Message: fmt.Sprintf("value must be at least %f", *schema.Minimum),
			})
		}

		if schema.Maximum != nil && num > *schema.Maximum {
			errors = append(errors, ValidationError{
				Path:    path,
				Message: fmt.Sprintf("value must be at most %f", *schema.Maximum),
			})
		}

	case "boolean":
		if _, ok := data.(bool); !ok {
			errors = append(errors, ValidationError{
				Path:    path,
				Message: "expected boolean",
			})
		}

	case "null":
		if data != nil {
			errors = append(errors, ValidationError{
				Path:    path,
				Message: "expected null",
			})
		}
	}

	return errors
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: json-validator <schema.json> <data.json>")
		os.Exit(1)
	}

	schemaFile, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Printf("Error reading schema: %v\n", err)
		os.Exit(1)
	}

	dataFile, err := os.ReadFile(os.Args[2])
	if err != nil {
		fmt.Printf("Error reading data: %v\n", err)
		os.Exit(1)
	}

	var schema Schema
	if err := json.Unmarshal(schemaFile, &schema); err != nil {
		fmt.Printf("Error parsing schema: %v\n", err)
		os.Exit(1)
	}

	var data interface{}
	if err := json.Unmarshal(dataFile, &data); err != nil {
		fmt.Printf("Error parsing data: %v\n", err)
		os.Exit(1)
	}

	errors := Validate(data, schema, "$")

	if len(errors) == 0 {
		fmt.Println("Validation passed")
	} else {
		fmt.Println("Validation failed:")
		for _, err := range errors {
			fmt.Printf("  %s\n", err.Error())
		}
		os.Exit(1)
	}
}
