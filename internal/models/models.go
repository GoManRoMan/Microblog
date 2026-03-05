package models

type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

type Post struct {
	ID       string   `json:"id"`
	AuthorID string   `json:"author_id"`
	Text     string   `json:"text"`
	Likes    []string `json:"likes"`
}
