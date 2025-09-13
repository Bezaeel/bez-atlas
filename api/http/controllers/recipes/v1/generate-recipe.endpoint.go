package v1

import (
	"fmt"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	"github.com/gofiber/fiber/v2"
)

func (ec *V1RecipeController) registerGenerateRecipeRoutes() {
	ec.router.Post("/", ec.GenerateRecipe)
}

// GenerateRecipes godoc
// @Summary Generate Recipes
// @Description Generate Recipes
// @Tags recipes
// @Produce json
// @Security BearerAuth
// @Success 200 {object} interface{}
// @Failure 400 {object} interface{}
// @Failure 404 {object} interface{}
// @Router /api/v1/recipes [post]
func (ec *V1RecipeController) GenerateRecipe(c *fiber.Ctx) error {
	var req RecipeRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}
	// Create a prompt based on the input
	dietaryRestrictions := req.DietaryRestrictions
	if dietaryRestrictions == "" {
		dietaryRestrictions = "none"
	}

	prompt := fmt.Sprintf(`Create a recipe with the following requirements:
				Main ingredient: %s
				Dietary restrictions: %s`, req.Ingredient, dietaryRestrictions)

	// Generate structured recipe data using the same schema
	recipe, _, err := genkit.GenerateData[Recipe](c.Context(), ec.g,
		ai.WithPrompt(prompt),
	)
	if err != nil {
		return fmt.Errorf("failed to generate recipe: %w", err)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"response": recipe,
	})
}


type RecipeRequest struct {
	Ingredient          string `json:"ingredient" jsonschema:"description=Main ingredient or cuisine type"`
	DietaryRestrictions string `json:"dietaryRestrictions,omitempty" jsonschema:"description=Any dietary restrictions"`
}


type Recipe struct {
	Title        string   `json:"title"`
	Description  string   `json:"description"`
	PrepTime     string   `json:"prepTime"`
	CookTime     string   `json:"cookTime"`
	Servings     int      `json:"servings"`
	Ingredients  []string `json:"ingredients"`
	Instructions []string `json:"instructions"`
	Tips         []string `json:"tips,omitempty"`
}
