package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
)

// MCP Server helper structures and functions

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

