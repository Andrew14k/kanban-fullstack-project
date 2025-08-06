package models

type Card struct {
	CardID  int64  `json:"card_id"`
	Name    string `json:"card_name"`
	Content string `json:"card_details"`
	ListID  int64  `json:"list_id"`
	Colour  string `json:"colour"`
}
