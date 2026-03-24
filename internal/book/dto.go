package book

type CreateBookDTO struct {
	Name     string `json:"name"`
	AuthorId int    `json:"author_id"`
}
