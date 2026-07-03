package repository

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

type RedisRepository struct {
	client *redis.Client
}

func NewRedisRepository(client *redis.Client) *RedisRepository {
	return &RedisRepository{
		client: client,
	}
}

// Set stock ke Redis
func (r *RedisRepository) SetStock(ctx context.Context, sku string, qty int) error {
	key := fmt.Sprintf("stock:%s", sku)

	return r.client.Set(ctx, key, qty, 0).Err()
}

// Ambil stock dari Redis
func (r *RedisRepository) GetStock(ctx context.Context, sku string) (int, error) {
	key := fmt.Sprintf("stock:%s", sku)

	return r.client.Get(ctx, key).Int()
}

// Hapus stock dari Redis
func (r *RedisRepository) DeleteStock(ctx context.Context, sku string) error {
	key := fmt.Sprintf("stock:%s", sku)

	return r.client.Del(ctx, key).Err()
}

func (r *RedisRepository) DecreaseStock(ctx context.Context, sku string, qty int) (int, error) {
	key := fmt.Sprintf("stock:%s", sku)

	res, err := r.client.DecrBy(ctx, key, int64(qty)).Result()
	return int(res), err
}
func (r *RedisRepository) RestoreStock(ctx context.Context, sku string, qty int) error {
	key := fmt.Sprintf("stock:%s", sku)
	return r.client.IncrBy(ctx, key, int64(qty)).Err()
}
