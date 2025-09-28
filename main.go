package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/go-redis/redis_rate/v10"
)


var (
	rdb *redis.Client
	limiter *redis_rate.Limiter
)

func initRedis(){
	rdb = redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	limiter = redis_rate.NewLimiter(rdb)
}

func rateLimiter(clientIP string) error {
	ctx := context.Background()
	
	res, err := limiter.Allow(ctx, clientIP, redis_rate.PerMinute(10))

	if err != nil {
		return err
	}

	if res.Remaining == 0 {
		return errors.New("Rate limit exceeded")
	}

	return nil
}

func main() {
  initRedis()
	defer rdb.Close()
	
	router := gin.Default()
	router.GET("/message", func(c *gin.Context) {
		err := rateLimiter(c.ClientIP())
		if err != nil {
			fmt.Println(err)
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "Rate limit exceeded"})
			return
		}
		c.JSON(200, gin.H{"message": "You can make more requests!"})
	})
	router.Run(":8080")
}