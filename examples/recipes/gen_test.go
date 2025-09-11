package recipes

import (
	"fmt"
	"os"
	"testing"
)

func isZero[C comparable](t C) bool {
	z := new(C)
	return t == *z
}

// TODO: tests should be deterministic
func TestGenerator_Generate(t *testing.T) {
	g := NewGenerator(t.Context(), os.Getenv("GEMINI_API_KEY"))
	r, err := g.Generate(t.Context(), Input{
		Ingredient:          "avocado",
		DietaryRestrictions: "vegetarian",
	})
	if err != nil {
		t.Fatalf("act: %v", err)
	}

	if isZero(r.Title) {
		t.Error("assert, expected value for Title")
	}

	if isZero(r.Description) {
		t.Error("assert, expected value for Description")
	}

	if isZero(r.PrepTimeInSeconds) {
		t.Error("assert, expected value for PrepTimeInSeconds")
	}

	if isZero(r.CookTimeInSeconds) {
		t.Error("assert, expected value for CookTimeInSeconds")
	}

	if isZero(r.Servings) {
		t.Error("assert, expected value for Servings")
	}

	if len(r.Ingredients) == 0 {
		t.Error("assert, expected length for Ingredients > 0")
	}

	if len(r.Instructions) == 0 {
		t.Error("assert, expected length for Instructions > 0")
	}

	if len(r.Tips) == 0 {
		t.Error("assert, expected length for Tips > 0")
	}

	fmt.Println(r)
}
