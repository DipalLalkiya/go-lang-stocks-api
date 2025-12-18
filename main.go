package main

import (
	"fmt"
	"go-lang-stocks-api/router"
	"log"
	"net/http"
)

func main() {
	r := router.Router()
	fmt.Println("Starting port on the port 8080...")
	log.Fatal(http.ListenAndServe(":8080", r))
}
