package models

// Speaker represents a reusable ustaz or speaker entry.
type Speaker struct {
	Base
	SoftDelete
	Name  string `db:"name" json:"name"`
	Title string `db:"title" json:"title"`
	Bio   string `db:"bio" json:"bio"`
}
