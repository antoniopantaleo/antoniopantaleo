package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"time"
)

var (
	jokeRegex = regexp.MustCompile(
		`(?s)(<!-- script:start JOKE -->).*?(<!-- script:end JOKE -->)`,
	)
	dateRegex = regexp.MustCompile(
		`(<!-- script:start TODAY -->).*?(<!-- script:end TODAY -->)`,
	)
)

type jokeResponse struct {
	Question string `json:"setup"`
	Answer   string `json:"delivery"`
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	data, err := os.ReadFile("README.md")
	if err != nil {
		return fmt.Errorf("Error reading file: %w", err)
	}

	const url = "https://v2.jokeapi.dev/joke/Programming?type=twopart"
	response, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("Error fetching the joke: %w", err)
	}
	defer response.Body.Close()
	var joke jokeResponse
	err = json.NewDecoder(response.Body).Decode(&joke)
	if err != nil {
		return fmt.Errorf("Error decoding the joke: %w", err)
	}

	newData := replaceJoke(data, joke, time.Now())
	if err := os.WriteFile("README.md", newData, 0644); err != nil {
		return fmt.Errorf("Error writing file: %w", err)
	}
	return nil
}

func replaceJoke(data []byte, joke jokeResponse, today time.Time) []byte {
	jokeContent := fmt.Appendf(
		nil,
		"<!-- script:start JOKE -->\n%s\n\n%s\n<!-- script:end JOKE -->",
		fmt.Sprintf("**%s**", joke.Question),
		fmt.Sprintf("*%s*", joke.Answer),
	)
	dateContent := fmt.Appendf(
		nil,
		"<!-- script:start TODAY --> (%s) <!-- script:end TODAY -->",

		today.Format("02/01/2006"),
	)

	data = jokeRegex.ReplaceAllLiteral(data, jokeContent)
	data = dateRegex.ReplaceAllLiteral(data, dateContent)

	return data
}
