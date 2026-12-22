package main

import (
	"errors"
	"fmt"

	"catalogapp/catalog"
)

func show(f catalog.Finder, id int) {
	b, err := f.FindByID(id)

	if errors.Is(err, catalog.ErrNotFound) {
		fmt.Println("not found:", id)
		return
	}

	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println("found:", b)
}

type fakeFinder struct{}

func (fakeFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{
		ID:     id,
		Title:  "Test Book",
		Author: "Nobody",
		Year:   2000,
	}, nil
}

func main() {
	c := catalog.New()

	books := []catalog.Book{
		{ID: 1, Title: "Learning Go", Author: "Jon Bodner", Year: 2024},
		{ID: 2, Title: "Dune", Author: "Frank Herbert", Year: 1965},
		{ID: 3, Title: "Solaris", Author: "Stanislaw Lem", Year: 1961},
		{ID: 1, Title: "Duplicate Book"},
	}

	for _, b := range books {
		if err := c.Add(b); err != nil {
			fmt.Println("error:", err)
		}
	}

	fmt.Println("Books in catalog:", c.Len())

	for _, b := range c.All() {
		fmt.Println(b)
	}

	fmt.Println("\nFindByID:")
	show(c, 2)
	show(c, 99)

	_, err := c.FindByID(99)
	fmt.Println(errors.Is(err, catalog.ErrNotFound))

	fmt.Println("\nRename:")
	if err := c.Rename(1, "Learning Go Updated"); err != nil {
		fmt.Println(err)
	}
	show(c, 1)

	fmt.Println("\nSearch:")
	for _, b := range c.Search("GO") {
		fmt.Println(b)
	}

	fmt.Println("\nRemove:")
	if err := c.Remove(2); err != nil {
		fmt.Println(err)
	}

	fmt.Println("Books remaining:", c.Len())

	for _, b := range c.All() {
		fmt.Println(b)
	}

	fmt.Println("\nFake Finder:")
	show(fakeFinder{}, 7)
}
