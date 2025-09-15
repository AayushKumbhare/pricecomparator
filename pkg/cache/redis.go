package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"go-ecommerce/pkg/models"

	"github.com/redis/go-redis/v9"
)

type RedisClient struct {
	client *redis.Client
	ctx    context.Context
}

func NewRedisClient() *RedisClient {
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "", // No password set
		DB:       0,  // Use default DB
		Protocol: 2,  // Connection protocol
	})

	return &RedisClient{
		client: rdb,
		ctx:    context.Background(),
	}

}

func (r *RedisClient) TestConnection() error {
	err := r.client.Set(r.ctx, "test_connection", "hello", time.Minute).Err()
	if err != nil {
		return fmt.Errorf("failed to set test key: %w", err)
	}

	val, err := r.client.Get(r.ctx, "test_connection").Result()
	if err != nil {
		return fmt.Errorf("failed to get test key: %w", err)
	}

	fmt.Printf("Redis connection successful! Test value: %s\n", val)

	// Clean up test key
	r.client.Del(r.ctx, "test_connection")

	return nil
}

func makeKey(product string) (returnString string) {
	lowerString := strings.ToLower(product)
	resultString := strings.ReplaceAll(lowerString, " ", "_")

	return resultString
}

func (r *RedisClient) SetCache(item_key string, item_value interface{}, ttl time.Duration) error {
	key := makeKey(item_key)
	jsonData, err := json.Marshal(item_value)
	if err != nil {
		return fmt.Errorf("error %w", err)
	}

	stringData := string(jsonData)

	err = r.client.Set(r.ctx, key, stringData, ttl).Err()
	if err != nil {
		return fmt.Errorf("error: %w", err)
	}

	return nil
}

func (r *RedisClient) GetCache(item_key string) (*models.Product, bool, error) {
	key := makeKey(item_key)
	value, err := r.client.Get(r.ctx, key).Result()
	if err == redis.Nil {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("error: %w", err)
	}
	var product *models.Product
	unStringValue := []byte(value)
	json.Unmarshal(unStringValue, &product)

	return product, true, nil
}

func (r *RedisClient) GetCacheProductList(item_key string) (*models.ProductList, bool, error) {
	key := makeKey(item_key)
	value, err := r.client.Get(r.ctx, key).Result()
	if err == redis.Nil {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("error: %w", err)
	}
	var productList *models.ProductList
	unStringValue := []byte(value)
	json.Unmarshal(unStringValue, &productList)

	return productList, true, nil
}
