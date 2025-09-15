# Ecommerce Price Comparison Project

This project implements a cache-first pipeline for product price comparison across multiple e-commerce platforms including Google Shopping, Walmart, and eBay.

## Features

- **Cache-First Architecture**: Redis cache for storing product search results
- **Multi-Platform Support**: Aggregates results from Google Shopping, Walmart, and eBay
- **Automatic Caching**: Stores API responses in cache for faster subsequent requests
- **Error Handling**: Graceful fallback when individual APIs fail

## Prerequisites

- Go 1.19+
- Redis server running on localhost:6379
- SERP API key (for Google Shopping, Walmart, and eBay searches)

## Setup

1. **Install dependencies**:
   ```bash
   go mod tidy
   ```

2. **Set up Redis**:
   ```bash
   # Start Redis server (macOS with Homebrew)
   brew services start redis
   
   # Or start manually
   redis-server
   ```

3. **Configure API key**:
   Create a `.env` file in the project root:
   ```env
   SERP_API_KEY=your_serp_api_key_here
   ```

## Usage

Run the application:
```bash
go run main.go
```

The application will:
1. Test Redis connection
2. Search for "laptop" products (first request hits APIs)
3. Search for "laptop" again (second request hits cache)
4. Search for "smartphone" products (new request hits APIs)

## Architecture

### Cache Pipeline
```
Request → Check Cache → Cache Hit? → Return Cached Data
                ↓
            Cache Miss
                ↓
        Request from APIs
                ↓
        Store in Cache
                ↓
        Return Data
```

### Components

- **ProductService**: Main service orchestrating cache and API calls
- **RedisClient**: Handles Redis operations (get/set with TTL)
- **SerpClient**: Manages API calls to search engines
- **Models**: Data structures for products and responses

## API Sources

- **Google Shopping**: Product search with pricing
- **Walmart**: Product catalog and pricing
- **eBay**: Auction and fixed-price listings

## Cache Configuration

- **TTL**: 2 hours for cached product data
- **Key Format**: Lowercase product names with spaces replaced by underscores
- **Storage**: JSON-serialized ProductList objects

## Error Handling

- Individual API failures don't stop the entire request
- Cache errors are logged but don't prevent API fallback
- Graceful degradation when services are unavailable

## Development

To add new e-commerce platforms:
1. Add new client function in `pkg/client/serp_client.go`
2. Add normalization function for the new platform
3. Update `fetchFromAPI` method in `main.go`
4. Add corresponding response models in `pkg/models/product.go`
