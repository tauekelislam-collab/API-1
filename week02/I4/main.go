package main

import (
    "fmt"
    "catalogapp/catalog"
)

type emptyFinder struct{}

func (e emptyFinder) FindByID(id int) (catalog.Book, error) {
    return catalog.Book{}, catalog.ErrNotFound
}

func show(f catalog.Finder, id int) {
    book, err := f.FindByID(id)

    if err != nil {
        fmt.Println("not found:", id)
        return
    }

    fmt.Println("found:", book)
}

func main() {
    e := emptyFinder{}
    show(e, 42)
}
