package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strconv"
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
	// return "https://en.wikipedia.org/w/api.php?action=opensearch&search=" + parsedTopic + "&limit=5&format=json"
	return "https://en.wikipedia.org/w/api.php?action=query&list=search&srsearch=" + parsedTopic + "&srlimit=50&format=json"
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

type SearchResult struct {
	Title   string `json:"title"`
	Snippet string `json:"snippet"`
	PageID  int    `json:"pageid"`
}

type Query struct {
	Search []SearchResult `json:"search"`
}

type WikiResponse struct {
	Query Query `json:"query"`
}

func fetchResults(URLforAPI string) []SearchResult {
	jsonData := searchHandler(URLforAPI)
	var wikiRes WikiResponse
	err := json.Unmarshal([]byte(jsonData), &wikiRes)
	if err != nil {
		log.Fatal(err)
	}

	return wikiRes.Query.Search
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

		queryRes := fetchResults(parsedURLForAPI)

		re := regexp.MustCompile(`<.*?>`)
		pageSize := 10
		currentIndex := 0
		for i, value := range queryRes {
			cleanTitle := re.ReplaceAllString(value.Title, "")
			cleanSnippet := re.ReplaceAllString(value.Snippet, "")
			baseURLforID := "https://en.wikipedia.org/?curid="
			actualArticleURL := baseURLforID + strconv.Itoa(value.PageID)
			fmt.Printf("%d. %s\n%s\n%s\n\n", i+1, cleanTitle, actualArticleURL, cleanSnippet)
			var input string
			fmt.Scanln(&input)
			choice := input[0]
			choice := strings.ToLower(string(input[0]))
			switch choice {
			case 'n':
			}
		}
	} else {
		fmt.Println("Please enter a topic!")
		fmt.Println("Usage:\n    searchup your topic")
		fmt.Println("Example:\n    searchup what is ai")
	}
}
