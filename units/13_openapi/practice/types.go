package main

// What goes in and out. The names after json: are the names on the wire.

// Tool is a thing that somebody can borrow.
type Tool struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Free bool   `json:"free"`
}

// NewLoan is what the app sends when somebody borrows a tool.
type NewLoan struct {
	Tool   int    `json:"tool"`
	Member string `json:"member"`
	Days   int    `json:"days,omitempty" min:"1" max:"14"`
}

// Loan is the answer to it.
type Loan struct {
	ID   int    `json:"id"`
	Tool int    `json:"tool"`
	Back string `json:"back_on"`
}
