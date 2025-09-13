package v1

import (
	"github.com/firebase/genkit/go/genkit"
	"github.com/gofiber/fiber/v2"
)

type V1RecipeController struct {
	router fiber.Router
	g      *genkit.Genkit
}

func NewV1RecipeController(
	app *fiber.App,
	g *genkit.Genkit,
) *V1RecipeController {
	return &V1RecipeController{
		router: app.Group("/api/v1/recipes"),
		g:      g,
	}
}

func (ec *V1RecipeController) RegisterV1Routes() {

	// Register recipe routes
	ec.registerGenerateRecipeRoutes()
}
