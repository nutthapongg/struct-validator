package main

import (
	"encoding/json"
	"log"
	"net/http"
	"struct-validator/validator"
)

var v = validator.New()

// API Request DTOs
type CreateUserRequest struct {
	Username string `json:"username" validate:"required,min=3,max=20"`
	Email    string `json:"email" validate:"required,email"`
	Age      int    `json:"age" validate:"required,min=18"`
	Password string `json:"password" validate:"required,min=8"`
}

type CreateProductRequest struct {
	Name     string  `json:"name" validate:"required"`
	Price    float64 `json:"price" validate:"required,positive"`
	Stock    int     `json:"stock" validate:"required,min=0"`
	Category string  `json:"category" validate:"required,in=electronics|clothing|food"`
}

// Response helpers
type ErrorResponse struct {
	Error  string            `json:"error"`
	Fields map[string]string `json:"fields,omitempty"`
}

type SuccessResponse struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func sendJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

func sendValidationError(w http.ResponseWriter, err error) {
	fields := make(map[string]string)

	if validationErrs, ok := err.(validator.ValidationErrors); ok {
		for _, e := range validationErrs {
			fields[e.Field] = e.Message
		}
	}

	sendJSON(w, http.StatusBadRequest, ErrorResponse{
		Error:  "Validation failed",
		Fields: fields,
	})
}

// HTTP Handlers
func createUserHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Error: "Method not allowed"})
		return
	}

	var req CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Invalid JSON"})
		return
	}

	if err := v.Validate(req); err != nil {
		sendValidationError(w, err)
		return
	}

	sendJSON(w, http.StatusOK, SuccessResponse{
		Message: "User created successfully",
		Data: map[string]interface{}{
			"username": req.Username,
			"email":    req.Email,
		},
	})
}

func createProductHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Error: "Method not allowed"})
		return
	}

	var req CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Invalid JSON"})
		return
	}

	if err := v.Validate(req); err != nil {
		sendValidationError(w, err)
		return
	}

	sendJSON(w, http.StatusOK, SuccessResponse{
		Message: "Product created successfully",
		Data: map[string]interface{}{
			"name":  req.Name,
			"price": req.Price,
		},
	})
}

func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	sendJSON(w, http.StatusOK, SuccessResponse{
		Message: "OK",
		Data: map[string]string{
			"status": "healthy",
		},
	})
}

func main() {
	http.HandleFunc("/health", healthCheckHandler)
	http.HandleFunc("/api/users", createUserHandler)
	http.HandleFunc("/api/products", createProductHandler)

	port := ":8080"
	log.Printf("🚀 Server starting on port %s", port)
	log.Println("📝 Available endpoints:")
	log.Println("   GET  /health")
	log.Println("   POST /api/users")
	log.Println("   POST /api/products")

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
