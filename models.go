package main

// List is a named collection of items.
type List struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Notes     string `json:"notes"`
	CreatedAt int64  `json:"createdAt"`
}

// Item is one entry in a list.
type Item struct {
	ID        int64  `json:"id"`
	ListID    int64  `json:"listId"`
	Name      string `json:"name"`
	Notes     string `json:"notes"`
	CreatedAt int64  `json:"createdAt"`
}
