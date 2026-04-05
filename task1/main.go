package main

import (
	"fmt"
)

type Currency struct {
	Name   string
	ExRate float64 
}

func NewCurrency(name string, rate float64) Currency {
	return Currency{
		Name:   name,
		ExRate: rate,
	}
}

func (c Currency) ToUAH(amount float64) float64 {
	return amount * c.ExRate
}

type Product struct {
	Name     string
	Price    float64
	Cost     Currency
	Quantity int
	Producer string
	Weight   float64
}

func NewProduct(name string, price float64, cost Currency, quantity int, producer string, weight float64) Product {
	return Product{
		Name:     name,
		Price:    price,
		Cost:     cost,
		Quantity: quantity,
		Producer: producer,
		Weight:   weight,
	}
}

func (p *Product) SetName(name string) {
	p.Name = name
}
func (p Product) GetName() string {
	return p.Name
}

func (p *Product) SetPrice(price float64) {
	p.Price = price
}
func (p Product) GetPrice() float64 {
	return p.Price
}

func (p *Product) SetQuantity(q int) {
	p.Quantity = q
}
func (p Product) GetQuantity() int {
	return p.Quantity
}

func (p Product) GetPriceIn() float64 {
	return p.Cost.ToUAH(p.Price)
}

func (p Product) GetTotalPrice() float64 {
	return p.GetPriceIn() * float64(p.Quantity)
}

func (p Product) GetTotalWeight() float64 {
	return p.Weight * float64(p.Quantity)
}

func ReadProductsArray() []Product {
	var n int
	fmt.Print("Введіть кількість товарів: ")
	fmt.Scan(&n)

	products := make([]Product, n)

	for i := 0; i < n; i++ {
		var name, producer, currencyName string
		var price, rate, weight float64
		var quantity int

		fmt.Println("\nТовар", i+1)

		fmt.Print("Назва: ")
		fmt.Scan(&name)

		fmt.Print("Ціна: ")
		fmt.Scan(&price)

		fmt.Print("Валюта: ")
		fmt.Scan(&currencyName)

		fmt.Print("Курс до грн: ")
		fmt.Scan(&rate)

		fmt.Print("Кількість: ")
		fmt.Scan(&quantity)

		fmt.Print("Виробник: ")
		fmt.Scan(&producer)

		fmt.Print("Вага: ")
		fmt.Scan(&weight)

		currency := NewCurrency(currencyName, rate)
		products[i] = NewProduct(name, price, currency, quantity, producer, weight)
	}

	return products
}

func PrintProduct(p Product) {
	fmt.Println("-----")
	fmt.Println("Назва:", p.Name)
	fmt.Println("Ціна:", p.Price, p.Cost.Name)
	fmt.Println("Ціна в грн:", p.GetPriceIn())
	fmt.Println("Кількість:", p.Quantity)
	fmt.Println("Виробник:", p.Producer)
	fmt.Println("Загальна вартість:", p.GetTotalPrice())
	fmt.Println("Загальна вага:", p.GetTotalWeight())
}

func PrintProducts(products []Product) {
	for _, p := range products {
		PrintProduct(p)
	}
}

func GetProductsInfo(products []Product) (Product, Product) {
	min := products[0]
	max := products[0]

	for _, p := range products {
		if p.GetPriceIn() < min.GetPriceIn() {
			min = p
		}
		if p.GetPriceIn() > max.GetPriceIn() {
			max = p
		}
	}

	return min, max
}

func AddProduct(products []Product) []Product {
	var name, producer, currencyName string
	var price, rate, weight float64
	var quantity int

	fmt.Println("\nНовий товар")

	fmt.Print("Назва: ")
	fmt.Scan(&name)

	fmt.Print("Ціна: ")
	fmt.Scan(&price)

	fmt.Print("Валюта: ")
	fmt.Scan(&currencyName)

	fmt.Print("Курс до грн: ")
	fmt.Scan(&rate)

	fmt.Print("Кількість: ")
	fmt.Scan(&quantity)

	fmt.Print("Виробник: ")
	fmt.Scan(&producer)

	fmt.Print("Вага: ")
	fmt.Scan(&weight)

	currency := NewCurrency(currencyName, rate)
	newProduct := NewProduct(name, price, currency, quantity, producer, weight)

	return append(products, newProduct)
}

func main() {
	var products []Product

	fmt.Println("1 - Ввести всі товари одразу")
	fmt.Println("2 - Використовувати меню")

	var choice int
	fmt.Print("Ваш вибір: ")
	fmt.Scan(&choice)

	if choice == 1 {
		products = ReadProductsArray()
	} else {
		products = []Product{}
	}

	for {
		fmt.Println("\n--- МЕНЮ ---")
		fmt.Println("1 - Додати товар")
		fmt.Println("2 - Показати всі")
		fmt.Println("3 - Мін/Макс")
		fmt.Println("0 - Вихід")

		fmt.Print("Ваш вибір: ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			products = AddProduct(products)

		case 2:
			PrintProducts(products)

		case 3:
			if len(products) == 0 {
				fmt.Println("Немає товарів")
				continue
			}
			min, max := GetProductsInfo(products)

			fmt.Println("\nНайдешевший:")
			PrintProduct(min)

			fmt.Println("\nНайдорожчий:")
			PrintProduct(max)

		case 0:
			return
		}
	}
}