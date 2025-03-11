package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestDisplayCommand tests the display command of the CLI
func TestDisplayCommand(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	// ビルド
	tempDir := t.TempDir()
	exePath := filepath.Join(tempDir, "jsonapp")

	buildCmd := exec.Command("go", "build", "-o", exePath)
	if err := buildCmd.Run(); err != nil {
		t.Fatalf("Failed to build application: %v", err)
	}

	// displayコマンドのテスト
	cmd := exec.Command(exePath, "display")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("Command failed: %v", err)
	}

	output := out.String()
	// 期待される出力のチェック
	expectedFields := []string{
		"name", "version", "description", "config", "features", "metadata",
	}

	for _, field := range expectedFields {
		if !strings.Contains(output, field) {
			t.Errorf("Expected output to contain %q, but it didn't", field)
		}
	}
}

// TestEditCommand tests the edit command of the CLI
func TestEditCommand(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	// ビルド
	tempDir := t.TempDir()
	exePath := filepath.Join(tempDir, "jsonapp")

	buildCmd := exec.Command("go", "build", "-o", exePath)
	if err := buildCmd.Run(); err != nil {
		t.Fatalf("Failed to build application: %v", err)
	}

	// 元のディレクトリを保存
	originalWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get current directory: %v", err)
	}

	// テスト用ディレクトリへ移動
	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("Failed to change to temp directory: %v", err)
	}
	defer func() {
		if err := os.Chdir(originalWD); err != nil {
			t.Errorf("Failed to return to original directory: %v", err)
		}
	}() // テスト終了後に元のディレクトリに戻る

	// editコマンドのテスト
	cmd := exec.Command(exePath, "edit", "name", "modified-name")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("Command failed: %v", err)
	}

	output := out.String()
	// 期待される出力のチェック
	if !strings.Contains(output, "modified-name") {
		t.Errorf("Expected output to contain the modified name, but it didn't")
	}
	if !strings.Contains(output, "Changes saved to updated_data.json") {
		t.Errorf("Expected output to mention the saved file, but it didn't")
	}

	// 保存されたファイルの検証
	fileContent, err := os.ReadFile("updated_data.json")
	if err != nil {
		t.Fatalf("Failed to read updated file: %v", err)
	}

	if !strings.Contains(string(fileContent), "modified-name") {
		t.Errorf("Expected updated file to contain the modified name, but it didn't")
	}
}

// TestInvalidCommand tests the behavior with an invalid command
func TestInvalidCommand(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	// ビルド
	tempDir := t.TempDir()
	exePath := filepath.Join(tempDir, "jsonapp")

	buildCmd := exec.Command("go", "build", "-o", exePath)
	if err := buildCmd.Run(); err != nil {
		t.Fatalf("Failed to build application: %v", err)
	}

	// 無効なコマンドのテスト
	cmd := exec.Command(exePath, "invalid")
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()

	// コマンドはエラーで終了するはず
	if err == nil {
		t.Errorf("Expected command to fail with invalid argument, but it succeeded")
	}

	output := out.String()
	// エラーメッセージのチェック
	if !strings.Contains(output, "Unknown command:") {
		t.Errorf("Expected error message about unknown command, but got: %s", output)
	}
	if !strings.Contains(output, "Available commands:") {
		t.Errorf("Expected output to list available commands, but it didn't")
	}
}
