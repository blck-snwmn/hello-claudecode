package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

//go:embed data.json
var content embed.FS

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run . [display|edit]")
		os.Exit(1)
	}

	command := os.Args[1]
	switch command {
	case "display":
		displayJSON()
	case "edit":
		if len(os.Args) < 4 {
			fmt.Println("Usage: go run . edit [key] [value]")
			fmt.Println("Example: go run . edit config.debug true")
			os.Exit(1)
		}
		editJSON(os.Args[2], os.Args[3])
	default:
		fmt.Printf("Unknown command: %s\n", command)
		fmt.Println("Available commands: display, edit")
		os.Exit(1)
	}
}

func displayJSON() {
	data, err := content.ReadFile("data.json")
	if err != nil {
		fmt.Printf("Error reading embedded JSON: %v\n", err)
		os.Exit(1)
	}

	// Pretty print JSON
	var jsonObj interface{}
	if err := json.Unmarshal(data, &jsonObj); err != nil {
		fmt.Printf("Error parsing JSON: %v\n", err)
		os.Exit(1)
	}

	prettyJSON, err := json.MarshalIndent(jsonObj, "", "  ")
	if err != nil {
		fmt.Printf("Error formatting JSON: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(string(prettyJSON))
}

func editJSON(keyPath, newValue string) {
	// 埋め込みJSONの読み込み
	data, err := content.ReadFile("data.json")
	if err != nil {
		fmt.Printf("Error reading embedded JSON: %v\n", err)
		os.Exit(1)
	}

	// JSONをマップに変換
	var jsonMap map[string]interface{}
	if err := json.Unmarshal(data, &jsonMap); err != nil {
		fmt.Printf("Error parsing JSON: %v\n", err)
		os.Exit(1)
	}

	// キーパスを処理して値を変更
	if err := updateJSONValue(jsonMap, keyPath, newValue); err != nil {
		fmt.Printf("Error updating JSON: %v\n", err)
		os.Exit(1)
	}

	// 変更したJSONを整形して表示
	updatedJSON, err := json.MarshalIndent(jsonMap, "", "  ")
	if err != nil {
		fmt.Printf("Error formatting JSON: %v\n", err)
		os.Exit(1)
	}

	// 変更後のJSONを表示
	fmt.Println("Updated JSON:")
	fmt.Println(string(updatedJSON))

	// 変更後のJSONをファイルに保存（埋め込みファイルは変更できないため）
	if err := os.WriteFile("updated_data.json", updatedJSON, 0644); err != nil {
		fmt.Printf("Error writing updated JSON to file: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Changes saved to updated_data.json")
}

func updateJSONValue(jsonMap map[string]interface{}, keyPath, newValue string) error {
	// キーパスを分解（例: "config.debug" -> ["config", "debug"]）
	keys := parseKeyPath(keyPath)
	if len(keys) == 0 {
		return fmt.Errorf("invalid key path: %s", keyPath)
	}

	// 値を適切な型に変換
	typedValue, err := parseValue(newValue)
	if err != nil {
		return err
	}

	// 再帰的に深い階層のJSONオブジェクトを更新
	return setNestedValue(jsonMap, keys, typedValue)
}

func parseKeyPath(keyPath string) []string {
	// ドット区切りのキーパスを分解
	// 例: "config.debug" -> ["config", "debug"]
	// TODO: 配列インデックスのサポートを追加
	// 例: "features[0]" -> ["features", "0"]
	return strings.Split(keyPath, ".")
}

func parseValue(value string) (interface{}, error) {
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

func setNestedValue(current map[string]interface{}, keys []string, value interface{}) error {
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
	return setNestedValue(nextMap, restKeys, value)
}
