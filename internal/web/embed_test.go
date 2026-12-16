package web

import (
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCrawlerFiles(t *testing.T) {
	tests := []struct {
		path        string
		contentType string
		content     string
	}{
		{"/robots.txt", "text/plain", "Sitemap: https://rinconsoftware.cloud/sitemap.xml"},
		{"/sitemap.xml", "text/xml", "https://rinconsoftware.cloud/"},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, tt.path, nil))
			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", response.Code)
			}
			if contentType := response.Header().Get("Content-Type"); !strings.HasPrefix(contentType, tt.contentType) {
				t.Errorf("Content-Type = %q, want %q", contentType, tt.contentType)
			}
			if !strings.Contains(response.Body.String(), tt.content) {
				t.Errorf("response missing %q", tt.content)
			}
			if tt.path == "/sitemap.xml" {
				var sitemap struct {
					XMLName xml.Name `xml:"http://www.sitemaps.org/schemas/sitemap/0.9 urlset"`
					URLs    []string `xml:"url>loc"`
				}
				if err := xml.Unmarshal(response.Body.Bytes(), &sitemap); err != nil {
					t.Fatalf("invalid sitemap: %v", err)
				}
				if len(sitemap.URLs) != 1 || sitemap.URLs[0] != tt.content {
					t.Errorf("sitemap URLs = %v", sitemap.URLs)
				}
			}
		})
	}
}
