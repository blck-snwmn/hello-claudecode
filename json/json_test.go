package json

import (
	"reflect"
	"testing"
)

func Test_parseKeyPath(t *testing.T) {
	tests := []struct {
		name     string
		keyPath  string
		expected []string
	}{
		{
			name:     "simple path",
			keyPath:  "name",
			expected: []string{"name"},
		},
		{
			name:     "nested path",
			keyPath:  "config.debug",
			expected: []string{"config", "debug"},
		},
		{
			name:     "deeply nested path",
			keyPath:  "a.b.c.d",
			expected: []string{"a", "b", "c", "d"},
		},
		{
			name:     "empty path",
			keyPath:  "",
			expected: []string{""},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseKeyPath(tt.keyPath)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("parseKeyPath(%q) = %v, want %v", tt.keyPath, result, tt.expected)
			}
		})
	}
}

func Test_parseValue(t *testing.T) {
	tests := []struct {
		name        string
		value       string
		expected    interface{}
		expectedErr bool
	}{
		{
			name:        "boolean true",
			value:       "true",
			expected:    true,
			expectedErr: false,
		},
		{
			name:        "boolean false",
			value:       "false",
			expected:    false,
			expectedErr: false,
		},
		{
			name:        "null",
			value:       "null",
			expected:    nil,
			expectedErr: false,
		},
		{
			name:        "integer",
			value:       "123",
			expected:    123,
			expectedErr: false,
		},
		{
			name:        "float",
			value:       "123.45",
			expected:    123.45,
			expectedErr: false,
		},
		{
			name:        "string",
			value:       "hello",
			expected:    "hello",
			expectedErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseValue(tt.value)
			if (err != nil) != tt.expectedErr {
				t.Errorf("parseValue(%q) error = %v, expectedErr %v", tt.value, err, tt.expectedErr)
				return
			}
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("parseValue(%q) = %v, want %v", tt.value, result, tt.expected)
			}
		})
	}
}

func Test_setNestedValue(t *testing.T) {
	tests := []struct {
		name        string
		initial     map[string]interface{}
		keys        []string
		value       interface{}
		expected    map[string]interface{}
		expectedErr bool
	}{
		{
			name:    "set top level",
			initial: map[string]interface{}{},
			keys:    []string{"name"},
			value:   "example",
			expected: map[string]interface{}{
				"name": "example",
			},
			expectedErr: false,
		},
		{
			name: "set nested value",
			initial: map[string]interface{}{
				"config": map[string]interface{}{},
			},
			keys:  []string{"config", "debug"},
			value: true,
			expected: map[string]interface{}{
				"config": map[string]interface{}{
					"debug": true,
				},
			},
			expectedErr: false,
		},
		{
			name:    "create nested objects",
			initial: map[string]interface{}{},
			keys:    []string{"a", "b", "c"},
			value:   123,
			expected: map[string]interface{}{
				"a": map[string]interface{}{
					"b": map[string]interface{}{
						"c": 123,
					},
				},
			},
			expectedErr: false,
		},
		{
			name: "error on non-object intermediate",
			initial: map[string]interface{}{
				"key": "value", // string, not an object
			},
			keys:        []string{"key", "subkey"},
			value:       "test",
			expected:    nil, // not relevant for error case
			expectedErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := setNestedValue(tt.initial, tt.keys, tt.value)
			if (err != nil) != tt.expectedErr {
				t.Errorf("setNestedValue() error = %v, expectedErr %v", err, tt.expectedErr)
				return
			}
			if !tt.expectedErr && !reflect.DeepEqual(tt.initial, tt.expected) {
				t.Errorf("setNestedValue() result = %v, want %v", tt.initial, tt.expected)
			}
		})
	}
}

func TestUpdateJSONValue(t *testing.T) {
	tests := []struct {
		name        string
		jsonMap     map[string]interface{}
		keyPath     string
		newValue    string
		expected    map[string]interface{}
		expectedErr bool
	}{
		{
			name:        "update simple value",
			jsonMap:     map[string]interface{}{"name": "old"},
			keyPath:     "name",
			newValue:    "new",
			expected:    map[string]interface{}{"name": "new"},
			expectedErr: false,
		},
		{
			name: "update nested value",
			jsonMap: map[string]interface{}{
				"config": map[string]interface{}{
					"debug": false,
				},
			},
			keyPath:  "config.debug",
			newValue: "true",
			expected: map[string]interface{}{
				"config": map[string]interface{}{
					"debug": true,
				},
			},
			expectedErr: false,
		},
		{
			name:     "create nested value",
			jsonMap:  map[string]interface{}{},
			keyPath:  "new.path.value",
			newValue: "42",
			expected: map[string]interface{}{
				"new": map[string]interface{}{
					"path": map[string]interface{}{
						"value": 42,
					},
				},
			},
			expectedErr: false,
		},
		{
			name:        "invalid key path",
			jsonMap:     map[string]interface{}{},
			keyPath:     "",
			newValue:    "test",
			expected:    map[string]interface{}{},
			expectedErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := UpdateJSONValue(tt.jsonMap, tt.keyPath, tt.newValue)
			if (err != nil) != tt.expectedErr {
				t.Errorf("UpdateJSONValue() error = %v, expectedErr %v", err, tt.expectedErr)
				return
			}
			if !tt.expectedErr && !reflect.DeepEqual(tt.jsonMap, tt.expected) {
				t.Errorf("UpdateJSONValue() result = %v, want %v", tt.jsonMap, tt.expected)
			}
		})
	}
}
