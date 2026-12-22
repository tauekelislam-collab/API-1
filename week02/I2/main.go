package main

import (
    "fmt"
    "catalogapp/catalog"
)

func byAuthor(books []catalog.Book) map[string][]catalog.Book {
    result := make(map[string][]catalog.Book)

    for _, b := range books {
        result[b.Author] = append(result[b.Author], b)
    }

    return result
}

func main() {
    books := []catalog.Book{
        {ID: 1, Title: "1984", Author: "George Orwell", Year: 1949},
        {ID: 2, Title: "Dune", Author: "Frank Herbert", Year: 1965},
        {ID: 3, Title: "Animal Farm", Author: "George Orwell", Year: 1945},
    }

    grouped := byAuthor(books)

    for _, b := range grouped["George Orwell"] {
        fmt.Println(b.Title)
    }
}