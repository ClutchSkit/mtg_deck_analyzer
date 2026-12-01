package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAnalyzeValidation(t *testing.T) {
	tests := []struct {
		name           string
		body           string
		expectedStatus int
		expectedBody   string
	}{
		{
			name:           "Malformed JSON",
			body:           `{"decklist":`,
			expectedStatus: http.StatusBadRequest,
			expectedBody:   "Invalid JSON request body",
		},
		{
			name:           "Empty JSON object",
			body:           `{}`,
			expectedStatus: http.StatusBadRequest,
			expectedBody:   "DeckList not supplied",
		},
		{
			name:           "Missing decklist",
			body:           `{"commander":"Atraxa"}`,
			expectedStatus: http.StatusBadRequest,
			expectedBody:   "DeckList not supplied",
		},
		{
			name:           "Missing commander",
			body:           `{"decklist":"1 Sol Ring"}`,
			expectedStatus: http.StatusBadRequest,
			expectedBody:   "Commander not supplied",
		},
		{
			name:           "Whitespace decklist",
			body:           `{"decklist":"   ","commander":"Atraxa"}`,
			expectedStatus: http.StatusBadRequest,
			expectedBody:   "DeckList not supplied",
		},
		{
			name:           "Whitespace commander",
			body:           `{"decklist":"1 Sol Ring","commander":"   "}`,
			expectedStatus: http.StatusBadRequest,
			expectedBody:   "Commander not supplied",
		},
		{
			name:           "Incorrect JSON field type",
			body:           `{"decklist":123,"commander":"Atraxa"}`,
			expectedStatus: http.StatusBadRequest,
			expectedBody:   "Invalid JSON request body",
		},
		{
			name:           "Valid request",
			body:           `{"decklist":"1 Sol Ring","commander":"Atraxa"}`,
			expectedStatus: http.StatusOK,
			expectedBody:   "Commander: Atraxa\nDeck:\n1 Sol Ring",
		},
		{
			name:           "Valid request with whitespace",
			body:           `{"decklist":"  1 Sol Ring  ","commander":"  Atraxa  "}`,
			expectedStatus: http.StatusOK,
			expectedBody:   "Commander: Atraxa\nDeck:\n1 Sol Ring",
		},
	}

	var deps apiDependencies

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(
				http.MethodPost,
				"/analyze",
				strings.NewReader(tt.body),
			)
			req.Header.Set("Content-Type", "application/json")

			recorder := httptest.NewRecorder()

			deps.analyze(recorder, req)

			assert.Equal(t, tt.expectedStatus, recorder.Code)
			assert.Equal(t, tt.expectedBody, strings.TrimSpace(recorder.Body.String()))
		})
	}
}
