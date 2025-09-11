// From the example in:
// https://developers.googleblog.com/en/announcing-genkit-go-10-and-enhanced-ai-assisted-development/?linkId=16710004
package recipes

import (
	"context"
	"fmt"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/core"
	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/googlegenai"
)

type Input struct {
	Ingredient          string `json:"ingredient" jsonschema:"description=Main ingredient or cuisine type"`
	DietaryRestrictions string `json:"dietaryRestrictions,omitempty" jsonschema:"description=Any dietary restrictions"`
}

type Recipe struct {
	Title             string   `json:"title"`
	Description       string   `json:"description"`
	PrepTimeInSeconds int      `json:"prepTimeInSeconds"`
	CookTimeInSeconds int      `json:"cookTimeInSeconds"`
	Servings          int      `json:"servings"`
	Ingredients       []string `json:"ingredients"`
	Instructions      []string `json:"instructions"`
	Tips              []string `json:"tips,omitempty"`
}

type Generator struct {
	gk   *genkit.Genkit
	flow *core.Flow[Input, Recipe, struct{}]
}

func (g *Generator) call(ctx context.Context, input Input) (Recipe, error) {
	if input.DietaryRestrictions == "" {
		input.DietaryRestrictions = "none"
	}
	prompt := fmt.Sprintf(`Create a recipe with the following requirements:\n%s`, input.Ingredient)
	recipe, _, err := genkit.GenerateData[Recipe](ctx, g.gk, ai.WithPrompt(prompt))
	if err != nil {
		return Recipe{}, fmt.Errorf("failed to generate recipe: %w", err)
	}
	return *recipe, nil
}

func (g *Generator) Generate(ctx context.Context, input Input) (Recipe, error) {
	recipe, err := g.flow.Run(ctx, input)
	if err != nil {
		return Recipe{}, fmt.Errorf("could not generate recipe: %w", err)
	}
	return recipe, nil
}

func NewGenerator(ctx context.Context, apikey string) *Generator {
	api := &googlegenai.GoogleAI{
		APIKey: apikey,
	}
	gk := genkit.Init(ctx,
		genkit.WithPlugins(api),
		genkit.WithDefaultModel("googleai/gemini-2.5-flash"),
	)
	g := &Generator{
		gk: gk,
	}
	g.flow = genkit.DefineFlow(gk, "recipeGeneratorFlow", g.call)
	return g
}
