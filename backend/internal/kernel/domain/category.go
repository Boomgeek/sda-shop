package domain

// Category คือหมวดหมู่สินค้า เช่น กาแฟ ชา
type Category struct {
	ID   int64  `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}
