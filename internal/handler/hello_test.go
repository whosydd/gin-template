package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestHelloHandler_Hello(t *testing.T) {
	gin.SetMode(gin.TestMode)

	handler := NewHelloHandler()
	router := gin.New()
	router.GET("/hello", handler.Hello)

	req := httptest.NewRequest(http.MethodGet, "/hello", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	expected := `{"message":"hello world"}`
	if w.Body.String() != expected {
		t.Errorf("expected body %s, got %s", expected, w.Body.String())
	}
}

func TestHelloHandler_HelloName(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name     string
		param    string
		expected string
	}{
		{"simple name", "Alice", `{"message":"hello Alice"}`},
		{"another name", "Bob", `{"message":"hello Bob"}`},
		{"chinese name", "小明", `{"message":"hello 小明"}`},
	}

	handler := NewHelloHandler()
	router := gin.New()
	router.GET("/hello/:name", handler.HelloName)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/hello/"+tt.param, nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			if w.Code != http.StatusOK {
				t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
			}

			if w.Body.String() != tt.expected {
				t.Errorf("expected body %s, got %s", tt.expected, w.Body.String())
			}
		})
	}
}
