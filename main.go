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

type Topic struct {
	Text     string  `json:"Text"`
	FirstURL string  `json:"FirstURL"`
	Topics   []Topic `json:"Topics"`
}

type DuckResponse struct {
	RelatedTopics []Topic `json:"RelatedTopics"`
}

type Result struct {
	Title string
	URL   string
}

func inputHandler(input []string, separator string) string {
	return strings.Join(input, separator)
}

func urlBuilder(topic []string) string {
	parsedTopic := inputHandler(topic, "+")
	return "https://api.duckduckgo.com/?q=" + parsedTopic + "&format=json&no_redirect=1"
}

func searchHandler(url string) string {
	client := http.Client{}
	res, err := client.Get(url)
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
	var duckRes DuckResponse
	if len(os.Args) > 1 {
		parsedURLForAPI := urlBuilder(input)
		fmt.Println("Researching:", topic)
		// fmt.Println(urlBuilder(input))
		jsonData := searchHandler(parsedURLForAPI)
		err := json.Unmarshal([]byte(jsonData), &duckRes)
		if err != nil {
			fmt.Println("Error unmarshalling JSON:", err)
			panic(err)
		}
		fmt.Println(duckRes.RelatedTopics)
		// fmt.Println(jsonData)
		return
	} else {
		fmt.Println("Please enter a topic!")
		fmt.Println("Usage:\n    libai your topic")
		fmt.Println("Example:\n    libai what is ai")
	}
}
