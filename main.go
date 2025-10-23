package main

import (
	"ascii-art-web-dockerize/ascii_art"
	"ascii-art-web-dockerize/server"
	"log"
	"os"
)

func main() {
	args := os.Args[1:]

	if len(args) != 0 {
		log.Fatal("Command line arguments are not supported. Please run the program without any arguments.")
	}

	filesEdited := ascii_art.CheckBannersIntegrity()

	if filesEdited {
		log.Fatal("The files were edited")
	}

	err := server.StartServer()
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
