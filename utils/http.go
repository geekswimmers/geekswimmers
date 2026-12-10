package utils

import (
	"log"
	"mime/multipart"
)

func CloseMultipartFile(csvFile multipart.File) {
	err := csvFile.Close()
	if err != nil {
		log.Printf("CloseMultipartFile: %v", err)
	}
}
