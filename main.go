package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

type Result struct {
	Title string
	URL   string
}

func inputHandler(input []string, separator string) string {
	return strings.Join(input, separator)
}

func urlBuilder(topic []string) string {
	parsedTopic := inputHandler(topic, "+")
	// return "https://api.duckduckgo.com/?q=" + parsedTopic + "&format=json&no_redirect=1"
	return "https://en.wikipedia.org/w/api.php?action=opensearch&search=" + parsedTopic + "&limit=5&format=json"
}

func searchHandler(url string) string {
	// Create a new request

	req, _ := http.NewRequest("GET", url, nil)

	// Custom User-Agent Header
	req.Header.Set("User-Agent", "searchup/1.0")
	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		log.Fatalf("Oops, request failed: %v", err)
	}
	defer res.Body.Close() // Don’t forget this!
	log.Printf("Status: %s", res.Status)
	body, err := io.ReadAll(res.Body)
	if err != nil {
		log.Fatalf("Error reading res body: %v", err)
	}
	return string(body)
}

func main() {
	// fmt.Println(os.Args)
	input := os.Args[1:]
	topic := inputHandler(input, " ")
	// var duckRes DuckResponpse
	// var duckRes DuckResponse
	if len(os.Args) > 1 {
		parsedURLForAPI := urlBuilder(input)
		fmt.Println("Researching:", topic)
		// fmt.Println(urlBuilder(input))
		jsonData := searchHandler(parsedURLForAPI)
		var wikiData []any
		err := json.Unmarshal([]byte(jsonData), &wikiData)
		if err != nil {
			log.Fatal(err)
		}
		var results []Result
		titles := wikiData[1].([]any)
		urls := wikiData[3].([]any)
		fmt.Println(jsonData)
		for i := range titles {

			title := titles[i].(string)
			url := urls[i].(string)

			results = append(results, Result{
				Title: title,
				URL:   url,
			})
		}
		for _, r := range results {
			fmt.Println(r.Title)
			fmt.Println(r.URL)
			fmt.Println()
		}
		return
	} else {
		fmt.Println("Please enter a topic!")
		fmt.Println("Usage:\n    searchup your topic")
		fmt.Println("Example:\n    searchup what is ai")
	}
}
