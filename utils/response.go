package utils

import "github.com/gin-gonic/gin"

// Success sends a wrapped success JSON response.
func Success(c *gin.Context, data interface{}) {
	c.JSON(200, gin.H{"success": true, "data": data})
}

// Created sends a wrapped 201 JSON response.
func Created(c *gin.Context, data interface{}) {
	c.JSON(201, gin.H{"success": true, "data": data})
}

// Error sends a wrapped error JSON response.
// Both error and message keys are set for client compatibility.
func Error(c *gin.Context, code int, message string) {
	c.JSON(code, gin.H{"success": false, "error": message, "message": message})
}
