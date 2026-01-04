package main

import (
	"encoding/json"
	"fmt"
	"log"
)

// Урок 2: Работа со структурами и тегами JSON

func main() {
	fmt.Println("=== Урок 2: Работа со структурами и тегами JSON ===\n")

	// Пример 1: Базовое использование структур
	fmt.Println("Пример 1: Базовое использование структур")
	basicStructExample()

	// Пример 2: Использование тегов json
	fmt.Println("\nПример 2: Использование тегов json")
	jsonTagsExample()

	// Пример 3: Игнорирование полей
	fmt.Println("\nПример 3: Игнорирование полей")
	ignoreFieldsExample()

	// Пример 4: Обработка отсутствующих полей
	fmt.Println("\nПример 4: Обработка отсутствующих полей")
	missingFieldsExample()

	// Пример 5: Вложенные структуры
	fmt.Println("\nПример 5: Вложенные структуры")
	nestedStructsExample()
}

// Пример 1: Базовое использование структур
func basicStructExample() {
	// Определение структуры
	type Person struct {
		Name string
		Age  int
		City string
	}

	// Создание экземпляра
	person := Person{
		Name: "Алексей",
		Age:  28,
		City: "Казань",
	}

	// Кодирование в JSON
	jsonData, err := json.Marshal(person)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Структура: %+v\n", person)
	fmt.Printf("JSON: %s\n", jsonData)

	// Декодирование из JSON
	jsonStr := `{"Name":"Елена","Age":32,"City":"Новосибирск"}`
	var decodedPerson Person
	err = json.Unmarshal([]byte(jsonStr), &decodedPerson)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("JSON: %s\n", jsonStr)
	fmt.Printf("Декодированная структура: %+v\n", decodedPerson)
}

// Пример 2: Использование тегов json
func jsonTagsExample() {
	// Структура с тегами json для кастомных имен полей
	type User struct {
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Email     string `json:"email"`
		Age       int    `json:"age"`
	}

	user := User{
		FirstName: "Дмитрий",
		LastName:  "Петров",
		Email:     "dmitry@example.com",
		Age:       35,
	}

	jsonData, err := json.Marshal(user)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Структура: %+v\n", user)
	fmt.Printf("JSON (с кастомными именами): %s\n", jsonData)

	// Декодирование с кастомными именами
	jsonStr := `{"first_name":"Анна","last_name":"Смирнова","email":"anna@example.com","age":27}`
	var decodedUser User
	err = json.Unmarshal([]byte(jsonStr), &decodedUser)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("JSON: %s\n", jsonStr)
	fmt.Printf("Декодированная структура: %+v\n", decodedUser)
}

// Пример 3: Игнорирование полей
func ignoreFieldsExample() {
	// Структура с игнорируемым полем (используется тег `json:"-"`)
	type Account struct {
		Username string `json:"username"`
		Password string `json:"-"` // Это поле не будет включено в JSON
		Email    string `json:"email"`
		Balance  float64 `json:"balance"`
	}

	account := Account{
		Username: "user123",
		Password: "secret123", // Это поле не попадет в JSON
		Email:    "user@example.com",
		Balance:  1000.50,
	}

	jsonData, err := json.Marshal(account)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Структура: %+v\n", account)
	fmt.Printf("JSON (без пароля): %s\n", jsonData)
	fmt.Println("Обратите внимание: поле Password не включено в JSON!")
}

// Пример 4: Обработка отсутствующих полей
func missingFieldsExample() {
	type Product struct {
		Name     string  `json:"name"`
		Price    float64 `json:"price"`
		Category string  `json:"category,omitempty"` // omitempty - пропустить если пустое
		InStock  bool    `json:"in_stock"`
	}

	// Продукт с категорией
	product1 := Product{
		Name:     "Ноутбук",
		Price:    50000.0,
		Category: "Электроника",
		InStock:  true,
	}
	json1, _ := json.Marshal(product1)
	fmt.Printf("Продукт с категорией: %s\n", json1)

	// Продукт без категории (пустая строка)
	product2 := Product{
		Name:     "Стол",
		Price:    5000.0,
		Category: "", // Пустая строка - поле будет пропущено
		InStock:  true,
	}
	json2, _ := json.Marshal(product2)
	fmt.Printf("Продукт без категории: %s\n", json2)

	// Декодирование с отсутствующими полями
	jsonStr := `{"name":"Стул","price":2000.0,"in_stock":true}`
	var product Product
	err := json.Unmarshal([]byte(jsonStr), &product)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("JSON без категории: %s\n", jsonStr)
	fmt.Printf("Декодированный продукт: %+v\n", product)
	fmt.Printf("Категория (по умолчанию): '%s'\n", product.Category)
}

// Пример 5: Вложенные структуры
func nestedStructsExample() {
	// Вложенная структура для адреса
	type Address struct {
		Street  string `json:"street"`
		City    string `json:"city"`
		ZipCode string `json:"zip_code"`
	}

	// Основная структура с вложенной
	type Employee struct {
		ID      int     `json:"id"`
		Name    string  `json:"name"`
		Address Address `json:"address"`
		Salary  float64 `json:"salary"`
	}

	employee := Employee{
		ID:   1,
		Name: "Сергей Иванов",
		Address: Address{
			Street:  "Ленина, 10",
			City:    "Екатеринбург",
			ZipCode: "620000",
		},
		Salary: 75000.0,
	}

	jsonData, err := json.Marshal(employee)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Структура с вложенными данными: %+v\n", employee)
	fmt.Printf("JSON: %s\n", jsonData)

	// Декодирование вложенной структуры
	jsonStr := `{"id":2,"name":"Ольга Соколова","address":{"street":"Пушкина, 5","city":"Краснодар","zip_code":"350000"},"salary":68000.0}`
	var decodedEmployee Employee
	err = json.Unmarshal([]byte(jsonStr), &decodedEmployee)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("JSON: %s\n", jsonStr)
	fmt.Printf("Декодированный сотрудник: %+v\n", decodedEmployee)
	fmt.Printf("Адрес: %s, %s, %s\n", decodedEmployee.Address.Street, decodedEmployee.Address.City, decodedEmployee.Address.ZipCode)
}
