package main

// Holiday represents a single holiday entry stored in the database.
type Holiday struct {
	ID       int64  `json:"id"`
	Year     int    `json:"year"`
	Month    int    `json:"month"`
	Day      string `json:"day"`
	Date     string `json:"date"`
	Occasion string `json:"occasion"`
}
