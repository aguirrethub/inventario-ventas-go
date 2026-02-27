package api

import (
	"sync"
	"time"
)

type Product struct {
	ID     int     `json:"id"`
	Nombre string  `json:"nombre"`
	Precio float64 `json:"precio"`
	Stock  int     `json:"stock"`
}

type SaleItem struct {
	ProductID int `json:"product_id"`
	Cantidad  int `json:"cantidad"`
}

type Sale struct {
	ID        int        `json:"id"`
	Fecha     string     `json:"fecha"`
	Items     []SaleItem `json:"items"`
	Total     float64    `json:"total"`
	CreatedAt time.Time  `json:"-"`
}

var (
	mu sync.Mutex

	nextProdID = 1
	products   = map[int]Product{}

	nextSaleID = 1
	sales      = map[int]Sale{}
)
