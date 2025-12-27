package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io/ioutil"
	"os"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

func main() {
	// Парсим аргументы командной строки
	var requestID = flag.String("request-id", "", "ID запроса от AGNTCY")
	var inputFile = flag.String("input-file", "", "Файл с входными данными")
	flag.Parse()

	if *requestID == "" {
		// Режим регистрации: регистрируемся в etcd
		registerInEtcd()
		return
	}

	// Режим выполнения: выполняем задачу
	executeAgent(*requestID, *inputFile)
}

func registerInEtcd() {
	fmt.Println("🚀 Регистрация агента в etcd...")

	// Подключаемся к etcd
	cli, err := clientv3.New(clientv3.Config{
		Endpoints:   []string{"localhost:2379"},
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		fmt.Printf("❌ Ошибка подключения к etcd: %v\n", err)
		os.Exit(1)
	}
	defer cli.Close()

	// Читаем манифест
	manifestData, err := ioutil.ReadFile("./agents/weather-agent.json")
	if err != nil {
		fmt.Printf("❌ Ошибка чтения манифеста: %v\n", err)
		os.Exit(1)
	}

	var manifest map[string]interface{}
	if err := json.Unmarshal(manifestData, &manifest); err != nil {
		fmt.Printf("❌ Ошибка парсинга манифеста: %v\n", err)
		os.Exit(1)
	}

	// Получаем путь к executable
	execPath, err := os.Executable()
	if err != nil {
		fmt.Printf("❌ Ошибка получения пути к executable: %v\n", err)
		os.Exit(1)
	}

	// Создаем запись для etcd
	agentInfo := map[string]interface{}{
		"id":                manifest["id"],
		"name":              manifest["name"],
		"description":       manifest["description"],
		"type":              "executable",
		"executable_path":   execPath,
		"capabilities":      manifest["capabilities"],
		"version":           manifest["version"],
		"author":            manifest["author"],
		"category":          manifest["category"],
		"supported_inputs":  manifest["supported_inputs"],
		"supported_outputs": manifest["supported_outputs"],
		"metadata":          manifest["metadata"],
		"registered_at":     time.Now().Unix(),
		"health_status":     "healthy",
	}

	data, err := json.MarshalIndent(agentInfo, "", "  ")
	if err != nil {
		fmt.Printf("❌ Ошибка сериализации: %v\n", err)
		os.Exit(1)
	}

	// Создаем lease (автоматическое удаление при отключении)
	lease, err := cli.Grant(context.TODO(), 60) // 60 секунд TTL
	if err != nil {
		fmt.Printf("❌ Ошибка создания lease: %v\n", err)
		os.Exit(1)
	}

	// Регистрируем агента
	agentID := manifest["id"].(string)
	key := fmt.Sprintf("/agents/%s", agentID)

	_, err = cli.Put(context.TODO(), key, string(data),
		clientv3.WithLease(lease.ID))
	if err != nil {
		fmt.Printf("❌ Ошибка регистрации в etcd: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ Агент '%s' зарегистрирован в etcd как executable\n", agentID)
	fmt.Printf("🔑 Ключ: %s\n", key)
	fmt.Printf("📍 Executable: %s\n", execPath)
	fmt.Printf("🏷️  Capabilities: %v\n", manifest["capabilities"])

	// Продлеваем lease в фоне (keep-alive)
	ch, err := cli.KeepAlive(context.TODO(), lease.ID)
	if err != nil {
		fmt.Printf("❌ Ошибка запуска keep-alive: %v\n", err)
		os.Exit(1)
	}

	// Ждем keep-alive ответов или сигналов завершения
	go func() {
		for range ch {
			// Lease продлен
		}
	}()

	// Ждем сигнал завершения (в реальном агенте это будет демон)
	fmt.Println("🔄 Агент работает в режиме демона. Нажмите Ctrl+C для выхода.")

	select {} // Бесконечный цикл
}

func executeAgent(requestID, inputFile string) {
	// Тихий режим - не выводим ничего, кроме финального JSON

	// Читаем входные данные из файла
	var input map[string]interface{}
	if inputFile != "" {
		data, err := ioutil.ReadFile(inputFile)
		if err != nil {
			fmt.Printf("ERROR: Ошибка чтения входного файла: %v\n", err)
			os.Exit(1)
		}

		if err := json.Unmarshal(data, &input); err != nil {
			fmt.Printf("ERROR: Ошибка парсинга входных данных: %v\n", err)
			os.Exit(1)
		}
	} else {
		// Если файла нет, используем пустой input
		input = make(map[string]interface{})
	}

	// Выполняем агента
	agent := NewWeatherAgent()
	result, err := agent.Execute(input)
	if err != nil {
		fmt.Printf("ERROR: Ошибка выполнения агента: %v\n", err)
		os.Exit(1)
	}

	// Выводим результат в stdout (AGNTCY прочитает)
	output, err := json.Marshal(result)
	if err != nil {
		fmt.Printf("ERROR: Ошибка сериализации результата: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(string(output))
}
