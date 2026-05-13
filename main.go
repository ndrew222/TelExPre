package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

type Message struct {
	ID           int          `json:"id"`
	From         string       `json:"from"`
	Date         string       `json:"date"`
	MediaType    string       `json:"media_type"`
	TextEntities []TextEntity `json:"text"`
}

type TextEntity struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type Export struct {
	Messages json.RawMessage `json:"messages"`
}

func main() {
	jsonPath := os.Args[1]
	file, err := os.Open(jsonPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		return
	}
	data, err := io.ReadAll(file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		return
	}
}
