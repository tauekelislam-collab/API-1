package main

import (
    "fmt"
    "catalogapp/catalog"
)

func main() {
    books := []catalog.Book{
        {ID: 1, Title: "Book A", Year: 2022},
        {ID: 2, Title: "Book B", Year: 2024},
        {ID: 3, Title: "Book C", Year: 2022},
        {ID: 4, Title: "Book D", Year: 2022},
    }

    counts := make(map[int]int)

    for _, b := range books {
        counts[b.Year]++
    }

    fmt.Println("Books from 2022:", counts[2022])
} 