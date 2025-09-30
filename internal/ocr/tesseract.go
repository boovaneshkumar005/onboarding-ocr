package ocr

import (
	"log"

	"github.com/otiai10/gosseract/v2"
)

func ExtractText(filePath string) string {
	client := gosseract.NewClient()
	defer client.Close()
	client.SetImage(filePath)
	text, err := client.Text()
	if err != nil {
		log.Printf("OCR Error: %v", err)
		return ""
	}
	return text
}
