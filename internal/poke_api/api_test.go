package poke_api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"github.com/ObsMob/pokedex/internal/poke_cache"
	"time"
)


func TestGetLocationAreas(t *testing.T) {
	expected := locationAreasList{
		Count: 1,
		Results: []struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		}{
			{Name: "kanto", URL: "https://pokeapi.co/api/v2/location-area/1/"},
		},
	}
	interval := 10 * time.Second
	
	t.Run("nil URL returns error", func(t *testing.T) {
		cache := poke_cache.NewCache(interval)
		_, err := GetLocationAreas(nil, cache)
		if err == nil {
			t.Errorf("expected error for nil URL, got nil")
		}
	})

	t.Run("cache hit returns data", func(t *testing.T) {
		cache := poke_cache.NewCache(interval)

		bytes, _ := json.Marshal(expected)
		cache.Add("http://cached-url", bytes)

		url := "http://cached-url"
		got, err := GetLocationAreas(&url, cache)

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Count != expected.Count {
			t.Errorf("expected count %d, got %d", expected.Count, got.Count)
		}
		if got.Results[0].Name != expected.Results[0].Name {
			t.Errorf("expected result name %q, got %q", expected.Results[0].Name, got.Results[0].Name)
		}
	})

	t.Run("cache miss hits server and stores data", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewEncoder(w).Encode(expected)
		}))
		defer server.Close()

		cache := poke_cache.NewCache(interval)
		url := server.URL

		got, err := GetLocationAreas(&url, cache)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !reflect.DeepEqual(got.Results, expected.Results) {
			t.Errorf("expected results %+v, got %+v", expected.Results, got.Results)
		}

		if _, ok := cache.Get(url); !ok {
			t.Errorf("expected cache to contain URL %q", url)
		}
	})

	t.Run("bad JSON returns error", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("not-json"))
		}))
		defer server.Close()

		cache := poke_cache.NewCache(interval)
		url := server.URL

		_, err := GetLocationAreas(&url, cache)
		if err == nil {
			t.Errorf("expected error for bad JSON, got nil")
		}
	})
}
