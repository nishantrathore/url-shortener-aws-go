package shortener

import "testing"

func TestValidateURL(t *testing.T) {
	if err := ValidateURL("https://example.com"); err != nil {
		t.Fatalf("expected valid url, got %v", err)
	}
	if err := ValidateURL("ftp://example.com"); err == nil {
		t.Fatal("expected invalid url")
	}
}
