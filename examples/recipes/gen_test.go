package recipes

import (
	"fmt"
	"os"
	"testing"
)

func TestOfficial(t *testing.T) {
	g := New(t.Context(), os.Getenv("GEMINI_API_KEY"))
	r, err := g.Generate(t.Context(), Input{
		Ingredient:          "avocado",
		DietaryRestrictions: "vegetarian",
	})
	if err != nil {
		t.Fatalf("act: %v", err)
	}

	if r.Title == "" {
		t.Error("expected title")
	}

	fmt.Println(r)
}
