package recipes

import (
	"fmt"
	"strconv"
	"strings"
)

func printslice(ss []string) string {
	ls := ""
	for _, v := range ss {
		ls += fmt.Sprintf("\n - %s", v)
	}
	return ls
}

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
		"Title":             r.Title,
		"Description":       r.Description,
		"PrepTimeInSeconds": strconv.Itoa(r.PrepTimeInSeconds),
		"CookTimeInSeconds": strconv.Itoa(r.CookTimeInSeconds),
		"Servings":          strconv.Itoa(r.Servings),
		"Ingredients":       printslice(r.Ingredients),
		"Instructions":      printslice(r.Instructions),
		"Tips":              printslice(r.Tips),
	})
}
