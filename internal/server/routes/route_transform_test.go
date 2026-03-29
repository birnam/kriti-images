package routes

import (
	"strings"
	"testing"

	"github.com/kritihq/kriti-images/pkg/kritiimages"
)

func TestProcessOptionPassthruAliases(t *testing.T) {
	tests := []string{"passthru", "pass", "passthrough", "orig", "original", "none", "passthru=1", "pass=true"}

	for _, tt := range tests {
		option, _, err := processOption(tt)
		if err != nil {
			t.Fatalf("expected no error for %q, got %v", tt, err)
		}
		if option != kritiimages.Passthru {
			t.Fatalf("expected passthru option for %q, got %v", tt, option)
		}
	}
}

func TestGetContextFromStringPassthruAndOthers(t *testing.T) {
	options, dest, err := getContextFromString("width=250,passthrough,format=png")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if dest.Width != 0 {
		t.Fatalf("expected passthru to ignore width, got %d", dest.Width)
	}
	if dest.Format != "" {
		t.Fatalf("expected passthru to ignore format, got %q", dest.Format)
	}
	if !kritiimages.HasPassthruOption(options) {
		t.Fatal("expected passthru option to be set")
	}
}

func TestGetContextFromStringPassthruIgnoresInvalidTransforms(t *testing.T) {
	options, _, err := getContextFromString("passthru,width=not-a-number,fit=invalid-value")
	if err != nil {
		t.Fatalf("expected no error when passthru is present, got %v", err)
	}
	if !kritiimages.HasPassthruOption(options) {
		t.Fatal("expected passthru option to be set")
	}
}

func TestGetPassthruContentTypeSVG(t *testing.T) {
	contentType := getPassthruContentType("icons/logo.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`))
	if !strings.HasPrefix(contentType, "image/svg+xml") {
		t.Fatalf("expected image/svg+xml content type, got %q", contentType)
	}
}
