# การใช้งาน Go Validator

## 🚀 เริ่มต้นใช้งาน

### 1. Setup Project

```bash
# สร้าง project ใหม่
mkdir myproject
cd myproject

# Copy validator package
cp -r /path/to/validator ./

# สร้าง go.mod
go mod init myproject
```

### 2. Import และใช้งาน

```go
package main

import (
    "fmt"
    "myproject/validator"
)

type User struct {
    Username string `validate:"required,min=3"`
    Email    string `validate:"required,email"`
}

func main() {
    v := validator.New()
    
    user := User{
        Username: "john",
        Email:    "john@example.com",
    }
    
    if err := v.Validate(user); err != nil {
        fmt.Println("Error:", err)
        return
    }
    
    fmt.Println("Success!")
}
```

## 📋 Validation Rules

### Required Field
```go
Username string `validate:"required"`
```

### String Length
```go
// ความยาวขั้นต่ำ
Username string `validate:"min=3"`

// ความยาวสูงสุด
Username string `validate:"max=20"`

// ความยาวที่แน่นอน
Code string `validate:"len=6"`

// รวมกัน
Username string `validate:"required,min=3,max=20"`
```

### Numeric Values
```go
// ค่าต่ำสุด
Age int `validate:"min=18"`

// ค่าสูงสุด
Age int `validate:"max=100"`

// ต้องเป็นบวก
Price float64 `validate:"positive"`

// ต้องเป็นลบ
Debt float64 `validate:"negative"`

// รวมกัน
Price float64 `validate:"required,positive,min=0.01"`
```

### Format Validation
```go
// Email
Email string `validate:"email"`

// URL
Website string `validate:"url"`

// Numeric string
Code string `validate:"numeric"`
```

### Enum Values
```go
// ค่าที่อนุญาต
Status string `validate:"in=active|inactive|pending"`
Role   string `validate:"in=admin|user|guest"`
```

## 🔧 Custom Validators

### ตัวอย่าง 1: Thai Phone Number

```go
func validateThaiPhone(value interface{}, params []string) error {
    phone, ok := value.(string)
    if !ok {
        return fmt.Errorf("must be a string")
    }
    
    // Remove formatting
    phone = strings.ReplaceAll(phone, "-", "")
    phone = strings.ReplaceAll(phone, " ", "")
    
    if len(phone) != 10 {
        return fmt.Errorf("must be 10 digits")
    }
    
    if phone[0] != '0' {
        return fmt.Errorf("must start with 0")
    }
    
    return nil
}

// Register
v.RegisterValidator("thai_phone", validateThaiPhone)

// Use
type Contact struct {
    Phone string `validate:"thai_phone"`
}
```

### ตัวอย่าง 2: Strong Password

```go
func validateStrongPassword(value interface{}, params []string) error {
    password, ok := value.(string)
    if !ok {
        return fmt.Errorf("must be a string")
    }
    
    if len(password) < 8 {
        return fmt.Errorf("minimum 8 characters")
    }
    
    hasUpper := false
    hasLower := false
    hasDigit := false
    
    for _, c := range password {
        if c >= 'A' && c <= 'Z' { hasUpper = true }
        if c >= 'a' && c <= 'z' { hasLower = true }
        if c >= '0' && c <= '9' { hasDigit = true }
    }
    
    if !hasUpper || !hasLower || !hasDigit {
        return fmt.Errorf("must have uppercase, lowercase, and digit")
    }
    
    return nil
}
```

### ตัวอย่าง 3: Date Range

```go
func validateDateRange(value interface{}, params []string) error {
    if len(params) < 2 {
        return fmt.Errorf("requires min and max date")
    }
    
    dateStr, ok := value.(string)
    if !ok {
        return fmt.Errorf("must be a string")
    }
    
    date, err := time.Parse("2006-01-02", dateStr)
    if err != nil {
        return fmt.Errorf("invalid date format")
    }
    
    minDate, _ := time.Parse("2006-01-02", params[0])
    maxDate, _ := time.Parse("2006-01-02", params[1])
    
    if date.Before(minDate) || date.After(maxDate) {
        return fmt.Errorf("date must be between %s and %s", params[0], params[1])
    }
    
    return nil
}

// Use with parameters
EventDate string `validate:"date_range=2024-01-01|2024-12-31"`
```

## 🌐 HTTP API Integration

### Request Validation

```go
type CreateUserRequest struct {
    Username string `json:"username" validate:"required,min=3"`
    Email    string `json:"email" validate:"required,email"`
    Age      int    `json:"age" validate:"required,min=18"`
}

func createUserHandler(w http.ResponseWriter, r *http.Request) {
    var req CreateUserRequest
    
    // Decode JSON
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Invalid JSON", http.StatusBadRequest)
        return
    }
    
    // Validate
    if err := v.Validate(req); err != nil {
        sendValidationError(w, err)
        return
    }
    
    // Process valid request
    // ...
}
```

### Error Response

```go
func sendValidationError(w http.ResponseWriter, err error) {
    response := map[string]interface{}{
        "error": "Validation failed",
        "fields": make(map[string]string),
    }
    
    if validationErrs, ok := err.(validator.ValidationErrors); ok {
        fields := response["fields"].(map[string]string)
        for _, e := range validationErrs {
            fields[e.Field] = e.Message
        }
    }
    
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusBadRequest)
    json.NewEncoder(w).Encode(response)
}
```

## 💾 Database Integration

### Model Validation

```go
type User struct {
    ID       int    `db:"id"`
    Username string `db:"username" validate:"required,min=3,max=20"`
    Email    string `db:"email" validate:"required,email"`
    Status   string `db:"status" validate:"in=active|inactive"`
}

func CreateUser(db *sql.DB, user *User) error {
    // Validate before insert
    if err := v.Validate(user); err != nil {
        return fmt.Errorf("validation failed: %w", err)
    }
    
    // Insert to database
    _, err := db.Exec(
        "INSERT INTO users (username, email, status) VALUES (?, ?, ?)",
        user.Username, user.Email, user.Status,
    )
    
    return err
}
```

## 🎯 Common Patterns

### Optional Fields

```go
type User struct {
    Email   string `validate:"required,email"`
    Website string `validate:"url"`  // optional, but if provided must be valid URL
}
```

### Conditional Validation

```go
type Product struct {
    Type     string  `validate:"in=physical|digital"`
    Weight   float64 `validate:"positive"`  // only for physical
    FileSize int64   `validate:"positive"`  // only for digital
}

// สำหรับ conditional validation ที่ซับซ้อน
// แนะนำให้สร้าง custom validator แยก
```

### Nested Structs

```go
type Address struct {
    Street  string `validate:"required"`
    City    string `validate:"required"`
    Zipcode string `validate:"required,len=5"`
}

type User struct {
    Name    string  `validate:"required"`
    Address Address `validate:"required"`  // validator จะ validate nested struct อัตโนมัติ
}
```

## ⚡ Performance Tips

### 1. Reuse Validator Instance

```go
// Good - สร้างครั้งเดียว
var globalValidator = validator.New()

// Bad - สร้างทุกครั้ง
func validateUser(user User) error {
    v := validator.New()  // ไม่แนะนำ
    return v.Validate(user)
}
```

### 2. Register Validators Once

```go
func init() {
    v.RegisterValidator("thai_phone", validateThaiPhone)
    v.RegisterValidator("strong_password", validateStrongPassword)
}
```

## 🐛 Troubleshooting

### ปัญหา: Validation ไม่ทำงาน

```go
// ❌ Wrong
var user interface{} = User{...}
v.Validate(user)  // จะไม่ทำงาน

// ✅ Correct
user := User{...}
v.Validate(user)
```

### ปัญหา: Custom Validator ไม่ทำงาน

```go
// ต้อง register ก่อนใช้
v.RegisterValidator("custom", validateCustom)
```

### ปัญหา: Error Handling

```go
if err := v.Validate(data); err != nil {
    // Get detailed errors
    if validationErrs, ok := err.(validator.ValidationErrors); ok {
        for _, e := range validationErrs {
            fmt.Printf("%s: %s\n", e.Field, e.Message)
        }
    }
}
```

## 📚 Additional Resources

- See `main.go` for basic examples
- See `examples/api_server.go` for HTTP API integration
- See `examples/custom_validators.go` for custom validator examples
