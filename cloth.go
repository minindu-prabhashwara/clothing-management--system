package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Product struct {
	ID       int
	Name     string
	Category string
	Size     string
	Price    float64
	Stock    int
}

var products []Product
var reader = bufio.NewReader(os.Stdin)

func main() {
	for {
		fmt.Println("===== CLOTHING MANAGEMENT SYSTEM =====")
		fmt.Println("1. Add Product")
		fmt.Println("2. View Products")
		fmt.Println("3. Update Stock")
		fmt.Println("4. Sell Product")
		fmt.Println("5. Exit")

		choice := readString("Choose option: ")

		switch choice {
		case "1":
			addProduct()
		case "2":
			viewProducts()
		case "3":
			updateStock()
		case "4":
			sellProduct()
		case "5":
			fmt.Println("Thank you! 👋")
			return
		default:
			fmt.Println("❌ Invalid choice\n")
		}
	}
}

func addProduct() {
	id := readInt("Enter Product ID: ")
	name := readString("Enter Product Name: ")
	category := readString("Enter Category (Shirt/Pant/etc): ")
	size := readString("Enter Size (S/M/L/XL): ")
	price := readFloat("Enter Price: ")
	stock := readInt("Enter Stock Quantity: ")

	product := Product{
		ID:       id,
		Name:     name,
		Category: category,
		Size:     size,
		Price:    price,
		Stock:    stock,
	}

	products = append(products, product)
	fmt.Println("✅ Product added successfully!\n")
}

func viewProducts() {
	if len(products) == 0 {
		fmt.Println("❌ No products available.\n")
		return
	}

	fmt.Println("\nAvailable Products:")
	for _, p := range products {
		fmt.Printf("ID: %d | Name: %s | Category: %s | Size: %s | Price: %.2f | Stock: %d\n",
			p.ID, p.Name, p.Category, p.Size, p.Price, p.Stock)
	}
	fmt.Println()
}

func updateStock() {
	id := readInt("Enter Product ID: ")

	for i := range products {
		if products[i].ID == id {
			newStock := readInt("Enter New Stock Quantity: ")
			products[i].Stock = newStock
			fmt.Println("✅ Stock updated successfully!\n")
			return
		}
	}

	fmt.Println("❌ Product not found!\n")
}

func sellProduct() {
	id := readInt("Enter Product ID: ")

	for i := range products {
		if products[i].ID == id {
			quantity := readInt("Enter Quantity to Sell: ")

			if quantity > products[i].Stock {
				fmt.Println("❌ Not enough stock!\n")
			} else {
				products[i].Stock -= quantity
				total := float64(quantity) * products[i].Price
				fmt.Printf("✅ Sale successful! Total: %.2f\n\n", total)
			}
			return
		}
	}

	fmt.Println("❌ Product not found!\n")
}

func readString(prompt string) string {
	fmt.Print(prompt)
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}

func readInt(prompt string) int {
	for {
		fmt.Print(prompt)
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		num, err := strconv.Atoi(input)
		if err == nil {
			return num
		}
		fmt.Println("❌ Enter a valid number")
	}
}

func readFloat(prompt string) float64 {
	for {
		fmt.Print(prompt)
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		num, err := strconv.ParseFloat(input, 64)
		if err == nil {
			return num
		}
		fmt.Println("❌ Enter a valid price")
	}
}
