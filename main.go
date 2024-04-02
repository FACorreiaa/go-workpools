package main

import (
	"fmt"
	"log"
	"net/http"

	withctx "github.com/FACorreiaa/go-workpools/context"
)

type Site struct {
	URL string
}

type Result struct {
	URL    string
	Status int
}

func worker(id int, jobs <-chan Site, results chan<- Result) {
	for j := range jobs {
		fmt.Println("worker", id, "started  job", j.URL)
		res, err := http.Get(j.URL)
		if err != nil {
			log.Println(err.Error())
		}

		results <- Result{
			URL:    j.URL,
			Status: res.StatusCode}
	}
}

func main() {
	fmt.Println("Starting")

	jobs := make(chan Site, 3)
	results := make(chan Result, 3)

	for w := 1; w <= 3; w++ {
		go worker(w, jobs, results)
	}

	urls := []string{
		"https://www.google.com",
		"https://www.example.com",
	}

	for _, url := range urls {
		jobs <- Site{URL: url}
	}
	close(jobs)

	for a := 1; a <= len(urls); a++ {
		result := <-results
		log.Println(result)
	}
	withctx.RunContext()

}
