#!/bin/bash

echo "🚀 Запуск интерактивного тестирования MCP сервера..."
echo "Нажмите Ctrl+C для выхода"

# Создаем простой интерактивный скрипт на Go
cat > /tmp/interactive.go << 'EOF'
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
)

type mcpServer struct {
	cmd    *exec.Cmd
	stdin  io.Writer
	stdout *bufio.Scanner
}

func (s *mcpServer) kill() {
	if s.cmd != nil && s.cmd.Process != nil {
		s.cmd.Process.Kill()
		s.cmd.Wait()
	}
}

func startMCPServer() *mcpServer {
	cmd := exec.Command("go", "run", "../main.go")
	cmd.Stderr = os.Stderr

	stdin, err := cmd.StdinPipe()
	if err != nil {
		panic(fmt.Sprintf("Failed to create stdin pipe: %v", err))
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		panic(fmt.Sprintf("Failed to create stdout pipe: %v", err))
	}

	if err := cmd.Start(); err != nil {
		panic(fmt.Sprintf("Failed to start MCP server: %v", err))
	}

	scanner := bufio.NewScanner(stdout)

	return &mcpServer{
		cmd:    cmd,
		stdin:  stdin,
		stdout: scanner,
	}
}

func sendMCPRequest(server *mcpServer, req map[string]interface{}) map[string]interface{} {
	data, _ := json.Marshal(req)
	fmt.Fprintf(server.stdin, "%s\n", data)

	if !server.stdout.Scan() {
		panic("No response received")
	}

	line := server.stdout.Text()
	var resp map[string]interface{}
	json.Unmarshal([]byte(line), &resp)

	return resp
}

func printResponse(resp map[string]interface{}) {
	pretty, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Println(string(pretty))
}

func main() {
	fmt.Println("🚀 Запуск интерактивного тестирования MCP сервера...")

	server := startMCPServer()
	defer server.kill()

	// 1. Инициализация
	fmt.Println("\n1️⃣ Initialize")
	resp := sendMCPRequest(server, map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params":  map[string]interface{}{},
	})
	printResponse(resp)

	// 2. Получение списка инструментов
	fmt.Println("\n2️⃣ List tools")
	time.Sleep(200 * time.Millisecond) // Ждем загрузки агентов
	resp = sendMCPRequest(server, map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      2,
		"method":  "tools/list",
	})
	printResponse(resp)

	// 3. Вызов основного инструмента погоды
	fmt.Println("\n3️⃣ Call weather-analyzer")
	resp = sendMCPRequest(server, map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      3,
		"method":  "tools/call",
		"params": map[string]interface{}{
			"name":      "weather-analyzer",
			"arguments": map[string]interface{}{},
		},
	})
	printResponse(resp)

	// 4. Вызов инструмента конкретной capability
	fmt.Println("\n4️⃣ Call weather_analysis capability")
	resp = sendMCPRequest(server, map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      4,
		"method":  "tools/call",
		"params": map[string]interface{}{
			"name":      "weather-analyzer_weather_analysis",
			"arguments": map[string]interface{}{},
		},
	})
	printResponse(resp)

	fmt.Println("\n✅ Интерактивное тестирование завершено")
	server.kill()
}
EOF

# Запускаем интерактивный тест
go run /tmp/interactive.go < /dev/null
