package domain

type Material struct {
	ID    uint    `json:"id"`
	Name  string  `json:"name"`
	Stock float64 `json:"stock"`
	Unit  string  `json:"unit"`
}
