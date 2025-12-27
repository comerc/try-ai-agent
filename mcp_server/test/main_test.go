package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// TestMCPServerInitialization тестирует инициализацию MCP сервера
func TestMCPServerInitialization(t *testing.T) {
	server := startMCPServerForTest(t)
	defer server.kill()

	// Тестируем инициализацию
	resp := sendMCPRequestForTest(t, server, map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params":  map[string]interface{}{},
	})

	if resp["id"] != 1.0 {
		t.Errorf("Expected id 1, got %v", resp["id"])
	}

	serverInfo := resp["result"].(map[string]interface{})["serverInfo"].(map[string]interface{})
	if serverInfo["name"] != "agncy-mcp-server" {
		t.Errorf("Expected server name 'agncy-mcp-server', got %v", serverInfo["name"])
	}
}

// TestMCPServerToolsList тестирует получение списка инструментов
func TestMCPServerToolsList(t *testing.T) {
	server := startMCPServerForTest(t)
	defer server.kill()

	// Ждем загрузки агентов
	time.Sleep(200 * time.Millisecond)

	resp := sendMCPRequestForTest(t, server, map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      2,
		"method":  "tools/list",
	})

	tools := resp["result"].(map[string]interface{})["tools"].([]interface{})
	if len(tools) == 0 {
		t.Error("Expected at least one tool, got empty list")
	}

	// Проверяем, что есть инструмент weather-analyzer
	found := false
	for _, tool := range tools {
		toolMap := tool.(map[string]interface{})
		if toolMap["name"] == "weather-analyzer" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Expected to find 'weather-analyzer' tool")
	}
}

// TestMCPServerToolCall тестирует вызов инструмента
func TestMCPServerToolCall(t *testing.T) {
	server := startMCPServerForTest(t)
	defer server.kill()

	// Ждем загрузки агентов
	time.Sleep(200 * time.Millisecond)

	resp := sendMCPRequestForTest(t, server, map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      3,
		"method":  "tools/call",
		"params": map[string]interface{}{
			"name":      "weather-analyzer",
			"arguments": map[string]interface{}{},
		},
	})

	content := resp["result"].(map[string]interface{})["content"].([]interface{})
	if len(content) == 0 {
		t.Error("Expected content in tool call response")
	}

	textContent := content[0].(map[string]interface{})["text"].(string)
	if textContent == "" {
		t.Error("Expected non-empty text content")
	}

	// Проверяем, что результат содержит структурированные данные
	if !strings.Contains(textContent, "## Результат от агента") {
		t.Error("Expected agent result header in response")
	}
	if !strings.Contains(textContent, "Температура") {
		t.Error("Expected temperature display name in response")
	}
	if !strings.Contains(textContent, "Ветер") {
		t.Error("Expected wind display name in response")
	}
	if !strings.Contains(textContent, "Уровень комфорта") {
		t.Error("Expected comfort score display name in response")
	}
	if !strings.Contains(textContent, "Рекомендация по активности") {
		t.Error("Expected activity recommendation display name in response")
	}
}

// Helper functions for tests

func startMCPServerForTest(t *testing.T) *mcpServer {
	cmd := exec.Command("go", "run", "../main.go")
	cmd.Stderr = os.Stderr

	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatalf("Failed to create stdin pipe: %v", err)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("Failed to create stdout pipe: %v", err)
	}

	if err := cmd.Start(); err != nil {
		t.Fatalf("Failed to start MCP server: %v", err)
	}

	scanner := bufio.NewScanner(stdout)

	return &mcpServer{
		cmd:    cmd,
		stdin:  stdin,
		stdout: scanner,
	}
}

func sendMCPRequestForTest(t *testing.T, server *mcpServer, req map[string]interface{}) map[string]interface{} {
	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("Failed to marshal request: %v", err)
	}

	_, err = fmt.Fprintf(server.stdin, "%s\n", data)
	if err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}

	// Read response
	if !server.stdout.Scan() {
		t.Fatal("No response received")
	}

	line := server.stdout.Text()
	var resp map[string]interface{}
	if err := json.Unmarshal([]byte(line), &resp); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	return resp
}
