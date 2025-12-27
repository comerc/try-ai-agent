# 🤖 AI Agent Discovery System

**Универсальная система discovery агентов** - поддерживает **три подхода одновременно** для максимальной совместимости:

## 🏗️ Архитектура

```
AGNTCY (внешняя система)
    ↓ может использовать ЛЮБОЙ подход или их комбинацию:

1. 📋 MANIFEST-BASED ── сканирует agents/ директорию
   ↓ находит weather-agent.json
   ↓ выполняет entry_point

2. 🔌 ETCD REGISTRY ── запрашивает /agents/
   ↓ получает executable_path
   ↓ запускает процесс

3. ⚡ EXECUTABLE ── прямое выполнение бинарника
   ↓ агент возвращает JSON результат

Агент поддерживает ВСЕ три подхода для универсальности!
```

## 🎯 **Три подхода к discovery агентов:**

### 1️⃣ **📋 Manifest-based Discovery**

**Пассивное обнаружение через файлы**

- AGNTCY сканирует директорию `agents/`
- Читает декларативные JSON манифесты
- Выполняет `entry_point` из манифеста

```json
// agents/weather-agent.json
{
  "id": "weather-analyzer",
  "capabilities": ["weather_analysis"],
  "entry_point": "./main"
}
```

**Когда использовать:** Для простых систем без центрального registry

### 2️⃣ **🔌 etcd Service Registry**

**Активная регистрация в централизованном хранилище**

- Агенты сами регистрируются в etcd при запуске
- Хранят метаданные + executable путь
- AGNTCY находит агентов через service discovery

```bash
# Агент регистрируется сам
etcdctl put /agents/weather-analyzer '{...metadata...}'

# AGNTCY находит
etcdctl get /agents/
```

**Когда использовать:** Для распределенных систем с service discovery

### 3️⃣ **⚡ Executable Processes**

**Изоляция через отдельные процессы**

- Агенты выполняются как независимые процессы
- AGNTCY запускает executable с аргументами
- Результат возвращается в stdout как JSON

```bash
# AGNTCY выполняет
./weather-agent -request-id=123 -input-file=data.json

# Агент возвращает
{"temperature": -1.5, "advice": "Холодно"}
```

**Когда использовать:** Для изоляции, масштабируемости, надежности

## 🚀 Быстрый старт - три способа использования

### **Способ 1: Manifest-based (самый простой)**

```bash
# AGNTCY сканирует директорию и находит манифесты
ls agents/*.json

# Выполняет агента на основе entry_point из JSON
go run . -request-id=test -input-file=input.json
```

### **Способ 2: etcd Registry (для распределенных систем)**

```bash
# 1. Запустить etcd
etcd

# 2. Агент регистрируется сам при запуске
go run .  # работает как демон, пишет в etcd

# 3. AGNTCY находит через etcd
etcdctl get /agents/weather-analyzer
```

### **Способ 3: Executable (прямое выполнение)**

```bash
# Сборка исполняемого файла
go build -o weather-agent

# AGNTCY выполняет напрямую
./weather-agent -request-id=req-123 -input-file=input.json
```

### **Комбинированный подход (рекомендуется):**

```bash
# 1. etcd для discovery + manifest для метаданных + executable для выполнения
etcd  # запустить registry

# 2. Агент регистрируется и может выполняться
go run .                    # регистрация в etcd
go run . -request-id=test   # выполнение по запросу

# 3. AGNTCY использует все три подхода
go run agncy_discovery_example/main.go  # демонстрация
```

## 🎯 Как AGNTCY использует агента

AGNTCY может выбрать **любой подход** или их комбинацию:

### **Вариант A: Manifest-based**

```go
// Сканирование директории
files := filepath.Glob("agents/*.json")
for _, file := range files {
    manifest := readManifest(file)
    if hasCapability(manifest, "weather_analysis") {
        result := executeEntryPoint(manifest.entry_point, input)
    }
}
```

### **Вариант B: etcd Registry**

```go
// Запрос к etcd
agents := discoverAgentsFromEtcd()
weatherAgent := findAgentByCapability("weather_analysis")
result := executeAgent(weatherAgent.executable_path, "req-123", input)
```

### **Вариант C: Прямое выполнение**

```go
// Прямой запуск executable
result := exec.Command("./weather-agent",
    "-request-id", "req-123",
    "-input-file", "input.json").Output()
```

### **Вариант D: Комбинированный**

```go
// 1. etcd для discovery
agent := etcd.Get("/agents/weather-analyzer")

// 2. Manifest для дополнительной информации
manifest := readManifest("agents/weather-agent.json")

// 3. Executable для выполнения
result := exec.Command(agent.executable_path, args...).Output()
```

## 📋 Manifest структура

```json
{
  "id": "weather-analyzer",
  "name": "Агент анализа погоды",
  "capabilities": ["weather_analysis", "temperature_advice"],
  "category": "weather",
  "supported_inputs": ["location_coordinates"],
  "supported_outputs": ["weather_data", "recommendations"],
  "metadata": {
    "data_source": "open-meteo-api"
  }
}
```

## 🔧 API агента

### Режим регистрации

```bash
./weather-agent  # регистрируется в etcd как демон
```

### Режим выполнения

```bash
./weather-agent -request-id=ID -input-file=FILE
```

**Вывод:** Чистый JSON в stdout

```json
{
  "temperature": { "value": -1.5, "advice": "Холодно" },
  "wind": { "value": 5.4, "advice": "Умеренный ветер" },
  "activity_recommendation": "Лучше в помещении",
  "comfort_score": { "value": 3.2, "max": 10 }
}
```

**Примечание:** Агент может возвращать AG-UI компоненты вместо RAW данных для интеграции с современными интерфейсами.

## 🎯 Преимущества универсальной системы

✅ **Универсальность** - поддержка трех подходов одновременно
✅ **0 boilerplate** - чистый код без инфраструктуры discovery
✅ **Максимальная совместимость** - работает с любой AGNTCY
✅ **Изоляция** - каждый агент в отдельном процессе
✅ **Масштабируемость** - от простых скриптов до enterprise систем
✅ **Надежность** - lease в etcd, fallback на manifest

## 🔍 Сравнение подходов

| Подход                           | Код        | Ресурсы    | Масштабируемость | Boilerplate | Универсальность |
| -------------------------------- | ---------- | ---------- | ---------------- | ----------- | --------------- |
| **Manifest + etcd + Executable** | ⭐⭐⭐⭐⭐ | 🟢 Минимум | 🟢 Высокая       | 🟢 Нет      | 🟢 Максимальная |
| **Только Manifest**              | ⭐⭐⭐⭐⭐ | 🟢 Минимум | 🟡 Средняя       | 🟢 Нет      | 🟡 Средняя      |
| **Только etcd**                  | ⭐⭐⭐⭐   | 🟢 Минимум | 🟢 Высокая       | 🟢 Нет      | 🟡 Средняя      |
| **Discovery boilerplate**        | ⭐⭐       | 🟢 Минимум | 🟡 Средняя       | 🔴 Много    | 🔴 Низкая       |
| **Plugin system**                | ⭐⭐⭐     | 🟡 Средние | 🟡 Средняя       | 🟡 Средне   | 🟡 Средняя      |
| **REST API**                     | ⭐⭐⭐⭐   | 🔴 Много   | 🟢 Высокая       | 🟡 Средне   | 🟡 Средняя      |

## 🚀 Запуск демонстрации

```bash
# В одном терминале - etcd
etcd

# Во втором терминале - регистрация агента
go build -o weather-agent
./weather-agent  # работает как демон, регистрируется в etcd

# В третьем терминале - AGNTCY discovery (см. ниже)
```

## 🎉 Результат

**AGNTCY может использовать агента ТРЕМЯ способами одновременно:**

### **Способ 1: Через etcd Registry**

```bash
# Агент сам зарегистрировался в etcd
etcdctl get /agents/weather-analyzer
# AGNTCY находит и выполняет
```

### **Способ 2: Через Manifest**

```bash
# AGNTCY сканирует agents/ директорию
cat agents/weather-agent.json
# Выполняет entry_point из манифеста
```

### **Способ 3: Прямое выполнение**

```bash
# AGNTCY запускает executable напрямую
./weather-agent -request-id=test
# Получает чистый JSON результат
```

## 🚀 **Демонстрация всех подходов:**

```bash
# 1. Manifest-based
go run . -request-id=demo

# 2. etcd registry (после регистрации)
etcdctl get /agents/

# 3. AGNTCY discovery
go run agncy_discovery_example/main.go
```

**Система поддерживает ВСЕ три подхода для максимальной универсальности!** 🎯

## 🤖 **AI интеграция: MCP Server**

**MCP Server является полноценной AGNTCY платформой для AI:**

- ✅ **Автоматическое discovery** - сканирует `agents/` при запуске
- ✅ **Динамические инструменты** - создает инструменты на лету из манифестов
- ✅ **Универсальность** - работает с любым агентом через `entry_point`
- ✅ **"On demand"** - вызывается по запросу от AI моделей через MCP

### **Запуск MCP Server:**

```bash
# Перейти в директорию проекта
cd /Users/aka/code/try-ai-agent

# Запустить MCP сервер (работает как демон)
go run mcp_server/main.go
```

### **Интеграция с AI (Cursor, Claude и др.):**

Добавьте в настройки:

```json
{
  "mcp": {
    "servers": {
      "agncy": {
        "command": "go",
        "args": ["run", "./mcp_server/main.go"],
        "cwd": "/Users/aka/code/try-ai-agent"
      }
    }
  }
}
```

### **Доступные инструменты:**

После запуска MCP сервер автоматически создаст инструменты:

- `weather-analyzer` - основной инструмент погоды
- `weather-analyzer_weather_analysis` - анализ погоды
- `weather-analyzer_temperature_advice` - советы по температуре
- `weather-analyzer_wind_analysis` - анализ ветра
- `weather-analyzer_activity_recommendations` - рекомендации по активности
- `weather-analyzer_comfort_scoring` - расчет комфорта

### **Тестирование:**

```bash
# Автоматические тесты (Go testing framework)
cd mcp_server/test && go test -v

# Интерактивное тестирование
cd mcp_server/test && ./run_interactive.sh
```

### **Результаты с дисплейными именами:**

> TODO: JSON-LD

MCP сервер использует `display_names` из манифеста агента для красивого отображения:

```json
// agents/weather-agent.json
"display_names": {
  "temperature": "Температура",
  "wind": "Ветер",
  "comfort_score": "Уровень комфорта"
}
```

Результат:

```
## Результат от агента Агент анализа погоды

**Температура:** -1.9 celsius
**Ветер:** 4.3 km/h
**Уровень комфорта:** 3.45
**Рекомендация по активности:** Лучше провести время в помещении...
```

**Manifest-based подход поддерживает прямую AI интеграцию:**

```bash
# 1. Запустить MCP сервер (автоматически обнаруживает агентов из манифестов)
go run mcp_server/main.go

# 2. AI модель (Cursor, Claude и др.) подключается через MCP протокол
# Инструменты создаются динамически из agents/*.json

# 3. Пример вызова:
# AI: "Какая погода в Москве?"
# MCP Server → weather-agent → красиво отформатированный результат
```
