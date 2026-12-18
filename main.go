package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/batyrkhan/assignment1/bank"
	"github.com/batyrkhan/assignment1/library"
	"github.com/batyrkhan/assignment1/shapes"
)

var scanner = bufio.NewScanner(os.Stdin)

func read(prompt string) string {
	fmt.Print(prompt)
	if !scanner.Scan() {
		return "0"
	}
	return strings.TrimSpace(scanner.Text())
}

func main() {
	lib := library.NewLibrary()
	account := &bank.BankAccount{AccountNumber: "KZ001", HolderName: "Bogdat Batyrkhan"}

	for {
		fmt.Println("\n=== Main menu ===")
		fmt.Println("1. Library  2. Shapes  3. Company  4. Bank  0. Exit")

		switch read("> ") {
		case "1":
			libraryMenu(lib)
		case "2":
			showShapes()
		case "3":
			showCompany()
		case "4":
			bankMenu(account)
		case "0":
			fmt.Println("Bye!")
			return
		default:
			fmt.Println("Unknown option")
		}
	}
}

func libraryMenu(lib *library.Library) {
	for {
		fmt.Println("\n=== Library ===")
		fmt.Println("1. Add book  2. Borrow  3. Return  4. List available  0. Back")

		switch read("> ") {
		case "1":
			book := library.Book{ID: read("ID: "), Title: read("Title: "), Author: read("Author: ")}
			if err := lib.AddBook(book); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}
		case "2":
			if err := lib.BorrowBook(read("ID: ")); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}
		case "3":
			if err := lib.ReturnBook(read("ID: ")); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}
		case "4":
			for _, b := range lib.ListAvailableBooks() {
				fmt.Println(b.ID, "|", b.Title, "|", b.Author)
			}
		case "0":
			return
		default:
			fmt.Println("Unknown option")
		}
	}
}

func showShapes() {
	list := []shapes.Shape{
		shapes.Rectangle{Width: 3, Height: 4},
		shapes.Circle{Radius: 1},
		shapes.Square{Side: 2},
		shapes.Triangle{SideA: 3, SideB: 4, SideC: 5},
	}
	names := []string{"Rectangle", "Circle", "Square", "Triangle"}

	fmt.Println("\n=== Shapes ===")
	for i, s := range list {
		fmt.Printf("%-10s area: %6.2f  perimeter: %6.2f\n", names[i], s.Area(), s.Perimeter())
	}
}
