package models

import (
	"encoding/json"
	"strconv"
	"strings"
)

// FlexiblePrice can unmarshal both string and float64 price formats
type FlexiblePrice struct {
	Value float64
}

func (fp *FlexiblePrice) UnmarshalJSON(data []byte) error {
	// Try to unmarshal as string first
	var priceStr string
	if err := json.Unmarshal(data, &priceStr); err == nil {
		// Remove currency symbols and clean the string
		priceStr = strings.TrimSpace(strings.TrimLeft(priceStr, "$£€¥"))
		if priceStr != "" {
			if val, err := strconv.ParseFloat(priceStr, 64); err == nil {
				fp.Value = val
				return nil
			}
		}
	}

	// Try to unmarshal as float64
	var priceFloat float64
	if err := json.Unmarshal(data, &priceFloat); err == nil {
		fp.Value = priceFloat
		return nil
	}

	// If both fail, set to 0
	fp.Value = 0
	return nil
}

type GoogleProduct struct {
	Name  string `json:"title"`
	Price string `json:"price"`
	URL   string `json:"link"`
}

type WalmartProduct struct {
	Name         string `json:"title"`
	Price        string `json:"-"`
	URL          string `json:"product_page_url"`
	PrimaryOffer struct {
		OfferPrice float64 `json:"offer_price"`
	} `json:"primary_offer"`
}

type EbayProduct struct {
	Name  string `json:"title"`
	URL   string `json:"link"`
	Price struct {
		Raw FlexiblePrice `json:"raw"`
	} `json:"price"`
}

type EbayResponse struct {
	ShoppingResults []EbayProduct `json:"organic_results"`
}

type GoogleResponse struct {
	ShoppingResults []GoogleProduct `json:"shopping_results"`
}

type WalmartResponse struct {
	ShoppingResults []WalmartProduct `json:"organic_results"`
}

type Product struct {
	Engine string
	Name   string
	Price  float64
	URL    string
}

type ProductList struct {
	Products []Product
}
