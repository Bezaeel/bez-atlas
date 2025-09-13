package main

import (
	"bez-atlas/api/http/controllers/recipes"
	"bez-atlas/config"
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/googlegenai"
	scalar "github.com/oSethoum/fiber-scalar"
)

// @title Bez-Atlas API
// @version 1.0
// @description This is the API documentation for Bez-Atlas.

// @host localhost:3000

func main() {
	// Load configuration
	_, err := config.LoadConfig()
	if err != nil {
		fmt.Println("cannot load config")
		os.Exit(1)
	}

	apiHttpServer := NewAPIServer()
	app := apiHttpServer.App()
	ctx := context.Background()

	// Initialize Genkit with the Google AI plugin

	g := genkit.Init(ctx,
		genkit.WithPlugins(&googlegenai.GoogleAI{}),
		genkit.WithDefaultModel("googleai/gemini-2.5-flash"),
	)

	// g := genkit.Init(ctx,
	// 	genkit.WithPlugins(&openai.OpenAI{
	// 		APIKey: os.Getenv("OPENAI_API_KEY"),
	// 	}),
	// 	genkit.WithDefaultModel("gpt-4o"),
	// )

	// Initialize controllers
	recipes.NewRecipeController(app, g)

	// Add Swagger handler
	app.Get("/docs", scalar.Handler(&scalar.Options{
		SpecURL:  "../../docs/swagger.json",
		SpecFile: "../../docs/swagger.json",
		Layout:   scalar.LayoutClassic,
		Theme:    scalar.ThemeSolarized,
		DarkMode: true,
		// other options can go here
	}))

	// Setup graceful shutdown
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-c
		fmt.Println("Shutting down gracefully...")
		os.Exit(0)
	}()

	// Start the server
	fmt.Println("Starting server on :3000")
	app.Listen(":3000")
}
