package book

import "FirstBacekendAPI/internal/author"

type Book struct {
	ID     string        `json:"id"`
	Name   string        `json:"title"`
	Author author.Author `json:"author"`
}
