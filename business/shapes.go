package business

type Metadata struct {
	Title       string `json:"title"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	Category    string `json:"category"`
	PublishedAt string `json:"publishedAt"`
	ReadingTime int    `json:"readingTime"`
}

type Post struct {
	Metadata
	Content string `json:"content"`
}
