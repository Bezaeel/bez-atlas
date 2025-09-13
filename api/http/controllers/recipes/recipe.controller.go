package recipes

import (
	v1 "bez-atlas/api/http/controllers/recipes/v1"

	"github.com/firebase/genkit/go/genkit"
	"github.com/gofiber/fiber/v2"
)

type RecipeController struct {
	Router fiber.Router
	genkit *genkit.Genkit
}

func NewRecipeController(
	app *fiber.App,
	genkit *genkit.Genkit,
) {
	v1Controller := v1.NewV1RecipeController(app, genkit)
	v1Controller.RegisterV1Routes()
}
