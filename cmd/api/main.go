package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/ClutchSkit/mtg_deck_analyzer/scryfall"
)

type apiDependencies struct {
	dataset map[string]scryfall.Card
}

type analyzeRequest struct {
	DeckList  string `json:"decklist"`
	Commander string `json:"commander"`
}

func (deps apiDependencies) analyze(w http.ResponseWriter, r *http.Request) {
	var request analyzeRequest
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&request)
	if err != nil {
		http.Error(w, "Invalid JSON request body", http.StatusBadRequest)
		return
	}
	request.DeckList = strings.TrimSpace(request.DeckList)
	if request.DeckList == "" {
		http.Error(w, "DeckList not supplied", http.StatusBadRequest)
		return
	}
	request.Commander = strings.TrimSpace(request.Commander)
	if request.Commander == "" {
		http.Error(w, "Commander not supplied", http.StatusBadRequest)
		return
	}
	fmt.Fprintf(w, "Commander: %s\nDeck:\n%s", request.Commander, request.DeckList)
}

func health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func main() {
	err := scryfall.PrepareDataset("data/oracle-cards.jsonl")
	if err != nil {
		fmt.Printf("Preparing the dataset failed: %v\n", err)
		os.Exit(1)
	}
	dataset, err := scryfall.LoadCards("data/oracle-cards.jsonl")
	if err != nil {
		fmt.Printf("Loading the dataset into a map failed: %v\n", err)
		os.Exit(1)
	}
	var dependencies apiDependencies
	dependencies.dataset = dataset
	fmt.Printf("Loaded %d cards from dataset\n", len(dataset))

	http.HandleFunc("GET /health", health)
	http.HandleFunc("POST /analyze", dependencies.analyze)
	err = http.ListenAndServe("localhost:8080", nil)
	if err != nil {
		fmt.Printf("Failed to create http server: %v", err)
		os.Exit(1)
	}
}
