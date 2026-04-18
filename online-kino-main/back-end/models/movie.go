package models

type Episode struct {
	Title    *string `json:"title"`
	VideoURL *string `json:"video-url"`
}
type Trailer struct {
	Id   *int    `json:"id"`
	Path *string `json:"path"`
}
type Logo struct {
	Id   *int    `json:"id"`
	Path *string `json:"path"`
}
type Card struct {
	Id           *int    `json:"id"`
	Path         *string `json:"path"`
	IsHorizontal *bool   `json:"is_horizontal"`
}
type Film struct {
	Id          *int     `json:"id"`
	Title       *string  `json:"title"`
	IsSerial    *bool    `json:"is_serial"`
	Trailer     *Trailer `json:"trailer"`
	Card        *Card    `json:"card"`
	Logo        *Logo    `json:"logo"`
	Description *string  `json:"description"`
}
