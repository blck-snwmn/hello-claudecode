package json

import (
	"fmt"
	"strconv"
	"strings"
)

// UpdateJSONValue updates a value in a JSON object by key path
func UpdateJSONValue(jsonMap map[string]interface{}, keyPath, newValue string) error {
	// キーパスを分解（例: "config.debug" -> ["config", "debug"]）
	if keyPath == "" {
		return fmt.Errorf("invalid key path: empty string")
	}
	keys := ParseKeyPath(keyPath)
	if len(keys) == 0 {
		return fmt.Errorf("invalid key path: %s", keyPath)
	}

	// 値を適切な型に変換
	typedValue, err := ParseValue(newValue)
	if err != nil {
		return err
	}

	// 再帰的に深い階層のJSONオブジェクトを更新
	return SetNestedValue(jsonMap, keys, typedValue)
}

// ParseKeyPath splits a key path string into an array of keys
func ParseKeyPath(keyPath string) []string {
	// ドット区切りのキーパスを分解
	// 例: "config.debug" -> ["config", "debug"]
	// TODO: 配列インデックスのサポートを追加
	// 例: "features[0]" -> ["features", "0"]
	return strings.Split(keyPath, ".")
}

// ParseValue converts a string value to the appropriate type
func ParseValue(value string) (interface{}, error) {
	// 値の型に基づいて適切な型に変換
	switch value {
	case "true":
		return true, nil
	case "false":
		return false, nil
	case "null":
		return nil, nil
	default:
		// 数値の場合
		if i, err := strconv.Atoi(value); err == nil {
			return i, nil
		}
		if f, err := strconv.ParseFloat(value, 64); err == nil {
			return f, nil
		}
		// それ以外は文字列として扱う
		return value, nil
	}
}

// SetNestedValue sets a nested value in a JSON object
func SetNestedValue(current map[string]interface{}, keys []string, value interface{}) error {
	if len(keys) == 1 {
		// 最後のキーに達したら値を設定
		current[keys[0]] = value
		return nil
	}

	key := keys[0]
	restKeys := keys[1:]

	// 中間のオブジェクトを取得または作成
	next, ok := current[key]
	if !ok {
		// キーが存在しない場合は新しいマップを作成
		next = make(map[string]interface{})
		current[key] = next
	}

	// 次のレベルのマップに変換
	nextMap, ok := next.(map[string]interface{})
	if !ok {
		return fmt.Errorf("key '%s' is not an object", key)
	}

	// 残りのキーパスで再帰的に処理
	return SetNestedValue(nextMap, restKeys, value)
}
