package main

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// Client-specific limiter
type ClientLimiter struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

var (
	clients = make(map[string]*ClientLimiter)
	mu      sync.Mutex

	// Cleanup interval
	cleanupInterval = time.Minute * 5
)

// Get or create a rate limiter for a client IP
func getLimiterForIP(ip string) *rate.Limiter {
	mu.Lock()
	defer mu.Unlock()

	client, exists := clients[ip]
	if !exists {
		// 5 requests per 10 seconds, burst of 2
		limiter := rate.NewLimiter(rate.Every(5*time.Second), 2)
		clients[ip] = &ClientLimiter{
			limiter:  limiter,
			lastSeen: time.Now(),
		}
		return limiter
	}

	client.lastSeen = time.Now()
	return client.limiter
}

// Periodically clean up stale clients to free memory
func cleanupStaleClients() {
	for {
		time.Sleep(cleanupInterval)
		mu.Lock()
		for ip, client := range clients {
			if time.Since(client.lastSeen) > cleanupInterval {
				delete(clients, ip)
			}
		}
		mu.Unlock()
	}
}

// Rate limit middleware for Gin
func rateLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		limiter := getLimiterForIP(ip)

		if !limiter.Allow() {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "Rate limit exceeded. Please try again later.",
			})
			return
		}

		c.Next()
	}
}

func main() {
	go cleanupStaleClients() // run cleaner in background

	r := gin.Default()
	r.Use(rateLimitMiddleware())

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	r.Run(":8080")
}
