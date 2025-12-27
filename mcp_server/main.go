package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// MCP Protocol Messages
type MCPRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

type MCPResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id"`
	Result  interface{} `json:"result,omitempty"`
	Error   *MCPError   `json:"error,omitempty"`
}

type MCPError struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// Tool definitions for MCP
type Tool struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	InputSchema interface{} `json:"inputSchema"`
}

type ListToolsResult struct {
	Tools []Tool `json:"tools"`
}

type CallToolParams struct {
	Name      string                 `json:"name"`
	Arguments map[string]interface{} `json:"arguments"`
}

type CallToolResult struct {
	Content []Content `json:"content"`
}

type Content struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

// Agent manifest structure (from agents/*.json)
type AgentManifest struct {
	ID               string                 `json:"id"`
	Name             string                 `json:"name"`
	Description      string                 `json:"description"`
	Version          string                 `json:"version"`
	Author           string                 `json:"author"`
	Capabilities     []string               `json:"capabilities"`
	Category         string                 `json:"category"`
	SupportedInputs  []string               `json:"supported_inputs"`
	SupportedOutputs []string               `json:"supported_outputs"`
	EntryPoint       string                 `json:"entry_point,omitempty"`
	DisplayNames     map[string]string      `json:"display_names,omitempty"`
	Metadata         map[string]interface{} `json:"metadata"`
}

// Universal MCP Server for AGNTCY
type MCPServer struct {
	agentsDir string
	agents    map[string]AgentManifest // cached loaded agents
}

func NewMCPServer() *MCPServer {
	// Find agents directory relative to current working directory
	// When run via 'go run', we need to find the project root
	wd, err := os.Getwd()
	if err != nil {
		log.Printf("Warning: cannot get working directory: %v", err)
		wd = "."
	}

	// Try to find agents directory by going up directories
	agentsDir := ""
	paths := []string{
		filepath.Join(wd, "..", "agents"),       // from mcp_server/
		filepath.Join(wd, "..", "..", "agents"), // from mcp_server/test/
		filepath.Join(wd, "agents"),             // from project root
	}

	for _, path := range paths {
		if _, err := os.Stat(path); err == nil {
			agentsDir = path
			break
		}
	}

	if agentsDir == "" {
		log.Printf("Warning: cannot find agents directory, tried: %v", paths)
		agentsDir = "../agents" // fallback
	}

	server := &MCPServer{
		agentsDir: agentsDir,
		agents:    make(map[string]AgentManifest),
	}

	// Load agents on initialization
	server.loadAgents()

	return server
}

// loadAgents - scans agents/ directory and loads manifests
func (s *MCPServer) loadAgents() {
	files, err := os.ReadDir(s.agentsDir)
	if err != nil {
		log.Printf("Warning: cannot read agents directory %s: %v", s.agentsDir, err)
		return
	}

	for _, file := range files {
		if !strings.HasSuffix(file.Name(), ".json") {
			continue
		}

		manifestPath := filepath.Join(s.agentsDir, file.Name())
		data, err := os.ReadFile(manifestPath)
		if err != nil {
			log.Printf("Warning: cannot read manifest %s: %v", manifestPath, err)
			continue
		}

		var manifest AgentManifest
		if err := json.Unmarshal(data, &manifest); err != nil {
			log.Printf("Warning: cannot parse manifest %s: %v", manifestPath, err)
			continue
		}

		s.agents[manifest.ID] = manifest
		log.Printf("Loaded agent: %s (%s)", manifest.Name, manifest.ID)
	}
}

func (s *MCPServer) HandleMessage(req MCPRequest) MCPResponse {
	switch req.Method {
	case "initialize":
		return s.handleInitialize(req.ID)
	case "tools/list":
		return s.handleListTools(req.ID)
	case "tools/call":
		return s.handleCallTool(req.ID, req.Params)
	default:
		return MCPResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &MCPError{
				Code:    -32601,
				Message: "Method not found",
			},
		}
	}
}

func (s *MCPServer) handleInitialize(id interface{}) MCPResponse {
	return MCPResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result: map[string]interface{}{
			"protocolVersion": "2024-11-05",
			"capabilities": map[string]interface{}{
				"tools": map[string]interface{}{},
			},
			"serverInfo": map[string]interface{}{
				"name":    "agncy-mcp-server",
				"version": "1.0.0",
			},
		},
	}
}

// handleListTools - dynamically creates tools from loaded agent manifests
func (s *MCPServer) handleListTools(id interface{}) MCPResponse {
	var tools []Tool

	for _, agent := range s.agents {
		// Create a tool for each capability of the agent
		for _, capability := range agent.Capabilities {
			tool := Tool{
				Name:        fmt.Sprintf("%s_%s", agent.ID, capability),
				Description: fmt.Sprintf("%s: %s", agent.Name, s.getCapabilityDescription(capability)),
				InputSchema: s.generateInputSchema(agent),
			}
			tools = append(tools, tool)
		}

		// Also create a main tool for the agent
		mainTool := Tool{
			Name:        agent.ID,
			Description: agent.Description,
			InputSchema: s.generateInputSchema(agent),
		}
		tools = append(tools, mainTool)
	}

	return MCPResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result: ListToolsResult{
			Tools: tools,
		},
	}
}

// getCapabilityDescription - returns human-readable description for capability
func (s *MCPServer) getCapabilityDescription(capability string) string {
	descriptions := map[string]string{
		"weather_analysis":         "Анализ текущей погоды",
		"temperature_advice":       "Рекомендации по одежде в зависимости от температуры",
		"wind_analysis":            "Анализ скорости и направления ветра",
		"activity_recommendations": "Рекомендации по активностям на основе погоды",
		"comfort_scoring":          "Расчет уровня комфорта погодных условий",
	}

	if desc, exists := descriptions[capability]; exists {
		return desc
	}
	return capability // fallback to capability name
}

// generateInputSchema - generates input schema based on agent manifest
func (s *MCPServer) generateInputSchema(agent AgentManifest) map[string]interface{} {
	properties := make(map[string]interface{})
	required := []string{}

	// Add location for weather agents
	if agent.Category == "weather" {
		properties["location"] = map[string]interface{}{
			"type":        "string",
			"description": "Город для анализа погоды (по умолчанию Москва)",
			"default":     "Moscow",
		}
	}

	// Add supported inputs from manifest
	for _, input := range agent.SupportedInputs {
		switch input {
		case "location_coordinates":
			properties["latitude"] = map[string]interface{}{
				"type":        "number",
				"description": "Широта (latitude)",
			}
			properties["longitude"] = map[string]interface{}{
				"type":        "number",
				"description": "Долгота (longitude)",
			}
			required = append(required, "latitude", "longitude")
		}
	}

	return map[string]interface{}{
		"type":       "object",
		"properties": properties,
		"required":   required,
	}
}

func (s *MCPServer) handleCallTool(id interface{}, params interface{}) MCPResponse {
	callParams, ok := params.(map[string]interface{})
	if !ok {
		return MCPResponse{
			JSONRPC: "2.0",
			ID:      id,
			Error: &MCPError{
				Code:    -32602,
				Message: "Invalid params",
			},
		}
	}

	toolName := callParams["name"].(string)
	arguments := callParams["arguments"].(map[string]interface{})

	// Find agent by tool name
	agent := s.findAgentByToolName(toolName)
	if agent == nil {
		return MCPResponse{
			JSONRPC: "2.0",
			ID:      id,
			Error: &MCPError{
				Code:    -32601,
				Message: fmt.Sprintf("Agent not found for tool: %s", toolName),
			},
		}
	}

	result, err := s.executeAgent(agent, arguments)
	if err != nil {
		return MCPResponse{
			JSONRPC: "2.0",
			ID:      id,
			Error: &MCPError{
				Code:    -32000,
				Message: err.Error(),
			},
		}
	}

	return MCPResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
	}
}

// findAgentByToolName - finds agent by tool name
func (s *MCPServer) findAgentByToolName(toolName string) *AgentManifest {
	// First, look for exact match by agent ID
	if agent, exists := s.agents[toolName]; exists {
		return &agent
	}

	// Look for capability match (format: agent_id_capability)
	for _, agent := range s.agents {
		for _, capability := range agent.Capabilities {
			expectedName := fmt.Sprintf("%s_%s", agent.ID, capability)
			if expectedName == toolName {
				return &agent
			}
		}
	}

	return nil
}

// executeAgent - executes agent via AGNTCY transport (request-id + input-file)
func (s *MCPServer) executeAgent(agent *AgentManifest, args map[string]interface{}) (CallToolResult, error) {
	// Prepare input data for the agent
	input := s.prepareAgentInput(agent, args)

	// Create temporary input file
	inputFile, err := s.createTempInputFile(input)
	if err != nil {
		return CallToolResult{}, fmt.Errorf("failed to create input file: %v", err)
	}
	defer os.Remove(inputFile)

	var output []byte
	requestID := fmt.Sprintf("mcp-%s-%d", agent.ID, time.Now().Unix())

	// Find agent executable relative to agents directory
	projectRoot := filepath.Dir(s.agentsDir)
	agentExecutable := filepath.Join(projectRoot, agent.ID) // default: use agent ID as executable name
	if agent.EntryPoint != "" {
		agentExecutable = filepath.Join(projectRoot, agent.EntryPoint)
	}

	cmd := exec.Command(agentExecutable,
		"-request-id", requestID,
		"-input-file", inputFile)

	output, err = cmd.Output()
	if err != nil {
		return CallToolResult{}, fmt.Errorf("failed to execute agent %s: %v", agent.Name, err)
	}

	// Parse the result (agents return JSON to stdout)
	var result map[string]interface{}
	if err := json.Unmarshal(output, &result); err != nil {
		return CallToolResult{}, fmt.Errorf("failed to parse agent %s output: %v", agent.Name, err)
	}

	// Format result for MCP
	resultText := s.formatAgentResult(agent, result)

	return CallToolResult{
		Content: []Content{
			{
				Type: "text",
				Text: resultText,
			},
		},
	}, nil
}

// prepareAgentInput - prepares input data for the agent
func (s *MCPServer) prepareAgentInput(agent *AgentManifest, args map[string]interface{}) map[string]interface{} {
	input := map[string]interface{}{
		"user_id": fmt.Sprintf("mcp-%s", agent.ID),
		"agent":   agent.ID,
	}

	// Add arguments from MCP call
	for key, value := range args {
		input[key] = value
	}

	return input
}

// createTempInputFile - creates temporary input file for agent
func (s *MCPServer) createTempInputFile(input map[string]interface{}) (string, error) {
	file, err := os.CreateTemp("", "mcp-agent-input-*.json")
	if err != nil {
		return "", err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	if err := encoder.Encode(input); err != nil {
		return "", err
	}

	return file.Name(), nil
}

// formatAgentResult - formats agent result for MCP
func (s *MCPServer) formatAgentResult(agent *AgentManifest, result map[string]interface{}) string {
	// Check if agent returns structured result with UI components (AGNTCY format)
	if ui, hasUI := result["ui"].(map[string]interface{}); hasUI {
		if _, hasComponents := ui["components"].([]interface{}); hasComponents {
			return s.formatUIResult(agent, result)
		}
	}

	// Check if agent returns simple data result
	if data, hasData := result["data"].(map[string]interface{}); hasData {
		return s.formatDataResult(agent, data)
	}

	// For structured data, format as key-value pairs
	if s.isStructuredData(result) {
		return s.formatStructuredData(agent, result)
	}

	// Generic format for other agents
	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return fmt.Sprintf("**Результат от агента %s:**\n```json\n%s\n```", agent.Name, resultJSON)
}

// formatUIResult - formats result with UI components (AGNTCY format)
func (s *MCPServer) formatUIResult(agent *AgentManifest, result map[string]interface{}) string {
	ui := result["ui"].(map[string]interface{})
	title := ui["title"].(string)

	output := fmt.Sprintf("## %s\n\n", title)

	if components, hasComponents := ui["components"].([]interface{}); hasComponents {
		for _, comp := range components {
			component := comp.(map[string]interface{})
			compType := component["type"].(string)

			switch compType {
			case "metric_display":
				icon := component["icon"].(string)
				label := component["label"].(string)
				value := component["value"]
				output += fmt.Sprintf("%s **%s:** %v\n\n", icon, label, value)

			case "progress_bar":
				label := component["label"].(string)
				value := component["value"]
				max := component["max"]
				output += fmt.Sprintf("📊 **%s:** %.1f/%v\n\n", label, value, max)

			case "recommendation_list":
				title := component["title"].(string)
				output += fmt.Sprintf("💡 **%s:**\n", title)
				if items, hasItems := component["items"].([]interface{}); hasItems {
					for _, item := range items {
						output += fmt.Sprintf("• %s\n", item)
					}
				}
				output += "\n"
			}
		}
	}

	return output
}

// formatDataResult - formats simple data results
func (s *MCPServer) formatDataResult(agent *AgentManifest, data map[string]interface{}) string {
	output := fmt.Sprintf("## Результат от агента %s\n\n", agent.Name)

	// Format key-value pairs
	for key, value := range data {
		switch v := value.(type) {
		case map[string]interface{}:
			if val, hasVal := v["value"]; hasVal {
				if unit, hasUnit := v["unit"]; hasUnit {
					output += fmt.Sprintf("**%s:** %v %s\n", key, val, unit)
				} else {
					output += fmt.Sprintf("**%s:** %v\n", key, val)
				}
			} else {
				output += fmt.Sprintf("**%s:** %v\n", key, v)
			}
		default:
			output += fmt.Sprintf("**%s:** %v\n", key, v)
		}
	}

	return output
}

// isStructuredData - checks if result contains structured data (has nested objects)
func (s *MCPServer) isStructuredData(result map[string]interface{}) bool {
	for _, value := range result {
		if _, ok := value.(map[string]interface{}); ok {
			return true
		}
	}
	return false
}

// formatStructuredData - formats structured data as key-value pairs
func (s *MCPServer) formatStructuredData(agent *AgentManifest, result map[string]interface{}) string {
	output := fmt.Sprintf("## Результат от агента %s\n\n", agent.Name)

	// Format each key-value pair
	for key, value := range result {
		// Use display name if available
		displayName := key
		if agent.DisplayNames != nil {
			if customName, exists := agent.DisplayNames[key]; exists {
				displayName = customName
			}
		}

		switch v := value.(type) {
		case map[string]interface{}:
			// Handle nested objects
			if val, hasVal := v["value"]; hasVal {
				if unit, hasUnit := v["unit"]; hasUnit {
					output += fmt.Sprintf("**%s:** %v %s\n", displayName, val, unit)
				} else {
					output += fmt.Sprintf("**%s:** %v\n", displayName, val)
				}
			} else {
				// Show nested object as JSON
				nestedJSON, _ := json.MarshalIndent(v, "", "  ")
				output += fmt.Sprintf("**%s:**\n```json\n%s\n```\n", displayName, nestedJSON)
			}
		default:
			output += fmt.Sprintf("**%s:** %v\n", displayName, v)
		}
	}

	return output
}

func main() {
	server := NewMCPServer()

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		var req MCPRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			log.Printf("Error parsing request: %v", err)
			continue
		}

		response := server.HandleMessage(req)

		responseBytes, err := json.Marshal(response)
		if err != nil {
			log.Printf("Error marshaling response: %v", err)
			continue
		}

		fmt.Printf("%s\n", responseBytes)
	}

	if err := scanner.Err(); err != nil {
		log.Printf("Error reading stdin: %v", err)
	}
}
