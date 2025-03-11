package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"

	jsonpkg "github.com/blck-snwmn/hello-claudecode/json"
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
	if err := jsonpkg.UpdateJSONValue(jsonMap, keyPath, newValue); err != nil {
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
