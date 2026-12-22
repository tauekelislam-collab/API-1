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
		{ID: 3, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
	}

	for _, b := range books {
		if err := c.Add(b); err != nil {
			fmt.Println(err)
		}
	}

	fmt.Println("Search results:")

	for _, b := range c.Search("GO") {
		fmt.Println(b)
	}
}
