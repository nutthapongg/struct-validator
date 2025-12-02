package main

import (
	"fmt"
	"strings"
	"time"
)

// Custom validator: Thai phone number
func validateThaiPhone(value interface{}, params []string) error {
	phone, ok := value.(string)
	if !ok {
		return fmt.Errorf("must be a string")
	}

	phone = strings.ReplaceAll(phone, "-", "")
	phone = strings.ReplaceAll(phone, " ", "")

	if len(phone) != 10 {
		return fmt.Errorf("must be 10 digits")
	}

	if phone[0] != '0' {
		return fmt.Errorf("must start with 0")
	}

	for _, c := range phone {
		if c < '0' || c > '9' {
			return fmt.Errorf("must contain only digits")
		}
	}

	return nil
}

// Custom validator: Future date
func validateFutureDate(value interface{}, params []string) error {
	dateStr, ok := value.(string)
	if !ok {
		return fmt.Errorf("must be a string")
	}

	layout := "2006-01-02"
	date, err := time.Parse(layout, dateStr)
	if err != nil {
		return fmt.Errorf("invalid date format (use YYYY-MM-DD)")
	}

	if date.Before(time.Now()) {
		return fmt.Errorf("must be a future date")
	}

	return nil
}

// Custom validator: Strong password
func validateStrongPassword(value interface{}, params []string) error {
	password, ok := value.(string)
	if !ok {
		return fmt.Errorf("must be a string")
	}

	if len(password) < 8 {
		return fmt.Errorf("must be at least 8 characters")
	}

	hasUpper := false
	hasLower := false
	hasDigit := false
	hasSpecial := false

	for _, c := range password {
		switch {
		case c >= 'A' && c <= 'Z':
			hasUpper = true
		case c >= 'a' && c <= 'z':
			hasLower = true
		case c >= '0' && c <= '9':
			hasDigit = true
		case strings.ContainsRune("!@#$%^&*()_+-=[]{}|;:,.<>?", c):
			hasSpecial = true
		}
	}

	if !hasUpper || !hasLower || !hasDigit || !hasSpecial {
		return fmt.Errorf("must contain uppercase, lowercase, digit, and special character")
	}

	return nil
}

// Example structs using custom validators
type UserRegistration struct {
	Username    string `validate:"required,min=3"`
	Email       string `validate:"required,email"`
	Password    string `validate:"required,strong_password"`
	PhoneNumber string `validate:"required,thai_phone"`
}

type Event struct {
	Name      string `validate:"required"`
	EventDate string `validate:"required,future_date"`
}

// func main() {
// 	v := validator.New()

// 	// Register custom validators
// 	v.RegisterValidator("thai_phone", validateThaiPhone)
// 	v.RegisterValidator("future_date", validateFutureDate)
// 	v.RegisterValidator("strong_password", validateStrongPassword)

// 	fmt.Println("=== Example 1: Valid User Registration ===")
// 	user1 := UserRegistration{
// 		Username:    "john_doe",
// 		Email:       "john@example.com",
// 		Password:    "MyP@ssw0rd123",
// 		PhoneNumber: "0812345678",
// 	}

// 	if err := v.Validate(user1); err != nil {
// 		fmt.Printf("❌ Validation failed: %v\n", err)
// 	} else {
// 		fmt.Println("✓ User registration validated!")
// 	}

// 	fmt.Println("\n=== Example 2: Invalid User Registration ===")
// 	user2 := UserRegistration{
// 		Username:    "ab",
// 		Email:       "invalid",
// 		Password:    "weak",
// 		PhoneNumber: "123",
// 	}

// 	if err := v.Validate(user2); err != nil {
// 		fmt.Printf("❌ Validation failed:\n%v\n", err)
// 	}

// 	fmt.Println("\n=== Example 3: Valid Event ===")
// 	event1 := Event{
// 		Name:      "Tech Conference 2026",
// 		EventDate: "2026-12-31",
// 	}

// 	if err := v.Validate(event1); err != nil {
// 		fmt.Printf("❌ Validation failed: %v\n", err)
// 	} else {
// 		fmt.Println("✓ Event validated!")
// 	}

// 	fmt.Println("\n=== Example 4: Invalid Event (Past Date) ===")
// 	event2 := Event{
// 		Name:      "Past Event",
// 		EventDate: "2020-01-01",
// 	}

// 	if err := v.Validate(event2); err != nil {
// 		fmt.Printf("❌ Validation failed: %v\n", err)
// 	}
// }
