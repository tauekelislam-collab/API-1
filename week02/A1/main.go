package main

import (
	"catalogapp/catalog"
	"errors"
	"fmt"
)

func main() {
	c := catalog.New()

	b := catalog.Book{
		ID:     1,
		Title:  "Old Title",
		Author: "Islam",
		Year:   2026,
	}

	if err := c.Add(b); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Before:", c.All()[0])

	if err := c.Rename(1, "New Title"); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("After:", c.All()[0])

	err := c.Rename(99, "Unknown")

	fmt.Println(err)
	fmt.Println(errors.Is(err, catalog.ErrNotFound))
}
