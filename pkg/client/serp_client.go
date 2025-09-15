package client

import (
	"encoding/json"
	"fmt"
	"go-ecommerce/pkg/models"
	"log"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
	g "github.com/serpapi/google-search-results-golang"
)

func loadKey() string {
	err := godotenv.Load()
	if err != nil {
		log.Printf(".env File not found")
	}
	apiKey := os.Getenv("SERP_API_KEY")
	if apiKey == "" {
		log.Fatal("SERP_API_KEY not found")
	}

	return apiKey
}

func GoogleClient(product string) (*models.GoogleResponse, error) {
	params := map[string]string{
		"engine": "google",
		"q":      product,
		"tbm":    "shop",
		"device": "mobile",
		"num":    "20", // Get more results to find ones with URLs
	}

	search := g.NewGoogleSearch(params, loadKey())
	results, err := search.GetJSON()
	if err != nil {
		log.Println("Error: ", err)
		return nil, fmt.Errorf("error: %w", err)
	}

	jsonData, err := json.Marshal(results)
	if err != nil {
		log.Println("Error: ", err)
		return nil, fmt.Errorf("error: %w", err)
	}

	var response models.GoogleResponse
	err = json.Unmarshal(jsonData, &response)

	if err != nil {
		return nil, fmt.Errorf("unmarshal error: %w", err)
	}

	// Log URL availability for debugging
	urlCount := 0
	for _, item := range response.ShoppingResults {
		if item.URL != "" {
			urlCount++
		}
	}
	log.Printf("Google Shopping: %d of %d products have URLs", urlCount, len(response.ShoppingResults))

	return &response, nil
}

func WalmartClient(product string) (*models.WalmartResponse, error) {
	params := map[string]string{
		"engine": "walmart",
		"query":  product,
	}

	search := g.NewGoogleSearch(params, loadKey())
	results, err := search.GetJSON()
	if err != nil {
		log.Println("Error: ", err)
		return nil, fmt.Errorf("error: %w", err)
	}

	jsonData, err := json.Marshal(results)
	if err != nil {
		log.Println("Error: ", err)
		return nil, fmt.Errorf("error: %w", err)
	}

	var response models.WalmartResponse

	err = json.Unmarshal(jsonData, &response)
	if err != nil {
		log.Println("Error: ", err)
		return nil, fmt.Errorf("error: %w", err)
	}

	return &response, nil
}

func EbayClient(product string) (*models.EbayResponse, error) {
	params := map[string]string{
		"engine": "ebay",
		"_nkw":   product,
	}

	search := g.NewGoogleSearch(params, loadKey())
	results, err := search.GetJSON()
	if err != nil {
		log.Println("Error: ", err)
		return nil, fmt.Errorf("error: %w", err)
	}

	jsonData, err := json.Marshal(results)
	if err != nil {
		log.Println("Error: ", err)
		return nil, fmt.Errorf("error: %w", err)
	}

	var response models.EbayResponse

	err = json.Unmarshal(jsonData, &response)
	if err != nil {
		log.Println("Error: ", err)
		return nil, fmt.Errorf("error: %w", err)
	}

	return &response, nil
}

func NormalizeGoogle(GoogleResponse models.GoogleResponse) *models.ProductList {
	var products models.ProductList
	validProducts := 0

	log.Printf("=== Google Shopping URL Debug ===")
	log.Printf("Total products received: %d", len(GoogleResponse.ShoppingResults))

	for i, product := range GoogleResponse.ShoppingResults {
		log.Printf("Product %d: Name='%s', URL='%s', Price='%s'",
			i+1, product.Name, product.URL, product.Price)

		var newProduct models.Product
		newProduct.Engine = "google"
		newProduct.Name = product.Name

		priceStr := strings.TrimPrefix(product.Price, "$")
		price, err := strconv.ParseFloat(priceStr, 64)
		if err != nil {
			log.Printf("Price parsing error for '%s': %v", product.Name, err)
			continue
		}
		newProduct.Price = price

		// Handle URL - Google Shopping often has empty URLs
		if product.URL != "" && strings.TrimSpace(product.URL) != "" {
			newProduct.URL = product.URL
			validProducts++
			log.Printf("✅ Valid URL found: %s", product.URL)
		} else {
			// Try to create a Google search URL as fallback
			searchQuery := url.QueryEscape(product.Name)
			newProduct.URL = fmt.Sprintf("https://www.google.com/search?q=%s&tbm=shop", searchQuery)
			log.Printf("❌ Empty URL, using fallback: %s", newProduct.URL)
		}

		products.Products = append(products.Products, newProduct)
	}

	log.Printf("Google normalization: %d of %d products have valid URLs, %d using fallback search URLs",
		validProducts, len(products.Products), len(products.Products)-validProducts)
	log.Printf("=== End Google Shopping Debug ===")

	return &products
}

func NormalizeWalmart(WalmartResponse models.WalmartResponse) *models.ProductList {
	var products models.ProductList
	for _, product := range WalmartResponse.ShoppingResults {
		var newProduct models.Product
		newProduct.Engine = "walmart"
		newProduct.Name = product.Name
		newProduct.Price = product.PrimaryOffer.OfferPrice
		newProduct.URL = product.URL

		products.Products = append(products.Products, newProduct)
	}

	return &products
}

func NormalizeEbay(EbayResponse models.EbayResponse) *models.ProductList {
	var products models.ProductList
	for _, product := range EbayResponse.ShoppingResults {
		var newProduct models.Product
		newProduct.Engine = "ebay"
		newProduct.Name = product.Name
		newProduct.Price = product.Price.Raw.Value
		newProduct.URL = product.URL

		products.Products = append(products.Products, newProduct)
	}

	return &products
}
