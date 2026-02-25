package models

// Product represents a single product in the catalog.
type Product struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	ImageURL    string  `json:"image_url"`
	CategoryID  string  `json:"category_id"`
	Stock       int     `json:"stock"`   // quantity in warehouse
	Unit        string  `json:"unit"`    // шт, кг, л
	InStock     bool    `json:"in_stock"`
}

// ProductsResponse is the paginated response for the products list endpoint.
type ProductsResponse struct {
	Items   []Product `json:"items"`
	Total   int       `json:"total"`
	Page    int       `json:"page"`
	PerPage int       `json:"per_page"`
	Stale   bool      `json:"stale,omitempty"` // true if data is from stale cache
}
