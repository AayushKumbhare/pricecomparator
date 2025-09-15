package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"go-ecommerce/pkg/cache"
	"go-ecommerce/pkg/client"
	"go-ecommerce/pkg/models"

	"github.com/gorilla/mux"
)

// ProductService handles the pipeline from cache to API
type ProductService struct {
	cacheClient *cache.RedisClient
}

// NewProductService creates a new product service
func NewProductService() *ProductService {
	return &ProductService{
		cacheClient: cache.NewRedisClient(),
	}
}

// GetProduct implements the cache-first pipeline
func (ps *ProductService) GetProduct(productName string) (*models.ProductList, error) {
	// First, try to get from cache
	cachedProductList, found, err := ps.cacheClient.GetCacheProductList(productName)
	if err != nil {
		log.Printf("Error checking cache: %v", err)
		// Continue to API request even if cache check fails
	}

	if found && cachedProductList != nil {
		log.Printf("Product '%s' found in cache", productName)
		return cachedProductList, nil
	}

	log.Printf("Product '%s' not found in cache, requesting from API", productName)

	// Product not in cache, request from API
	productList, err := ps.fetchFromAPI(productName)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch from API: %w", err)
	}

	// Cache the results for future requests
	if productList != nil && len(productList.Products) > 0 {
		// Cache the entire product list
		err = ps.cacheClient.SetCache(productName, productList, 2*time.Hour)
		if err != nil {
			log.Printf("Warning: Failed to cache product '%s': %v", err)
		} else {
			log.Printf("Product '%s' cached successfully", productName)
		}
	}

	return productList, nil
}

// GetCheapestProductURL returns the URL of the product with the cheapest price
func (ps *ProductService) GetCheapestProductURL(productName string) (string, error) {
	products, err := ps.GetProduct(productName)
	if err != nil {
		return "", fmt.Errorf("failed to get products: %w", err)
	}

	if len(products.Products) == 0 {
		return "", fmt.Errorf("no products found for '%s'", productName)
	}

	// Find the cheapest product
	cheapestProduct := products.Products[0]
	lowestPrice := cheapestProduct.Price

	for _, product := range products.Products {
		if product.Price < lowestPrice && product.Price > 0 { // Skip products with $0 price
			lowestPrice = product.Price
			cheapestProduct = product
		}
	}

	return cheapestProduct.URL, nil
}

// fetchFromAPI aggregates results from multiple sources
func (ps *ProductService) fetchFromAPI(productName string) (*models.ProductList, error) {
	var allProducts models.ProductList

	// Fetch from Google
	if googleResults, err := client.GoogleClient(productName); err == nil {
		if normalized := client.NormalizeGoogle(*googleResults); normalized != nil {
			allProducts.Products = append(allProducts.Products, normalized.Products...)
		}
	} else {
		log.Printf("Warning: Failed to fetch from Google: %v", err)
	}

	// Fetch from Walmart
	if walmartResults, err := client.WalmartClient(productName); err == nil {
		if normalized := client.NormalizeWalmart(*walmartResults); normalized != nil {
			allProducts.Products = append(allProducts.Products, normalized.Products...)
		}
	} else {
		log.Printf("Warning: Failed to fetch from Walmart: %v", err)
	}

	// Fetch from eBay
	if ebayResults, err := client.EbayClient(productName); err == nil {
		if normalized := client.NormalizeEbay(*ebayResults); normalized != nil {
			allProducts.Products = append(allProducts.Products, normalized.Products...)
		}
	} else {
		log.Printf("Warning: Failed to fetch from eBay: %v", err)
	}

	if len(allProducts.Products) == 0 {
		return nil, fmt.Errorf("no products found from any API source")
	}

	return &allProducts, nil
}

func main() {
	// Get environment variables
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	environment := os.Getenv("ENVIRONMENT")
	if environment == "" {
		environment = "development"
	}

	// Test Redis connection
	redisClient := cache.NewRedisClient()
	if err := redisClient.TestConnection(); err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}

	// Create product service
	productService := NewProductService()

	// Create router for API endpoints
	router := mux.NewRouter()

	// Configure CORS based on environment
	if environment == "production" {
		// Production: Restrict CORS to your domain
		allowedOrigins := []string{
			"https://yourdomain.com",
			"https://www.yourdomain.com",
			"chrome-extension://your-extension-id", // Add your extension ID
		}

		router.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				origin := r.Header.Get("Origin")
				allowed := false
				for _, allowedOrigin := range allowedOrigins {
					if origin == allowedOrigin {
						allowed = true
						break
					}
				}

				if allowed {
					w.Header().Set("Access-Control-Allow-Origin", origin)
				}
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

				if r.Method == "OPTIONS" {
					w.WriteHeader(http.StatusOK)
					return
				}

				next.ServeHTTP(w, r)
			})
		})
	} else {
		// Development: Allow all origins
		router.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Access-Control-Allow-Origin", "*")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

				if r.Method == "OPTIONS" {
					w.WriteHeader(http.StatusOK)
					return
				}

				next.ServeHTTP(w, r)
			})
		})
	}

	// API endpoint to search for products
	router.HandleFunc("/api/products/{productName}", func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		productName := vars["productName"]

		log.Printf("API request for product: %s", productName)

		products, err := productService.GetProduct(productName)
		if err != nil {
			log.Printf("Error getting product: %v", err)
			http.Error(w, fmt.Sprintf("Error: %v", err), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(products)
	}).Methods("GET")

	// API endpoint to get cheapest product URL
	router.HandleFunc("/api/products/{productName}/cheapest", func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		productName := vars["productName"]

		log.Printf("API request for cheapest product: %s", productName)

		url, err := productService.GetCheapestProductURL(productName)
		if err != nil {
			log.Printf("Error getting cheapest product: %v", err)
			http.Error(w, fmt.Sprintf("Error: %v", err), http.StatusInternalServerError)
			return
		}

		response := map[string]string{"url": url}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}).Methods("GET")

	// Health check endpoint
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
	}).Methods("GET")

	// Production landing page (minimal, no debug info)
	if environment == "production" {
		router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			html := `
<!DOCTYPE html>
<html>
<head>
    <title>Price Comparison API</title>
    <meta name="robots" content="noindex, nofollow">
    <style>
        body { font-family: Arial, sans-serif; max-width: 600px; margin: 50px auto; padding: 20px; text-align: center; }
        .header { background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); color: white; padding: 30px; border-radius: 10px; }
        .info { background: #f8f9fa; padding: 20px; margin: 20px 0; border-radius: 8px; }
    </style>
</head>
<body>
    <div class="header">
        <h1>💰 Price Comparison API</h1>
        <p>Backend service for price comparison tool</p>
    </div>
    
    <div class="info">
        <h3>🚀 API Endpoints</h3>
        <p><strong>GET</strong> /api/products/{productName}</p>
        <p><strong>GET</strong> /api/products/{productName}/cheapest</p>
        <p><strong>GET</strong> /health</p>
    </div>
    
    <div class="info">
        <h3>📱 Chrome Extension</h3>
        <p>This API powers a Chrome extension for price comparison across multiple e-commerce platforms.</p>
    </div>
</body>
</html>`
			fmt.Fprint(w, html)
		})
	} else {
		// Development: show API information
		router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			html := `
<!DOCTYPE html>
<html>
<head>
    <title>Price Comparison API</title>
    <style>
        body { font-family: Arial, sans-serif; max-width: 800px; margin: 50px auto; padding: 20px; }
        .header { background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); color: white; padding: 30px; border-radius: 10px; text-align: center; }
        .endpoint { background: #f8f9fa; padding: 20px; margin: 15px 0; border-radius: 8px; border-left: 4px solid #667eea; }
        .endpoint h3 { margin-top: 0; color: #667eea; }
        .test-btn { background: #667eea; color: white; padding: 10px 20px; border: none; border-radius: 5px; cursor: pointer; margin: 5px; }
        .test-btn:hover { background: #5a6fd8; }
        .result { background: #e9ecef; padding: 15px; margin: 10px 0; border-radius: 5px; font-family: monospace; }
    </style>
</head>
<body>
    <div class="header">
        <h1>💰 Price Comparison API</h1>
        <p>Your Go backend is running successfully!</p>
    </div>
    
    <h2>🚀 Available Endpoints</h2>
    
    <div class="endpoint">
        <h3>GET /health</h3>
        <p>Check if the API is running</p>
        <button class="test-btn" onclick="testHealth()">Test Health</button>
        <div id="health-result" class="result" style="display:none;"></div>
    </div>
    
    <div class="endpoint">
        <h3>GET /api/products/{productName}</h3>
        <p>Search for products across multiple stores</p>
        <input type="text" id="productInput" placeholder="Enter product name..." style="padding: 8px; margin-right: 10px;">
        <button class="test-btn" onclick="testProducts()">Search Products</button>
        <div id="products-result" class="result" style="display:none;"></div>
    </div>
    
    <div class="endpoint">
        <h3>GET /api/products/{productName}/cheapest</h3>
        <p>Get the cheapest product URL</p>
        <button class="test-btn" onclick="testCheapest()">Get Cheapest</button>
        <div id="cheapest-result" class="result" style="display:none;"></div>
    </div>
    
    <div class="endpoint">
        <h3>📱 Chrome Extension</h3>
        <p>Install the Chrome extension from the <code>chrome-extension/</code> folder to start comparing prices!</p>
        <p><strong>Status:</strong> <span style="color: green;">✅ Backend Ready</span></p>
    </div>

    <script>
        async function testHealth() {
            const result = document.getElementById('health-result');
            result.style.display = 'block';
            result.innerHTML = 'Testing...';
            
            try {
                const response = await fetch('/health');
                const data = await response.json();
                result.innerHTML = '✅ Response: ' + JSON.stringify(data, null, 2);
            } catch (error) {
                result.innerHTML = '❌ Error: ' + error.message;
            }
        }
        
        async function testProducts() {
            const productName = document.getElementById('productInput').value;
            if (!productName) {
                alert('Please enter a product name');
                return;
            }
            
            const result = document.getElementById('products-result');
            result.style.display = 'block';
            result.innerHTML = 'Searching for: ' + productName + '...';
            
            try {
                const response = await fetch('/api/products/' + encodeURIComponent(productName));
                const data = await response.json();
                result.innerHTML = '✅ Found ' + (data.Products ? data.Products.length : 0) + ' products<br>' + 
                                '<pre>' + JSON.stringify(data, null, 2) + '</pre>';
            } catch (error) {
                result.innerHTML = '❌ Error: ' + error.message;
            }
        }
        
        async function testCheapest() {
            const productName = document.getElementById('productInput').value;
            if (!productName) {
                alert('Please enter a product name');
                return;
            }
            
            const result = document.getElementById('cheapest-result');
            result.style.display = 'block';
            result.innerHTML = 'Finding cheapest: ' + productName + '...';
            
            try {
                const response = await fetch('/api/products/' + encodeURIComponent(productName) + '/cheapest');
                const data = await response.json();
                result.innerHTML = '✅ Cheapest product URL: <a href="' + data.url + '" target="_blank">' + data.url + '</a>';
            } catch (error) {
                result.innerHTML = '❌ Error: ' + error.message;
            }
        }
    </script>
</body>
</html>`
			fmt.Fprint(w, html)
		})
	}

	// Serve static files for testing (optional)
	router.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Start the server
	log.Printf("Starting server on port %s (Environment: %s)", port, environment)
	log.Printf("API endpoints:")
	log.Printf("  GET /api/products/{productName}")
	log.Printf("  GET /api/products/{productName}/cheapest")
	log.Printf("  GET /health")

	if environment == "production" {
		log.Printf("Production mode: CORS restricted to allowed origins")
	} else {
		log.Printf("Development mode: CORS allows all origins")
		log.Printf("Open http://localhost%s in your browser", port)
	}

	log.Fatal(http.ListenAndServe(":"+port, router))
}
