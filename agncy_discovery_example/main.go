// Пример того, как AGNTCY может обнаруживать и использовать агентов
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

type AgentInfo struct {
	ID             string                 `json:"id"`
	Name           string                 `json:"name"`
	Type           string                 `json:"type"`
	ExecutablePath string                 `json:"executable_path"`
	Capabilities   []string               `json:"capabilities"`
	HealthStatus   string                 `json:"health_status"`
	Metadata       map[string]interface{} `json:"metadata"`
}

// AGNTCY: Обнаружение агентов
func discoverAgents() ([]AgentInfo, error) {
	cli, err := clientv3.New(clientv3.Config{
		Endpoints:   []string{"localhost:2379"},
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		return nil, err
	}
	defer cli.Close()

	// Получаем всех агентов из etcd
	resp, err := cli.Get(context.TODO(), "/agents/", clientv3.WithPrefix())
	if err != nil {
		return nil, err
	}

	var agents []AgentInfo
	for _, kv := range resp.Kvs {
		var agent AgentInfo
		if err := json.Unmarshal(kv.Value, &agent); err != nil {
			continue
		}
		agents = append(agents, agent)
	}

	return agents, nil
}

// AGNTCY: Выполнение агента
func executeAgent(agent AgentInfo, requestID string, input map[string]interface{}) (map[string]interface{}, error) {
	// Создаем временный файл с входными данными
	inputFile := fmt.Sprintf("/tmp/agent_input_%s.json", requestID)
	inputData, _ := json.Marshal(input)

	if err := ioutil.WriteFile(inputFile, inputData, 0644); err != nil {
		return nil, err
	}
	defer os.Remove(inputFile)

	// Запускаем агента как executable
	cmd := exec.Command(agent.ExecutablePath,
		"-request-id", requestID,
		"-input-file", inputFile)

	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	// Парсим результат
	var result map[string]interface{}
	if err := json.Unmarshal(output, &result); err != nil {
		return nil, err
	}

	return result, nil
}

// AGNTCY: Поиск агента по capability
func findAgentByCapability(capability string) (*AgentInfo, error) {
	agents, err := discoverAgents()
	if err != nil {
		return nil, err
	}

	for _, agent := range agents {
		for _, cap := range agent.Capabilities {
			if cap == capability {
				return &agent, nil
			}
		}
	}

	return nil, fmt.Errorf("агент с capability '%s' не найден", capability)
}

// Пример использования AGNTCY
func main() {
	fmt.Println("🤖 AGNTCY: Поиск и выполнение агентов")

	// 1. Обнаруживаем всех агентов
	fmt.Println("\n1️⃣ Обнаружение агентов:")
	agents, err := discoverAgents()
	if err != nil {
		fmt.Printf("❌ Ошибка: %v\n", err)
		return
	}

	for i, agent := range agents {
		fmt.Printf("   %d. %s (%s) - %v\n", i+1, agent.Name, agent.ID, agent.Capabilities)
	}

	// 2. Ищем агента по capability
	fmt.Println("\n2️⃣ Поиск агента по capability 'weather_analysis':")
	weatherAgent, err := findAgentByCapability("weather_analysis")
	if err != nil {
		fmt.Printf("❌ Ошибка: %v\n", err)
		return
	}
	fmt.Printf("   Найден: %s (%s)\n", weatherAgent.Name, weatherAgent.ID)

	// 3. Выполняем агента
	fmt.Println("\n3️⃣ Выполнение агента:")
	requestID := fmt.Sprintf("agncy-%d", time.Now().Unix())
	input := map[string]interface{}{
		"location": "Moscow",
		"user_id":  "user123",
	}

	result, err := executeAgent(*weatherAgent, requestID, input)
	if err != nil {
		fmt.Printf("❌ Ошибка выполнения: %v\n", err)
		return
	}

	fmt.Println("✅ Результат:")
	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(resultJSON))
}


