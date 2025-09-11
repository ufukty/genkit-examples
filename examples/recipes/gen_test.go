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

func TestOfficial(t *testing.T) {
	g := New(t.Context(), os.Getenv("GEMINI_API_KEY"))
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

	if isZero(r.PrepTime) {
		t.Error("assert, expected value for PrepTime")
	}

	if isZero(r.CookTime) {
		t.Error("assert, expected value for CookTime")
	}

	if isZero(r.Servings) {
		t.Error("assert, expected value for Servings")
	}

	// if isZero(r.Ingredients) {
	// 	t.Error("assert, expected value for Ingredients")
	// }

	// if isZero(r.Instructions) {
	// 	t.Error("assert, expected value for Instructions")
	// }

	// if isZero(r.Tips) {
	// 	t.Error("assert, expected value for Tips")
	// }

	fmt.Println(r)
}
