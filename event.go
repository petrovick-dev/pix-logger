package pixlogger

import (
	"encoding/json"
	"fmt"
	"time"
)

// marshalEvent mirrors the flat JSON envelope emitted by gn-logger/Pino:
// numeric level, ISO timestamp, name, version, msg, and context fields.
func marshalEvent(project, version string, level Level, message string, fields Fields, sensitive []string, serializers Serializers) ([]byte, error) {
	values := make(map[string]any, len(fields)+5)
	values["level"] = int(level)
	values["time"] = time.Now().UTC().Format(time.RFC3339Nano)
	values["name"] = project
	values["version"] = version
	for key, value := range fields {
		if key == "time" || key == "level" || key == "name" || key == "version" || key == "msg" {
			continue
		}
		if serializer := serializers[key]; serializer != nil {
			value = serializer(value)
		}
		values[key] = sanitizeValue(value, sensitive)
	}
	if message != "" {
		values["msg"] = sanitizeString(message, sensitive)
	}
	data, err := json.Marshal(values)
	if err != nil {
		return nil, fmt.Errorf("marshal log event: %w", err)
	}
	return append(data, '\n'), nil
}
