package route

type CreateNoteRequest struct {
	Title       string `json:"title"`
	AuthorEmail string `json:"authorEmail"`
}

type noteLinks struct {
	Self string `json:"self"`
}
