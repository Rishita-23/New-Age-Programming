package main

import "fmt"

type Book struct {
	Title  string
	Price  float64
	Copies int
}

func (b Book) TotalValue() float64 {
	return b.Price * float64(b.Copies)
}
func (b *Book) ApplyDiscount(percent float64) {
	b.Price = b.Price - (b.Price * percent / 100)
}

func main() {
	book1 := Book{
		Title:  "Atomic Habits",
		Price:  600.0,
		Copies: 10,
	}

	book2 := Book{
		Title:  "Silent Patient",
		Price:  900.0,
		Copies: 5,
	}

	fmt.Println("Book 1:", book1.Title)
	fmt.Println("Total Value:", book1.TotalValue())

	fmt.Println("\nBook 2:", book2.Title)
	fmt.Println("Total Value:", book2.TotalValue())

	book1.ApplyDiscount(10)

	fmt.Println("\nAfter 10% Discount on Book 1:")
	fmt.Println("New Price:", book1.Price)
	fmt.Println("New Total Value:", book1.TotalValue())
}
