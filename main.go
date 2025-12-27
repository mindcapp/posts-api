package main

import "log"

func main() {
	r := SetupRouter()

	log.Println("Server started: http://localhost:8080")
	_ = r.Run(":8080")
}
