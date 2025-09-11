package recipes

import (
	"fmt"
	"strconv"
	"strings"
)

func printmap(m map[string]string) string {
	ss := []string{}
	for k, v := range m {
		ss = append(ss, fmt.Sprintf("%s: %s", k, v))
	}
	return strings.Join(ss, "\n")
}

func (i Input) String() string {
	return printmap(map[string]string{
		"Ingredient":           i.Ingredient,
		"Dietary Restrictions": i.DietaryRestrictions,
	})
}

func (r Recipe) String() string {
	return printmap(map[string]string{
		"Title":        r.Title,
		"Description":  r.Description,
		"PrepTime":     r.PrepTime,
		"CookTime":     strconv.Itoa(r.CookTime),
		"Servings":     strconv.Itoa(r.Servings),
		"Ingredients":  strings.Join(r.Ingredients, ", "),
		"Instructions": strings.Join(r.Instructions, ", "),
		"Tips":         strings.Join(r.Tips, ", "),
	})
}
