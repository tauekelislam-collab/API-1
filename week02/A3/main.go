package main

import (
	"catalogapp/catalog"
	"fmt"
)

func main() {
	c := catalog.New()

	books := []catalog.Book{
		{ID: 1, Title: "Learning Go", Author: "Jon Bodner", Year: 2024},
		{ID: 2, Title: "Dune", Author: "Frank Herbert", Year: 1965},
		{ID: 3, Title: "1984", Author: "George Orwell", Year: 1949},
	}

	for _, b := range books {
		if err := c.Add(b); err != nil {
			fmt.Println(err)
		}
	}

	fmt.Println("Before removal:")

	for _, b := range c.All() {
		fmt.Println(b)
	}

	if err := c.Remove(2); err != nil {
		fmt.Println(err)
	}

	fmt.Println("\nAfter removal:")

	for _, b := range c.All() {
		fmt.Println(b)
	}

	book, err := c.FindByID(3)

	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("\nFound:", book)
	}
}
