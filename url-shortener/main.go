package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strings"
	"sync"
	"time"
)

type URL struct {
    ID          string    `json:"id"`
    OriginalURL string    `json:"url"`
    ShortCode   string    `json:"shortCode"`
    AccessCount int       `json:"accessCount"`
    CreatedAt   time.Time `json:"createdAt"`
    UpdatedAt   time.Time `json:"updatedAt"`
}

var (
    urls = make(map[string]*URL)
    mu   sync.RWMutex
)

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
const shortCodeLength = 6

func generateShortCode() string {
    b := make([]byte, shortCodeLength)
    for i := range b {
        b[i] = charset[rand.Intn(len(charset))]
    }
    return string(b)
}

func generateID() string {
    return fmt.Sprintf("%d", time.Now().UnixNano())
}

func main() {
    rand.Seed(time.Now().UnixNano())

    http.HandleFunc("/api/shorten", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Access-Control-Allow-Origin", "*")
        w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
        
        if r.Method == "OPTIONS" {
            w.WriteHeader(http.StatusOK)
            return
        }

        if r.Method != "POST" {
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
            return
        }

        var request struct {
            URL string `json:"url"`
        }

        if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
            http.Error(w, "Invalid JSON", http.StatusBadRequest)
            return
        }

        if !strings.HasPrefix(request.URL, "http://") && !strings.HasPrefix(request.URL, "https://") {
            http.Error(w, "Invalid URL format", http.StatusBadRequest)
            return
        }

        mu.Lock()
        defer mu.Unlock()

        var shortCode string
        for {
            shortCode = generateShortCode()
            if _, exists := urls[shortCode]; !exists {
                break
            }
        }

        url := &URL{
            ID:          generateID(),
            OriginalURL: request.URL,
            ShortCode:   shortCode,
            AccessCount: 0,
            CreatedAt:   time.Now(),
            UpdatedAt:   time.Now(),
        }

        urls[shortCode] = url

        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusCreated)
        json.NewEncoder(w).Encode(url)
    })

    http.HandleFunc("/api/shorten/", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Access-Control-Allow-Origin", "*")
        w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
        
        if r.Method == "OPTIONS" {
            w.WriteHeader(http.StatusOK)
            return
        }

        path := strings.TrimPrefix(r.URL.Path, "/api/shorten/")
        if path == "" {
            http.Error(w, "Short code required", http.StatusBadRequest)
            return
        }

        if strings.HasSuffix(path, "/stats") {
            shortCode := strings.TrimSuffix(path, "/stats")
            mu.RLock()
            url, exists := urls[shortCode]
            mu.RUnlock()

            if !exists {
                http.Error(w, "URL not found", http.StatusNotFound)
                return
            }

            w.Header().Set("Content-Type", "application/json")
            json.NewEncoder(w).Encode(url)
            return
        }

        shortCode := path

        switch r.Method {
        case "GET":
            mu.RLock()
            url, exists := urls[shortCode]
            mu.RUnlock()

            if !exists {
                http.Error(w, "URL not found", http.StatusNotFound)
                return
            }

            w.Header().Set("Content-Type", "application/json")
            json.NewEncoder(w).Encode(url)

        case "PUT":
            var request struct {
                URL string `json:"url"`
            }

            if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
                http.Error(w, "Invalid JSON", http.StatusBadRequest)
                return
            }

            if !strings.HasPrefix(request.URL, "http://") && !strings.HasPrefix(request.URL, "https://") {
                http.Error(w, "Invalid URL format", http.StatusBadRequest)
                return
            }

            mu.Lock()
            defer mu.Unlock()

            url, exists := urls[shortCode]
            if !exists {
                http.Error(w, "URL not found", http.StatusNotFound)
                return
            }

            url.OriginalURL = request.URL
            url.UpdatedAt = time.Now()

            w.Header().Set("Content-Type", "application/json")
            json.NewEncoder(w).Encode(url)

        case "DELETE":
            mu.Lock()
            defer mu.Unlock()

            if _, exists := urls[shortCode]; !exists {
                http.Error(w, "URL not found", http.StatusNotFound)
                return
            }

            delete(urls, shortCode)
            w.WriteHeader(http.StatusNoContent)

        default:
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        }
    })

    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        if r.URL.Path == "/" {
            fmt.Fprintf(w, "URL Shortener API is running on port 3000!\n")
            fmt.Fprintf(w, "Use POST /api/shorten to create short URLs.\n")
            return
        }

        shortCode := strings.TrimPrefix(r.URL.Path, "/")
        mu.Lock()
        url, exists := urls[shortCode]
        if exists {
            url.AccessCount++
        }
        mu.Unlock()

        if !exists {
            http.Error(w, "URL not found", http.StatusNotFound)
            return
        }

        http.Redirect(w, r, url.OriginalURL, http.StatusFound)
    })

    http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(map[string]string{"status": "OK"})
    })

    // استفاده از پورت 3000
    fmt.Println("Starting server on :3000")
    log.Fatal(http.ListenAndServe(":3000", nil))
}