package engine

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	cfg := DefaultConfig()
	client := New(cfg)

	if client.BaseURL != cfg.BaseURL {
		t.Errorf("BaseURL = %q, want %q", client.BaseURL, cfg.BaseURL)
	}
	if client.Model != cfg.Model {
		t.Errorf("Model = %q, want %q", client.Model, cfg.Model)
	}
	if client.Timeout != cfg.Timeout {
		t.Errorf("Timeout = %v, want %v", client.Timeout, cfg.Timeout)
	}
}

func TestClient_IsAvailable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != APIPathTags {
			t.Errorf("Expected path %s, got %s", APIPathTags, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := New(Config{
		BaseURL: server.URL,
		Timeout: 1 * time.Second,
	})

	if !client.IsAvailable() {
		t.Error("IsAvailable() = false, want true")
	}
}

func TestClient_ListModels(t *testing.T) {
	mockModels := ModelsResponse{
		Models: []ModelInfo{
			{Name: "model1", Size: 123},
			{Name: "model2", Size: 456},
		},
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != APIPathTags {
			t.Errorf("Expected path %s, got %s", APIPathTags, r.URL.Path)
		}
		json.NewEncoder(w).Encode(mockModels)
	}))
	defer server.Close()

	client := New(Config{
		BaseURL: server.URL,
		Timeout: 1 * time.Second,
	})

	models, err := client.ListModels()
	if err != nil {
		t.Fatalf("ListModels() error = %v", err)
	}

	if len(models) != 2 {
		t.Errorf("Expected 2 models, got %d", len(models))
	}
	if models[0].Name != "model1" {
		t.Errorf("Model[0].Name = %q, want 'model1'", models[0].Name)
	}
}

func TestClient_ChatSync(t *testing.T) {
	mockResponse := ChatResponse{
		Model: "llama3.2",
		Message: Message{
			Role:    "assistant",
			Content: "Hello there!",
		},
		Done: true,
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == APIPathTags {
			json.NewEncoder(w).Encode(ModelsResponse{
				Models: []ModelInfo{{Name: "llama3.2"}},
			})
			return
		}

		if r.URL.Path != APIPathChat {
			t.Errorf("Expected path %s, got %s", APIPathChat, r.URL.Path)
			return
		}

		var req ChatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("Failed to decode request: %v", err)
			return
		}

		if req.Stream {
			t.Error("Expected stream=false for ChatSync")
		}

		json.NewEncoder(w).Encode(mockResponse)
	}))
	defer server.Close()

	client := New(Config{
		BaseURL: server.URL,
		Timeout: 1 * time.Second,
		Model:   "llama3.2",
	})

	messages := []Message{{Role: "user", Content: "Hi"}}
	response, err := client.ChatSync(context.Background(), messages)
	if err != nil {
		t.Fatalf("ChatSync() error = %v", err)
	}

	if response != "Hello there!" {
		t.Errorf("Response = %q, want 'Hello there!'", response)
	}
}

func TestClient_Chat_Streaming(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == APIPathTags {
			json.NewEncoder(w).Encode(ModelsResponse{
				Models: []ModelInfo{{Name: "llama3.2"}},
			})
			return
		}

		flusher, ok := w.(http.Flusher)
		if !ok {
			t.Fatal("Expected http.ResponseWriter to be an http.Flusher")
		}

		chunks := []ChatResponse{
			{Model: "llama3.2", Message: Message{Role: "assistant", Content: "Hello"}, Done: false},
			{Model: "llama3.2", Message: Message{Role: "assistant", Content: " world"}, Done: false},
			{Model: "llama3.2", Message: Message{Role: "assistant", Content: "!"}, Done: true},
		}

		for _, chunk := range chunks {
			data, _ := json.Marshal(chunk)
			w.Write(data)
			w.Write([]byte("\n"))
			flusher.Flush()
		}
	}))
	defer server.Close()

	client := New(Config{
		BaseURL: server.URL,
		Timeout: 1 * time.Second,
		Model:   "llama3.2",
	})

	messages := []Message{{Role: "user", Content: "Hi"}}
	outChan, errChan := client.Chat(context.Background(), messages)

	var fullResponse string
	done := false
	for !done {
		select {
		case chunk, ok := <-outChan:
			if !ok {
				done = true
			} else {
				fullResponse += chunk
			}
		case err := <-errChan:
			if err != nil {
				t.Fatalf("Chat() error channel received: %v", err)
			}
		}
	}

	if fullResponse != "Hello world!" {
		t.Errorf("Chat() response = %q, want 'Hello world!'", fullResponse)
	}
}
