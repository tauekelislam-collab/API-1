# Practice Week 2 — Book Catalog

The catalog uses a slice to store books in the order they were added. A map stores book IDs and their positions in the slice, which makes searching by ID faster. Using both a slice and a map allows the catalog to preserve order and find books efficiently. The Finder interface allows different catalog implementations to use the same search function.