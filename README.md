# Go Generic Validator

Generic และ Extensible Validator สำหรับ Go ที่ใช้ struct tags

## ✨ Features

- ✅ **Generic** - ใช้กับ struct ทุกประเภท
- ✅ **Tag-Based** - Validation อยู่ใน struct tags
- ✅ **Extensible** - เพิ่ม custom validators ได้ง่าย
- ✅ **Backwards Compatible** - ไม่กระทบกับ code เดิม
- ✅ **Type-Safe** - ตรวจสอบ type อย่างปลอดภัย
- ✅ **No Dependencies** - ใช้แค่ Go standard library

## 🚀 Quick Start

### Installation

```bash
# Clone หรือ copy validator package
cp -r validator /path/to/your/project/
```

### Basic Usage

```go
package main

import (
    "fmt"
    "github.com/yourusername/validator"
)

type User struct {
    Username string `validate:"required,min=3,max=20"`
    Email    string `validate:"required,email"`
    Age      int    `validate:"required,min=18"`
}

func main() {
    v := validator.New()
    
    user := User{
        Username: "john_doe",
        Email:    "john@example.com",
        Age:      25,
    }
    
    if err := v.Validate(user); err != nil {
        fmt.Printf("Validation failed: %v\n", err)
        return
    }
    
    fmt.Println("✓ Validation passed!")
}
```

## 📚 Built-in Validators

| Validator | Description | Example |
|-----------|-------------|---------|
| `required` | ห้ามเป็นค่าว่าง | `validate:"required"` |
| `min=N` | ค่าต่ำสุด / ความยาวต่ำสุด | `validate:"min=3"` |
| `max=N` | ค่าสูงสุด / ความยาวสูงสุด | `validate:"max=100"` |
| `positive` | ต้องเป็นเลขบวก (> 0) | `validate:"positive"` |
| `negative` | ต้องเป็นเลขลบ (< 0) | `validate:"negative"` |
| `email` | ตรวจสอบ email format | `validate:"email"` |
| `url` | ตรวจสอบ URL format | `validate:"url"` |
| `len=N` | ความยาวที่แน่นอน | `validate:"len=10"` |
| `in=A\|B\|C` | ค่าอยู่ในชุดที่กำหนด | `validate:"in=admin\|user"` |
| `numeric` | ตรวจสอบว่าเป็นตัวเลข | `validate:"numeric"` |

## 🔧 Custom Validators

### Step 1: สร้าง Validator Function

```go
func validateThaiPhone(value interface{}, params []string) error {
    phone, ok := value.(string)
    if !ok {
        return fmt.Errorf("must be a string")
    }
    
    if len(phone) != 10 || phone[0] != '0' {
        return fmt.Errorf("must be 10 digits starting with 0")
    }
    
    return nil
}
```

### Step 2: Register Validator

```go
v := validator.New()
v.RegisterValidator("thai_phone", validateThaiPhone)
```

### Step 3: Use It

```go
type Contact struct {
    Phone string `validate:"required,thai_phone"`
}
```

## 📖 Examples

### รัน Basic Example
```bash
go run main.go
```

### รัน API Server
```bash
cd examples
go run api_server.go
```

### รัน Custom Validators Example
```bash
cd examples
go run custom_validators.go
```

### ทดสอบ API

```bash
# Valid request
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john_doe",
    "email": "john@example.com",
    "age": 25,
    "password": "mypassword123"
  }'

# Invalid request
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{
    "username": "ab",
    "email": "invalid",
    "age": 15,
    "password": "123"
  }'
```

## 💡 Best Practices

### 1. Global Validator Instance

```go
var globalValidator = validator.New()

func init() {
    globalValidator.RegisterValidator("custom", validateCustom)
}
```

### 2. Error Handling

```go
if err := v.Validate(data); err != nil {
    if validationErrs, ok := err.(validator.ValidationErrors); ok {
        for _, e := range validationErrs {
            log.Printf("Field: %s, Error: %s", e.Field, e.Message)
        }
    }
}
```

### 3. Multiple Rules

```go
type Product struct {
    Price float64 `validate:"required,positive,min=0.01,max=999999"`
}
```

## 📁 Project Structure

```
go-validator/
├── validator/
│   ├── validator.go    # Core library
│   └── go.mod
├── examples/
│   ├── api_server.go          # HTTP API example
│   └── custom_validators.go   # Custom validators
├── main.go             # Basic example
├── go.mod
└── README.md
```

## 🎯 Use Cases

### API Request Validation

```go
type CreateUserRequest struct {
    Username string `json:"username" validate:"required,min=3"`
    Email    string `json:"email" validate:"required,email"`
}

func handler(w http.ResponseWriter, r *http.Request) {
    var req CreateUserRequest
    json.NewDecoder(r.Body).Decode(&req)
    
    if err := v.Validate(req); err != nil {
        // Handle validation errors
        return
    }
    // Process valid request
}
```

### Database Models

```go
type User struct {
    ID       int    `db:"id"`
    Username string `db:"username" validate:"required,min=3,max=20"`
    Email    string `db:"email" validate:"required,email"`
}

// Validate before insert
if err := v.Validate(user); err != nil {
    return err
}
```

### Configuration

```go
type Config struct {
    Port     int    `validate:"required,min=1,max=65535"`
    LogLevel string `validate:"in=debug|info|warn|error"`
}
```

## 🚨 Common Patterns

### Multiple Validation Rules
```go
Price float64 `validate:"required,positive,min=0.01,max=999999"`
```

### Optional Fields
```go
Website string `validate:"url"`  // empty is ok, but if provided must be valid URL
```

### Enum Values
```go
Status string `validate:"in=active|inactive|pending"`
```

## 📝 License

MIT License - feel free to use in your projects!

## 🤝 Contributing

Contributions are welcome! Feel free to submit issues or pull requests.
