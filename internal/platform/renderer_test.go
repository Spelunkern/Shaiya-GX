package platform

import (
	"slices"
	"testing"
)

func TestRendererChoicesRoundTrip(t *testing.T) {
	for _, choice := range RendererChoices() {
		if parsed, ok := ParseRenderer(choice.String()); !ok || parsed != choice {
			t.Fatalf("%v round trip returned %v, valid=%v", choice, parsed, ok)
		}
	}
	want := []RendererPreference{RendererAuto, RendererVulkan, RendererOpenGL}
	if choices := RendererChoices(); !slices.Equal(choices, want) {
		t.Fatalf("renderer choices: %v, want %v", choices, want)
	}
}
