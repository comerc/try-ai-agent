package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"time"
)

// WeatherResponse - структура для парсинга ответа API погоды
type WeatherResponse struct {
	Current struct {
		Temperature float64 `json:"temperature_2m"`
		WindSpeed   float64 `json:"wind_speed_10m"`
	} `json:"current"`
}

// WeatherAgent - агент анализа погоды
type WeatherAgent struct {
	ID   string
	Name string
}

// NewWeatherAgent создает нового агента погоды
func NewWeatherAgent() *WeatherAgent {
	return &WeatherAgent{
		ID:   "weather-analyzer",
		Name: "Агент анализа погоды",
	}
}

// GetID возвращает ID агента
func (wa *WeatherAgent) GetID() string {
	return wa.ID
}

// GetName возвращает имя агента
func (wa *WeatherAgent) GetName() string {
	return wa.Name
}

// Execute - выполняет логику агента погоды
func (wa *WeatherAgent) Execute(input map[string]interface{}) (map[string]interface{}, error) {
	// Получение данных о погоде
	data, err := wa.fetchWeatherData()
	if err != nil {
		return nil, fmt.Errorf("ошибка получения данных погоды: %v", err)
	}

	// Анализ погоды
	result := wa.analyzeWeather(data.Current.Temperature, data.Current.WindSpeed)

	return result, nil
}

// fetchWeatherData получает данные о погоде из API (с fallback на мок)
func (wa *WeatherAgent) fetchWeatherData() (*WeatherResponse, error) {
	url := "https://api.open-meteo.com/v1/forecast?latitude=55.75&longitude=37.62&current=temperature_2m,wind_speed_10m"

	resp, err := http.Get(url)
	if err != nil {
		// Fallback на мок данные для тестирования
		return &WeatherResponse{
			Current: struct {
				Temperature float64 `json:"temperature_2m"`
				WindSpeed   float64 `json:"wind_speed_10m"`
			}{
				Temperature: -1.5,
				WindSpeed:   5.4,
			},
		}, nil
	}
	defer resp.Body.Close()

	var data WeatherResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}

	return &data, nil
}

// analyzeWeather анализирует погодные данные и дает рекомендации (тихая версия для API)
func (wa *WeatherAgent) analyzeWeather(temperature, windSpeed float64) map[string]interface{} {
	// Анализ температуры
	var tempAdvice string
	switch {
	case temperature < -10:
		tempAdvice = "Очень холодно! Рекомендую теплую зимнюю одежду."
	case temperature < 0:
		tempAdvice = "Холодно. Наденьте куртку и шарф."
	case temperature < 10:
		tempAdvice = "Прохладно. Легкая куртка будет в самый раз."
	case temperature < 20:
		tempAdvice = "Комфортная температура. Можно выходить в легкой одежде."
	case temperature < 30:
		tempAdvice = "Тепло. Идеальная погода для прогулок!"
	default:
		tempAdvice = "Жарко! Не забудьте головной убор и воду."
	}

	// Анализ ветра
	var windAdvice string
	switch {
	case windSpeed < 5:
		windAdvice = "Легкий ветерок. Погода спокойная."
	case windSpeed < 15:
		windAdvice = "Умеренный ветер. Приятно, но держите прическу!"
	case windSpeed < 25:
		windAdvice = "Сильный ветер. Будьте осторожны на улице."
	default:
		windAdvice = "Очень сильный ветер! Лучше остаться дома."
	}

	// Общие рекомендации
	var activityAdvice string
	if temperature > 15 && windSpeed < 10 {
		activityAdvice = "Отличная погода для прогулки или спорта на улице!"
	} else if temperature < 5 || windSpeed > 20 {
		activityAdvice = "Лучше провести время в помещении с чашкой горячего напитка."
	} else {
		activityAdvice = "Погода нормальная для повседневных дел."
	}

	// Прогноз комфорта
	comfortScore := wa.calculateComfortScore(temperature, windSpeed)

	// Формируем результат
	result := map[string]interface{}{
		"temperature": map[string]interface{}{
			"value":  temperature,
			"unit":   "celsius",
			"advice": tempAdvice,
		},
		"wind": map[string]interface{}{
			"value":  windSpeed,
			"unit":   "km/h",
			"advice": windAdvice,
		},
		"activity_recommendation": activityAdvice,
		"comfort_score": map[string]interface{}{
			"value": comfortScore,
			"max":   10.0,
		},
		"timestamp": time.Now().Unix(),
	}

	return result
}

// calculateComfortScore рассчитывает уровень комфорта погоды
func (wa *WeatherAgent) calculateComfortScore(temperature, windSpeed float64) float64 {
	// Идеальная температура: 18-22°C
	tempScore := 10 - math.Abs(temperature-20)/2

	// Ветер влияет на комфорт (чем меньше ветер, тем лучше)
	windScore := 10 - windSpeed/2

	// Общий комфорт (среднее значение)
	comfort := (tempScore + windScore) / 2

	// Ограничиваем диапазон 0-10
	if comfort < 0 {
		comfort = 0
	}
	if comfort > 10 {
		comfort = 10
	}

	return comfort
}
