package main

import (
	"fmt"
	"image/jpeg"
	"log"
	"net/http"
	"os"

	"github.com/hybridgroup/mjpeg"
)

func main() {
	// Replace with your ESP32-CAM IP
	streamURL := "http://172.20.10.2:81/stream"

	// Request the stream
	resp, err := http.Get(streamURL)
	if err != nil {
		log.Fatal("Failed to connect to stream:", err)
	}
	defer resp.Body.Close()

	// Create MJPEG reader
	mj, err := mjpeg.NewReader(resp.Body)
	if err != nil {
		log.Fatal("Failed to create MJPEG reader:", err)
	}

	fmt.Println("Connected! Saving 1 frame to test.jpg ...")

	// Decode one frame from the stream
	frame, err := mj.Read()
	if err != nil {
		log.Fatal("Failed to read frame:", err)
	}

	// Save the frame as JPEG
	img, err := jpeg.Decode(frame)
	if err != nil {
		log.Fatal("Failed to decode JPEG:", err)
	}

	file, err := os.Create("test.jpg")
	if err != nil {
		log.Fatal("Failed to create file:", err)
	}
	defer file.Close()

	err = jpeg.Encode(file, img, nil)
	if err != nil {
		log.Fatal("Failed to save image:", err)
	}

	fmt.Println("Saved frame as test.jpg")
}
