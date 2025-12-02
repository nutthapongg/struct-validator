package main

import (
	"fmt"
	"struct-validator/validator"
)

// User struct with validation tags
type User struct {
	Username string `validate:"required,min=3,max=20"`
	Email    string `validate:"required,email"`
	Age      int    `validate:"required,min=18,max=120"`
	Website  string `validate:"url"`
}

// Product struct with validation tags
type Product struct {
	Name     string  `validate:"required,min=1,max=200"`
	Price    float64 `validate:"required,positive"`
	Stock    int     `validate:"min=0"`
	Category string  `validate:"required,in=electronics|clothing|food|books"`
}

func main() {
	v := validator.New()

	fmt.Println("=== Example 1: Valid User ===")
	user1 := User{
		Username: "john_doe",
		Email:    "john@example.com",
		Age:      25,
		Website:  "https://example.com",
	}

	if err := v.Validate(user1); err != nil {
		fmt.Printf("❌ Validation failed: %v\n", err)
	} else {
		fmt.Println("✓ User validation passed!")
	}

	fmt.Println("\n=== Example 2: Invalid User ===")
	user2 := User{
		Username: "ab",            // too short
		Email:    "invalid-email", // invalid format
		Age:      15,              // too young
		Website:  "not-a-url",     // invalid URL
	}

	if err := v.Validate(user2); err != nil {
		fmt.Printf("❌ Validation failed:\n%v\n", err)
	}

	fmt.Println("\n=== Example 3: Valid Product ===")
	product1 := Product{
		Name:     "Laptop",
		Price:    25000.50,
		Stock:    100,
		Category: "electronics",
	}

	if err := v.Validate(product1); err != nil {
		fmt.Printf("❌ Validation failed: %v\n", err)
	} else {
		fmt.Println("✓ Product validation passed!")
	}

	fmt.Println("\n=== Example 4: Invalid Product ===")
	product2 := Product{
		Name:     "",     // required
		Price:    -100,   // must be positive
		Stock:    -5,     // must be >= 0
		Category: "toys", // not in allowed list
	}

	if err := v.Validate(product2); err != nil {
		fmt.Printf("❌ Validation failed:\n%v\n", err)
	}

	fmt.Println("\n=== Example 5: Custom Validator ===")

	// Register custom validator for Thai phone number
	v.RegisterValidator("thai_phone", func(value interface{}, params []string) error {
		phone, ok := value.(string)
		if !ok {
			return fmt.Errorf("must be a string")
		}

		if len(phone) != 10 {
			return fmt.Errorf("must be 10 digits")
		}

		if phone[0] != '0' {
			return fmt.Errorf("must start with 0")
		}

		return nil
	})

	type Contact struct {
		Name  string `validate:"required"`
		Phone string `validate:"required,thai_phone"`
	}

	contact := Contact{
		Name:  "สมชาย",
		Phone: "0812345678",
	}

	if err := v.Validate(contact); err != nil {
		fmt.Printf("❌ Validation failed: %v\n", err)
	} else {
		fmt.Println("✓ Contact validation passed!")
	}
}
