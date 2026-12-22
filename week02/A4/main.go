package main

import (
	"catalogapp/catalog"
	"errors"
	"fmt"
)

type SliceCatalog struct {
	books []catalog.Book
}

func (c *SliceCatalog) FindByID(id int) (catalog.Book, error) {
	for _, b := range c.books {
		if b.ID == id {
			return b, nil
		}
	}

	return catalog.Book{}, catalog.ErrNotFound
}

var _ catalog.Finder = (*SliceCatalog)(nil)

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

func main() {
	c := &SliceCatalog{
		books: []catalog.Book{
			{ID: 1, Title: "Dune", Author: "Frank Herbert", Year: 1965},
			{ID: 2, Title: "1984", Author: "George Orwell", Year: 1949},
			{ID: 3, Title: "Solaris", Author: "Stanislaw Lem", Year: 1961},
		},
	}

	show(c, 3)
	show(c, 99)
}
