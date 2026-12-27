package pixlogger

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
)

func sanitizeString(value string, sensitive []string) string {
	for _, secret := range sensitive {
		if secret != "" {
			value = strings.ReplaceAll(value, secret, "*")
		}
	}
	return value
}

func sanitizeValue(value any, sensitive []string) any {
	if value == nil {
		return nil
	}
	if err, ok := value.(error); ok {
		return map[string]any{"message": sanitizeString(err.Error(), sensitive)}
	}
	switch typed := value.(type) {
	case string:
		return sanitizeString(typed, sensitive)
	case []byte:
		return sanitizeString(string(typed), sensitive)
	case Fields:
		return sanitizeMap(map[string]any(typed), sensitive)
	case map[string]any:
		return sanitizeMap(typed, sensitive)
	}
	if reflect.TypeOf(value).Kind() == reflect.Map {
		return value
	}
	return value
}

func sanitizeMap(input map[string]any, sensitive []string) map[string]any {
	output := make(map[string]any, len(input))
	for key, value := range input {
		output[key] = sanitizeValue(value, sensitive)
	}
	return output
}

func errorFields(err error) Fields {
	if err == nil {
		return nil
	}
	fields := Fields{"err": err}
	var wrapped interface{ Unwrap() error }
	if errors.As(err, &wrapped) {
		fields["cause"] = fmt.Sprint(wrapped.Unwrap())
	}
	return fields
}
