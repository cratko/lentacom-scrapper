package models

import "fmt"

// ProductPrices represents price information in kopeks
type ProductPrices struct {
	Price        int `json:"price"`        // Цена по карте (в копейках)
	PriceRegular int `json:"priceRegular"` // Цена без карты (в копейках)
}

// ProductImage represents a product image with different sizes
type ProductImage struct {
	ID       int    `json:"id"`
	Original string `json:"original"`
	Large    string `json:"large"`
	Medium   string `json:"medium"`
	Small    string `json:"small"`
}

// ProductRating represents product rating information
type ProductRating struct {
	Rate  float64 `json:"rate"`
	Votes int     `json:"votes"`
}

// Product represents a single product item with extended fields
type Product struct {
	ID     int           `json:"id"`
	Name   string        `json:"name"`
	Brand  string        `json:"brand"`
	Slug   string        `json:"slug"`
	Prices ProductPrices `json:"prices"`
	Images []ProductImage `json:"images"`
	Rating ProductRating `json:"rating"`
	URL    string        `json:"url"`
}

// GetURL returns the absolute URL to the product page on lenta.com
func (p *Product) GetURL() string {
	if p.Slug == "" {
		return ""
	}
	return fmt.Sprintf("https://lenta.com/product/%s-%d/", p.Slug, p.ID)
}

// Category represents a product category
type Category struct {
	ID          int        `json:"id"`
	Name        string     `json:"name"`
	HasChildren bool       `json:"hasChildren"`
	Categories  []Category `json:"categories,omitempty"`
}

// ItemsResponse represents the response from the items API
type ItemsResponse struct {
	Items      []Product  `json:"items"`
	Total      int        `json:"total"`
	Categories []Category `json:"categories"`
}

// CategoriesResponse represents the response from the categories API
type CategoriesResponse struct {
	Categories []Category `json:"categories"`
}

// Store represents a physical store
type Store struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Alias       string `json:"alias"`
	AddressFull string `json:"addressFull"`
	RegionID    int    `json:"regionId"`
	MarketType  string `json:"marketType"`
}

// StoresResponse represents the response from the stores API
type StoresResponse struct {
	Items []Store `json:"items"`
}

// ProxyConfig represents a proxy configuration in a pool
type ProxyConfig struct {
	Server   string `json:"server"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
}
