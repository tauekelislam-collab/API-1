package main

import (
	"errors"
	"fmt"

	"catalogapp/catalog"
)

func main() {
	c := catalog.New()

	books := []catalog.Book{
		{ID: 42, Title: "Dune", Author: "Frank Herbert", Year: 1965},
		{ID: 7, Title: "Solaris", Author: "Stanislaw Lem", Year: 1961},
		{ID: 15, Title: "1984", Author: "George Orwell", Year: 1949},
	}

	for _, b := range books {
		if err := c.Add(b); err != nil {
			fmt.Println(err)
		}
	}

	fmt.Println("All books:")

	for _, b := range c.All() {
		fmt.Println(b)
	}

	fmt.Println("\nDuplicate test:")

	err := c.Add(books[0])

	if errors.Is(err, catalog.ErrDuplicateID) {
		fmt.Println("Book already exists")
	}

	fmt.Println("\nSearch test:")

	var finder catalog.Finder = c

	book, err := finder.FindByID(7)

	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("Found:", book)
	}

	fmt.Println("\nMissing book test:")

	_, err = finder.FindByID(99)

	if errors.Is(err, catalog.ErrNotFound) {
		fmt.Println("Book not found")
	}
}
