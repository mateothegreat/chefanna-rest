package config

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
)

type ValidationError struct {
	Environment string
	Sources     []string
	Fields      []string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation failed for %s environment: missing required properties: %v", e.Environment, e.Fields)
}

type ParseError struct {
	Source string
	Err    error
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("parse error in %s: %v", e.Source, e.Err)
}

func (e *ParseError) Unwrap() error {
	return e.Err
}

func MissingProperties(v any) ([]string, error) {
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Ptr || rv.Elem().Kind() != reflect.Struct {
		return nil, errors.New("MissingProperties expects a pointer to a struct")
	}

	var missing []string
	walkProperties(rv.Elem(), "", true, &missing)
	return missing, nil
}

func walkProperties(v reflect.Value, prefix string, parentRequired bool, missing *[]string) {
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			if parentRequired {
				// Pointer is nil, and it's required, we should not add the path itself here but its missing properties if any?
				// Wait, if it's required, the field itself should be reported.
				// This depends on where it's checked. We check at the struct field level.
			}
			return
		}
		walkProperties(v.Elem(), prefix, parentRequired, missing)
		return
	}

	if v.Kind() == reflect.Map {
		for _, key := range v.MapKeys() {
			val := v.MapIndex(key)
			path := key.String()
			if prefix != "" {
				path = prefix + "." + path
			}
			// Map values themselves might be structs to check. But maps are dynamic so we usually just check their values if they are structs.
			if val.Kind() == reflect.Ptr || val.Kind() == reflect.Struct {
				walkProperties(val, path, parentRequired, missing)
			}
		}
		return
	}

	if v.Kind() == reflect.Slice || v.Kind() == reflect.Array {
		for i := 0; i < v.Len(); i++ {
			path := fmt.Sprintf("%s[%d]", prefix, i)
			walkProperties(v.Index(i), path, parentRequired, missing)
		}
		return
	}

	if v.Kind() != reflect.Struct {
		return
	}

	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}

		yamlTag := f.Tag.Get("yaml")
		if yamlTag == "-" {
			continue
		}
		yamlName := strings.Split(yamlTag, ",")[0]
		if yamlName == "" {
			yamlName = strings.ToLower(f.Name)
		}

		path := yamlName
		if prefix != "" {
			if f.Anonymous {
				path = prefix
			} else {
				path = prefix + "." + yamlName
			}
		} else if f.Anonymous {
			path = "" // embedded fields don't add to the path
		}

		reqTag := f.Tag.Get("required")
		isRequired := parentRequired
		if reqTag == "false" {
			isRequired = false
		} else if reqTag == "true" {
			isRequired = true
		}

		fieldVal := v.Field(i)
		isZero := fieldVal.IsZero()

		// "Empty means: zero number, false, empty string, empty slice or map, nil pointer, zero-valued array or struct."
		// For structs, IsZero is true if all fields are zero.
		if isRequired && isZero {
			*missing = append(*missing, path)
		}

		// Continue walking down into structs or slices to check their fields, even if the parent struct is zero but we need to report specific missing fields
		if !isZero || fieldVal.Kind() == reflect.Struct {
			walkProperties(fieldVal, path, isRequired, missing)
		}
	}
}
