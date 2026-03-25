package main

import (
	"fmt"
	"net/http"
	"os"
)

func main() {
	err := os.MkdirAll("./downloads", os.ModePerm)
	if err != nil {
		panic(err)
	}

	http.HandleFunc("/download", downloadHandler)
	http.HandleFunc("/downloads/", listDownloads)

	fmt.Println("Running download manager on port 8080")
	http.ListenAndServe(":8080", nil)
}
