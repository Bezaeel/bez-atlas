# Bez-Atlas 🧠🍳

**An AI-Powered Recipe Generation Demo Project**

Bez-Atlas is a demonstration project showcasing the power of **Firebase Genkit** for building AI-powered applications in Go. This project generates personalized recipes using Google's Gemini AI model through a clean REST API.

## 🚀 Features

- **AI Recipe Generation**: Generate personalized recipes based on ingredients and dietary restrictions
- **Google Gemini Integration**: Powered by Google's Gemini 2.5 Flash model via Firebase Genkit
- **RESTful API**: Clean HTTP API with Swagger documentation
- **Structured Output**: AI generates well-structured recipe data with ingredients, instructions, and tips
- **Modern Go Architecture**: Built with Fiber web framework and clean architecture patterns

## 🛠️ Tech Stack

- **Backend**: Go 1.24.2
- **Web Framework**: [Fiber v2](https://github.com/gofiber/fiber)
- **AI Framework**: [Firebase Genkit](https://firebase.google.com/docs/genkit)
- **AI Model**: Google Gemini 2.5 Flash
- **API Documentation**: Swagger/OpenAPI with Scalar UI
- **Configuration**: Viper for environment management

## 📋 Prerequisites

- Go 1.24.2 or later
- Google AI API Key (Gemini)
- Make (optional, for build automation)

## 🔧 Setup

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd bez-atlas
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Set up environment variables**
   Create a `.env` file in the root directory:
   ```bash
   GEMINI_API_KEY=your_gemini_api_key_here
   ```

4. **Generate Swagger documentation**
   ```bash
   make swagger
   ```

5. **Run the application**
   ```bash
   make run-http
   ```

   Or run directly:
   ```bash
   cd cmd/http-server && genkit start -- go run .
   ```

The server will start on `http://localhost:3000`

## 📚 API Documentation

Once the server is running, visit:
- **Swagger UI**: `http://localhost:3000/docs`
- **API Base URL**: `http://localhost:3000/api/v1`

## 🍳 Usage Example

### Generate a Recipe

**POST** `/api/v1/recipes`

```json
{
  "ingredient": "chicken",
  "dietaryRestrictions": "gluten-free"
}
```

**Response:**
```json
{
  "response": {
    "title": "Gluten-Free Herb-Crusted Chicken",
    "description": "A delicious gluten-free chicken recipe...",
    "prepTime": "15 minutes",
    "cookTime": "25 minutes",
    "servings": 4,
    "ingredients": [
      "4 boneless chicken breasts",
      "1 cup gluten-free breadcrumbs",
      "2 tbsp olive oil",
      "..."
    ],
    "instructions": [
      "Preheat oven to 400°F",
      "Season chicken with salt and pepper",
      "..."
    ],
    "tips": [
      "Let chicken rest for 5 minutes before serving",
      "Use fresh herbs for best flavor"
    ]
  }
}
```

### API Response Screenshot

![Recipe Generation Response](./response_screenshot.png)

*Example of a generated recipe response showing structured AI output*

## 🏗️ Project Structure

```
bez-atlas/
├── api/
│   └── http/
│       └── controllers/
│           └── recipes/
│               ├── recipe.controller.go      # Main controller factory
│               └── v1/
│                   ├── v1.go                # V1 controller with route builder
│                   └── generate-recipe.endpoint.go  # Recipe generation endpoint
├── cmd/
│   └── http-server/
│       ├── main.go                          # Application entry point
│       └── http_server.go                   # HTTP server setup
├── config/
│   └── config.go                            # Configuration management
├── docs/                                    # Swagger documentation
├── go.mod                                   # Go module dependencies
├── Makefile                                 # Build automation
└── README.md
```

## 🤖 AI Integration Details

This project demonstrates several key Genkit concepts:

### 1. **Genkit Initialization**
```go
g := genkit.Init(ctx,
    genkit.WithPlugins(&googlegenai.GoogleAI{}),
    genkit.WithDefaultModel("googleai/gemini-2.5-flash"),
)
```

### 2. **Structured Data Generation**
The project uses Genkit's `GenerateData` function to create structured recipe objects:

```go
recipe, _, err := genkit.GenerateData[Recipe](c.Context(), ec.g,
    ai.WithPrompt(prompt),
)
```

### 3. **Type-Safe AI Output**
Recipes are generated with a predefined Go struct, ensuring type safety:

```go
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
```

## 🚀 Available Commands

```bash
make run-http     # Run the application
make swagger      # Generate Swagger documentation
make build        # Build the application
make clean        # Clean build artifacts
make all          # Run clean, swagger, and run
```

## 🔍 Key Features Demonstrated

1. **Firebase Genkit Integration**: Shows how to integrate Genkit with Google AI models
2. **Structured AI Output**: Demonstrates type-safe AI response generation
3. **Clean Architecture**: Modular controller structure with route builders
4. **API Documentation**: Auto-generated Swagger docs with Scalar UI
5. **Configuration Management**: Environment-based configuration with Viper
6. **Modern Go Patterns**: Clean separation of concerns and dependency injection


## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🙏 Acknowledgments

- [Firebase Genkit](https://firebase.google.com/docs/genkit) for the AI framework
- [Google Gemini](https://ai.google.dev/) for the AI model
- [Fiber](https://github.com/gofiber/fiber) for the web framework
- [Scalar](https://github.com/oSethoum/fiber-scalar) for the API documentation UI

---

**Built with ❤️ and AI** - Demonstrating the future of intelligent applications with Firebase Genkit and Go.