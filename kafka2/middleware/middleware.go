package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/Puneet-Vishnoi/kafka-simple/helpers"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
)

func JWTAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")

		if len(authHeader) < 7 || authHeader[:7] != "Bearer " {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization format must be Bearer {token}"})
			return
		}

		tokenStr := authHeader[7:]
		claims, err := helpers.ValidateToken(tokenStr)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}

		c.Set("user_emaill", claims.Email)
		c.Set("user_uid", claims.Uid)
		c.Next()

	}
}

// Initialize Redis client
var rdb = redis.NewClient(&redis.Options{
	Addr: "localhost:6379",
})

// Rate limit config
const (
	Limit     = 5000
	WindowTTL = time.Hour
)

func RateLimiter() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		id := c.MustGet("UUID").(string)

		fmt.Println(ip, id)
		key := fmt.Sprintf("rate:%s", ip)

		ctx := c.Request.Context()

		count, err := rdb.Incr(ctx, key).Result()
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Redis error on INCR"})
			return
		}

		if count == 1 {
			if err := rdb.Expire(ctx, key, WindowTTL).Err(); err != nil {
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Redis error on EXPIRE"})
				return
			}
		}

		if count > Limit {
			ttl, err := rdb.TTL(ctx, key).Result()
			if err != nil {
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Redis error on TTL"})
				return
			}

			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error":       "Rate limit exceeded",
				"retry_after": int(ttl.Seconds()),
			})
			return
		}

		c.Next()
	}
}


