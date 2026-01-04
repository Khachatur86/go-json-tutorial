package main

import (
	"encoding/json"
	"fmt"
	"log"
)

// Урок 1: Базовое кодирование и декодирование JSON

func main() {
	fmt.Println("=== Урок 1: Базовое кодирование и декодирование JSON ===\n")

	// Пример 1: Кодирование простых типов данных
	fmt.Println("Пример 1: Кодирование простых типов данных")
	encodeSimpleTypes()

	// Пример 2: Декодирование JSON
	fmt.Println("\nПример 2: Декодирование JSON")
	decodeJSON()

	// Пример 3: Работа с массивами и слайсами
	fmt.Println("\nПример 3: Работа с массивами и слайсами")
	encodeDecodeArrays()

	// Пример 4: Работа с картами (maps)
	fmt.Println("\nПример 4: Работа с картами (maps)")
	encodeDecodeMaps()
}

// Пример 1: Кодирование простых типов данных
func encodeSimpleTypes() {
	// Кодирование строки
	str := "Привет, мир!"
	jsonStr, err := json.Marshal(str)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Строка: %s\n", str)
	fmt.Printf("JSON: %s\n", jsonStr)

	// Кодирование числа
	num := 42
	jsonNum, err := json.Marshal(num)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Число: %d\n", num)
	fmt.Printf("JSON: %s\n", jsonNum)

	// Кодирование булева значения
	flag := true
	jsonFlag, err := json.Marshal(flag)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Булево значение: %v\n", flag)
	fmt.Printf("JSON: %s\n", jsonFlag)
}

// Пример 2: Декодирование JSON
func decodeJSON() {
	// JSON строка
	jsonData := `"Привет, мир!"`
	var str string
	err := json.Unmarshal([]byte(jsonData), &str)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("JSON: %s\n", jsonData)
	fmt.Printf("Декодированная строка: %s\n", str)

	// JSON число
	jsonNum := `42`
	var num int
	err = json.Unmarshal([]byte(jsonNum), &num)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("JSON: %s\n", jsonNum)
	fmt.Printf("Декодированное число: %d\n", num)
}

// Пример 3: Работа с массивами и слайсами
func encodeDecodeArrays() {
	// Кодирование слайса
	numbers := []int{1, 2, 3, 4, 5}
	jsonNumbers, err := json.Marshal(numbers)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Слайс: %v\n", numbers)
	fmt.Printf("JSON: %s\n", jsonNumbers)

	// Декодирование JSON массива
	jsonArray := `[10, 20, 30, 40, 50]`
	var decodedNumbers []int
	err = json.Unmarshal([]byte(jsonArray), &decodedNumbers)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("JSON: %s\n", jsonArray)
	fmt.Printf("Декодированный слайс: %v\n", decodedNumbers)
}

// Пример 4: Работа с картами (maps)
func encodeDecodeMaps() {
	// Кодирование карты
	person := map[string]interface{}{
		"name":  "Иван",
		"age":   30,
		"city":  "Москва",
		"email": "ivan@example.com",
	}
	jsonPerson, err := json.Marshal(person)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Карта: %+v\n", person)
	fmt.Printf("JSON: %s\n", jsonPerson)

	// Декодирование JSON объекта
	jsonObject := `{"name":"Мария","age":25,"city":"Санкт-Петербург"}`
	var decodedPerson map[string]interface{}
	err = json.Unmarshal([]byte(jsonObject), &decodedPerson)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("JSON: %s\n", jsonObject)
	fmt.Printf("Декодированная карта: %+v\n", decodedPerson)
}
