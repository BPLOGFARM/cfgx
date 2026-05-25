// cfgx/cfgx.go
package cfgx

import (
	"encoding/json"
	"flag"
	"os"
	"reflect"
	"strconv"
)

// Load заполняет структуру данными из флагов, ENV, JSON файла и дефолтов
func Load(cfg interface{}, configPath string) error {
	v := reflect.ValueOf(cfg).Elem()
	t := v.Type()

	// 1. Читаем JSON файл (самый низкий приоритет)
	if configPath != "" {
		file, err := os.Open(configPath)
		if err == nil {
			defer file.Close()
			_ = json.NewDecoder(file).Decode(cfg)
		}
	}

	// 2. Проходим по полям структуры для обработки ENV и флагов
	for i := 0; i < t.NumField(); i++ {
		field := v.Field(i)
		fieldType := t.Field(i)

		envName := fieldType.Tag.Get("env")
		flagName := fieldType.Tag.Get("flag")
		defaultVal := fieldType.Tag.Get("default")

		var val string

		// Приоритет 1: Флаги командной строки
		if flagName != "" {
			// Проверяем, не был ли флаг уже объявлен, чтобы избежать паники Go
			if flag.Lookup(flagName) == nil {
				flag.String(flagName, "", "")
			}
			flag.Parse()

			// Ищем значение флага среди переданных аргументов
			flag.Visit(func(f *flag.Flag) {
				if f.Name == flagName {
					val = f.Value.String()
				}
			})
		}

		// Приоритет 2: Переменные окружения (если флаг пустой)
		if val == "" && envName != "" {
			if envVal, ok := os.LookupEnv(envName); ok {
				val = envVal
			}
		}

		// Приоритет 3: Дефолтное значение (если поле всё еще пустое)
		if val == "" && field.IsZero() && defaultVal != "" {
			val = defaultVal
		}

		// Записываем финальное значение в поле структуры
		if val != "" {
			setField(field, val)
		}
	}
	return nil
}

func setField(field reflect.Value, value string) {
	switch field.Kind() {
	case reflect.String:
		field.SetString(value)
	case reflect.Int:
		i, _ := strconv.Atoi(value)
		field.SetInt(int64(i))
	case reflect.Bool:
		b, _ := strconv.ParseBool(value)
		field.SetBool(b)
	}
}
