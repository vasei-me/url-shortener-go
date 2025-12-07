package handlers

import (
	"net/http"
	"url-shortener/database"
	"url-shortener/models"
	"url-shortener/utils"

	"github.com/gin-gonic/gin"
)

type CreateURLRequest struct {
	URL string `json:"url" binding:"required"`
}

type UpdateURLRequest struct {
	URL string `json:"url" binding:"required"`
}

// Create Short URL
func CreateShortURL(c *gin.Context) {
	var request CreateURLRequest
	
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate URL
	if !utils.IsValidURL(request.URL) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid URL format. URL must start with http:// or https://"})
		return
	}

	// Generate unique short code
	var shortCode string
	for {
		shortCode = utils.GenerateShortCode()
		var existingURL models.URL
		result := database.DB.Where("short_code = ?", shortCode).First(&existingURL)
		if result.Error != nil {
			break // Short code is unique
		}
	}

	// Create URL record
	url := models.URL{
		OriginalURL: request.URL,
		ShortCode:   shortCode,
		AccessCount: 0,
	}

	result := database.DB.Create(&url)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create short URL"})
		return
	}

	c.JSON(http.StatusCreated, url)
}

// Retrieve Original URL
func GetURL(c *gin.Context) {
	shortCode := c.Param("shortCode")
	
	var url models.URL
	result := database.DB.Where("short_code = ?", shortCode).First(&url)
	
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "URL not found"})
		return
	}

	// Increment access count
	database.DB.Model(&url).Update("access_count", url.AccessCount + 1)
	
	c.JSON(http.StatusOK, url)
}

// Update Short URL
func UpdateURL(c *gin.Context) {
	shortCode := c.Param("shortCode")
	var request UpdateURLRequest
	
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate URL
	if !utils.IsValidURL(request.URL) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid URL format. URL must start with http:// or https://"})
		return
	}

	var url models.URL
	result := database.DB.Where("short_code = ?", shortCode).First(&url)
	
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "URL not found"})
		return
	}

	// Update URL
	url.OriginalURL = request.URL
	database.DB.Save(&url)
	
	c.JSON(http.StatusOK, url)
}

// Delete Short URL
func DeleteURL(c *gin.Context) {
	shortCode := c.Param("shortCode")
	
	var url models.URL
	result := database.DB.Where("short_code = ?", shortCode).First(&url)
	
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "URL not found"})
		return
	}

	database.DB.Delete(&url)
	
	c.Status(http.StatusNoContent)
}

// Get URL Statistics
func GetURLStats(c *gin.Context) {
	shortCode := c.Param("shortCode")
	
	var url models.URL
	result := database.DB.Where("short_code = ?", shortCode).First(&url)
	
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "URL not found"})
		return
	}
	
	c.JSON(http.StatusOK, url)
}

// Redirect to Original URL (for frontend use)
func RedirectURL(c *gin.Context) {
	shortCode := c.Param("shortCode")
	
	var url models.URL
	result := database.DB.Where("short_code = ?", shortCode).First(&url)
	
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "URL not found"})
		return
	}

	// Increment access count
	database.DB.Model(&url).Update("access_count", url.AccessCount + 1)
	
	c.Redirect(http.StatusFound, url.OriginalURL)
}