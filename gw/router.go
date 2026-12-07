package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func newRouter(config Config) *gin.Engine {
	router := gin.Default()
	router.SetTrustedProxies(nil)

	router.GET("/health", func(c *gin.Context) {
		handleHealth(c, config)
	})

	router.POST("/v1/chat/completions", func(c *gin.Context) {
		handleChatCompletions(c, config)
	})

	return router
}

// GET /health                  -> gateway only
// GET /health?backends=all     -> every backend
// GET /health?backends=<name>  -> one backend
func handleHealth(c *gin.Context, config Config) {
	requested := c.Query("backends")

	if requested == "" {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
		return
	}

	var backendsToCheck []Backend
	if requested == "all" {
		backendsToCheck = config.Backends
	} else {
		for _, backend := range config.Backends {
			if backend.Name == requested {
				backendsToCheck = append(backendsToCheck, backend)
			}
		}
	}

	if len(backendsToCheck) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "unknown backend: " + requested})
		return
	}

	results := []BackendHealth{}
	allUp := true
	for _, backend := range backendsToCheck {
		result := checkBackendHealth(backend)
		if result.Status != "up" {
			allUp = false
		}
		results = append(results, result)
	}

	if allUp {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "backends": results})
	} else {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy", "backends": results})
	}
}
