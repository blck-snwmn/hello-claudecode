package json

import (
	"fmt"
	"strconv"
	"strings"
)

// UpdateJSONValue updates a value in a JSON object by key path
func UpdateJSONValue(jsonMap map[string]interface{}, keyPath, newValue string) error {
	// Split the key path (e.g., "config.debug" -> ["config", "debug"])
	if keyPath == "" {
		return fmt.Errorf("invalid key path: empty string")
	}
	keys := parseKeyPath(keyPath)
	if len(keys) == 0 {
		return fmt.Errorf("invalid key path: %s", keyPath)
	}

	// Convert the value to the appropriate type
	typedValue, err := parseValue(newValue)
	if err != nil {
		return err
	}

	// Recursively update the nested JSON object
	return setNestedValue(jsonMap, keys, typedValue)
}

// parseKeyPath splits a key path string into an array of keys
func parseKeyPath(keyPath string) []string {
	// Split the dot-separated key path
	// Example: "config.debug" -> ["config", "debug"]
	// TODO: Add support for array indices
	// Example: "features[0]" -> ["features", "0"]
	return strings.Split(keyPath, ".")
}

// parseValue converts a string value to the appropriate type
func parseValue(value string) (interface{}, error) {
	// Convert value based on its type
	switch value {
	case "true":
		return true, nil
	case "false":
		return false, nil
	case "null":
		return nil, nil
	default:
		// For numeric values
		if i, err := strconv.Atoi(value); err == nil {
			return i, nil
		}
		if f, err := strconv.ParseFloat(value, 64); err == nil {
			return f, nil
		}
		// Treat everything else as a string
		return value, nil
	}
}

// setNestedValue sets a nested value in a JSON object
func setNestedValue(current map[string]interface{}, keys []string, value interface{}) error {
	if len(keys) == 1 {
		// When we reach the last key, set the value
		current[keys[0]] = value
		return nil
	}

	key := keys[0]
	restKeys := keys[1:]

	// Get or create the intermediate object
	next, ok := current[key]
	if !ok {
		// If the key doesn't exist, create a new map
		next = make(map[string]interface{})
		current[key] = next
	}

	// Convert to the next level map
	nextMap, ok := next.(map[string]interface{})
	if !ok {
		return fmt.Errorf("key '%s' is not an object", key)
	}

	// Process recursively with the remaining key path
	return setNestedValue(nextMap, restKeys, value)
}
