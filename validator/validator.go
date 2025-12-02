package validator

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// ValidationError represents a single field validation error
type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// ValidationErrors represents multiple validation errors
type ValidationErrors []ValidationError

func (e ValidationErrors) Error() string {
	var msgs []string
	for _, err := range e {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

// ValidatorFunc is the function signature for validators
type ValidatorFunc func(value interface{}, params []string) error

// Validator is the main validation engine
type Validator struct {
	validators map[string]ValidatorFunc
}

// New creates a new Validator with built-in validators registered
func New() *Validator {
	v := &Validator{
		validators: make(map[string]ValidatorFunc),
	}
	
	// Register built-in validators
	v.RegisterValidator("required", validateRequired)
	v.RegisterValidator("min", validateMin)
	v.RegisterValidator("max", validateMax)
	v.RegisterValidator("positive", validatePositive)
	v.RegisterValidator("negative", validateNegative)
	v.RegisterValidator("email", validateEmail)
	v.RegisterValidator("url", validateURL)
	v.RegisterValidator("len", validateLen)
	v.RegisterValidator("in", validateIn)
	v.RegisterValidator("numeric", validateNumeric)
	
	return v
}

// RegisterValidator registers a custom validator function
func (v *Validator) RegisterValidator(name string, fn ValidatorFunc) {
	v.validators[name] = fn
}

// Validate performs validation on a struct
func (v *Validator) Validate(data interface{}) error {
	val := reflect.ValueOf(data)
	
	// Handle pointer
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}
	
	// Must be a struct
	if val.Kind() != reflect.Struct {
		return fmt.Errorf("validate requires a struct, got %s", val.Kind())
	}
	
	var errors ValidationErrors
	
	// Iterate through all fields
	for i := 0; i < val.NumField(); i++ {
		field := val.Type().Field(i)
		fieldValue := val.Field(i)
		
		// Get validation tag
		validationTag := field.Tag.Get("validate")
		if validationTag == "" {
			continue
		}
		
		// Parse validation rules
		rules := strings.Split(validationTag, ",")
		
		for _, rule := range rules {
			rule = strings.TrimSpace(rule)
			if rule == "" {
				continue
			}
			
			// Split rule name and parameters
			parts := strings.SplitN(rule, "=", 2)
			ruleName := parts[0]
			var params []string
			if len(parts) > 1 {
				params = strings.Split(parts[1], "|")
			}
			
			// Find validator function
			validatorFn, exists := v.validators[ruleName]
			if !exists {
				errors = append(errors, ValidationError{
					Field:   field.Name,
					Message: fmt.Sprintf("unknown validation rule: %s", ruleName),
				})
				continue
			}
			
			// Execute validator
			if err := validatorFn(fieldValue.Interface(), params); err != nil {
				errors = append(errors, ValidationError{
					Field:   field.Name,
					Message: err.Error(),
				})
			}
		}
	}
	
	if len(errors) > 0 {
		return errors
	}
	
	return nil
}

// Built-in validators

func validateRequired(value interface{}, params []string) error {
	v := reflect.ValueOf(value)
	
	switch v.Kind() {
	case reflect.String:
		if v.String() == "" {
			return fmt.Errorf("is required")
		}
	case reflect.Ptr, reflect.Interface:
		if v.IsNil() {
			return fmt.Errorf("is required")
		}
	case reflect.Slice, reflect.Map, reflect.Array:
		if v.Len() == 0 {
			return fmt.Errorf("is required")
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if v.Int() == 0 {
			return fmt.Errorf("is required")
		}
	case reflect.Float32, reflect.Float64:
		if v.Float() == 0 {
			return fmt.Errorf("is required")
		}
	}
	
	return nil
}

func validateMin(value interface{}, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("min validator requires a parameter")
	}
	
	minVal, err := strconv.ParseFloat(params[0], 64)
	if err != nil {
		return fmt.Errorf("invalid min parameter: %s", params[0])
	}
	
	v := reflect.ValueOf(value)
	
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if float64(v.Int()) < minVal {
			return fmt.Errorf("must be at least %.0f", minVal)
		}
	case reflect.Float32, reflect.Float64:
		if v.Float() < minVal {
			return fmt.Errorf("must be at least %.2f", minVal)
		}
	case reflect.String:
		if float64(len(v.String())) < minVal {
			return fmt.Errorf("length must be at least %.0f", minVal)
		}
	default:
		return fmt.Errorf("min validator not supported for type %s", v.Kind())
	}
	
	return nil
}

func validateMax(value interface{}, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("max validator requires a parameter")
	}
	
	maxVal, err := strconv.ParseFloat(params[0], 64)
	if err != nil {
		return fmt.Errorf("invalid max parameter: %s", params[0])
	}
	
	v := reflect.ValueOf(value)
	
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if float64(v.Int()) > maxVal {
			return fmt.Errorf("must be at most %.0f", maxVal)
		}
	case reflect.Float32, reflect.Float64:
		if v.Float() > maxVal {
			return fmt.Errorf("must be at most %.2f", maxVal)
		}
	case reflect.String:
		if float64(len(v.String())) > maxVal {
			return fmt.Errorf("length must be at most %.0f", maxVal)
		}
	default:
		return fmt.Errorf("max validator not supported for type %s", v.Kind())
	}
	
	return nil
}

func validatePositive(value interface{}, params []string) error {
	v := reflect.ValueOf(value)
	
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if v.Int() <= 0 {
			return fmt.Errorf("must be positive")
		}
	case reflect.Float32, reflect.Float64:
		if v.Float() <= 0 {
			return fmt.Errorf("must be positive")
		}
	default:
		return fmt.Errorf("positive validator only works with numeric types")
	}
	
	return nil
}

func validateNegative(value interface{}, params []string) error {
	v := reflect.ValueOf(value)
	
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if v.Int() >= 0 {
			return fmt.Errorf("must be negative")
		}
	case reflect.Float32, reflect.Float64:
		if v.Float() >= 0 {
			return fmt.Errorf("must be negative")
		}
	default:
		return fmt.Errorf("negative validator only works with numeric types")
	}
	
	return nil
}

func validateEmail(value interface{}, params []string) error {
	v := reflect.ValueOf(value)
	if v.Kind() != reflect.String {
		return fmt.Errorf("email validator only works with strings")
	}
	
	email := v.String()
	if email == "" {
		return nil
	}
	
	if !strings.Contains(email, "@") || !strings.Contains(email, ".") {
		return fmt.Errorf("must be a valid email address")
	}
	
	return nil
}

func validateURL(value interface{}, params []string) error {
	v := reflect.ValueOf(value)
	if v.Kind() != reflect.String {
		return fmt.Errorf("url validator only works with strings")
	}
	
	url := v.String()
	if url == "" {
		return nil
	}
	
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return fmt.Errorf("must be a valid URL")
	}
	
	return nil
}

func validateLen(value interface{}, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("len validator requires a parameter")
	}
	
	expectedLen, err := strconv.Atoi(params[0])
	if err != nil {
		return fmt.Errorf("invalid len parameter: %s", params[0])
	}
	
	v := reflect.ValueOf(value)
	
	switch v.Kind() {
	case reflect.String, reflect.Slice, reflect.Map, reflect.Array:
		if v.Len() != expectedLen {
			return fmt.Errorf("length must be exactly %d", expectedLen)
		}
	default:
		return fmt.Errorf("len validator not supported for type %s", v.Kind())
	}
	
	return nil
}

func validateIn(value interface{}, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("in validator requires parameters")
	}
	
	v := reflect.ValueOf(value)
	strValue := fmt.Sprintf("%v", v.Interface())
	
	for _, param := range params {
		if strValue == param {
			return nil
		}
	}
	
	return fmt.Errorf("must be one of: %s", strings.Join(params, ", "))
}

func validateNumeric(value interface{}, params []string) error {
	v := reflect.ValueOf(value)
	
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return nil
	case reflect.String:
		_, err := strconv.ParseFloat(v.String(), 64)
		if err != nil {
			return fmt.Errorf("must be numeric")
		}
		return nil
	default:
		return fmt.Errorf("must be numeric")
	}
}
