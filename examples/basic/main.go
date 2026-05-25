// cfgx/examples/basic/main.go
package main

import (
	"fmt"
	"log"

	"github.com/your-username/cfgx"
)

type AppConfig struct {
	Port    int    `json:"port" env:"APP_PORT" flag:"port" default:"8080"`
	DBHost  string `json:"db_host" env:"DB_HOST" flag:"db-host" default:"localhost"`
	IsDebug bool   `json:"debug" env:"DEBUG" flag:"debug" default:"false"`
}

func main() {
	var cfg AppConfig

	// Загружаем конфигурацию из файла config.json
	err := cfgx.Load(&cfg, "config.json")
	if err != nil {
		log.Fatalf("Error loading config: %v", err)
	}

	fmt.Println("--- Финальная конфигурация приложения ---")
	fmt.Printf("Порт: %d\n", cfg.Port)
	fmt.Printf("Хост Базы Данных: %s\n", cfg.DBHost)
	fmt.Printf("Режим отладки: %v\n", cfg.IsDebug)
}
