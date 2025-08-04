package http

import (
	"github.com/gin-gonic/gin"
	"github.com/pala83/GO-api/internal/services"
)

func NewRouter(appSvc *services.AppointmentService, prodSvc *services.ProductService) *gin.Engine {
	r := gin.Default()

	// Middleware for CORS
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "OK",
			"message": "Barberia-api",
		})
	})

	// Api v1
	v1 := r.Group("/api/v1")
	{
		// Appointment routes
		appts := v1.Group("/appointments")
		{
			apptHandler := NewAppointmentHandler(appSvc)
			appts.POST("", apptHandler.Create)
			appts.GET("", apptHandler.List)
			appts.GET("/:id", apptHandler.Get)
			appts.PUT("/:id", apptHandler.Update)
			appts.DELETE("/:id", apptHandler.Cancel)
			appts.GET("/:id/total", apptHandler.GetTotalPrice)
		}

		// Product routes
		prods := v1.Group("/products")
		{
			prodHandler := NewProductHandler(prodSvc)
			prods.POST("", prodHandler.Create)
			prods.GET("", prodHandler.List)
			prods.GET("/:id", prodHandler.Get)
			prods.PUT("/:id", prodHandler.Update)
			prods.DELETE("/:id", prodHandler.Cancel)
		}
	}

	return r
}
