package main

import (
	"employee-onboarding/internal/api"
	"employee-onboarding/internal/kyc"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	ekoClient := kyc.NewEkoClient("YOUR_DEV_KEY", "YOUR_SECRET_KEY", "https://staging.eko.in")

	r.POST("/upload", func(c *gin.Context) {
		api.UploadEmployeeDoc(c, ekoClient)
	})

	r.Run(":8080")
}
