package recipes

import "errors"

var (
	ErrRecipeNotFound     = errors.New("recipe not found")
	ErrIngredientNotFound = errors.New("ingredient not found")
	ErrStepNotFound       = errors.New("step not found")
)
