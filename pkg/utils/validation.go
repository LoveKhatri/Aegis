package utils

import (
	"regexp"
	"unicode"
)

// ValidatePassword checks if a password meets security requirements
func ValidatePassword(password string) bool {
	var (
		hasNumber      = false
		hasLowerCase   = false
		hasUpperCase   = false
		hasSpecialChar = false
	)

	for _, char := range password {
		switch {
		case unicode.IsNumber(char):
			hasNumber = true
		case unicode.IsUpper(char):
			hasUpperCase = true
		case unicode.IsLower(char):
			hasLowerCase = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecialChar = true
		}
	}

	return len(password) >= 8 && hasNumber && hasLowerCase && hasUpperCase && hasSpecialChar
}

// ValidateUsername checks if a username meets format requirements
func ValidateUsername(username string) bool {
	// Username must be 3-30 characters long and contain only letters, numbers, dots, and underscores
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9._]{3,30}$`, username)
	return matched
}

// ValidatePhone checks if a phone number meets format requirements
func ValidatePhone(phone string) bool {
	// Basic phone number validation (can be made more specific based on requirements)
	matched, _ := regexp.MatchString(`^\+?[1-9]\d{1,14}$`, phone)
	return matched
}

// GetValidationErrorMsg returns a human-readable error message for validation errors
func GetValidationErrorMsg(tag string, param string) string {
	switch tag {
	case "required":
		return "This field is required"
	case "email":
		return "Invalid email format"
	case "min":
		return "Value is below minimum length"
	case "max":
		return "Value exceeds maximum length"
	case "oneof":
		return "Value must be one of: " + param
	case "alphanum":
		return "Only alphanumeric characters are allowed"
	case "numeric":
		return "Must be a valid number"
	case "datetime":
		return "Invalid date/time format"
	case "url":
		return "Invalid URL format"
	case "uuid":
		return "Invalid UUID format"
	case "unique":
		return "Value must be unique"
	case "password":
		return "Password must be at least 8 characters long and contain at least one uppercase letter, one lowercase letter, one number, and one special character"
	case "username":
		return "Username must be 3-30 characters long and can only contain letters, numbers, dots, and underscores"
	case "phone":
		return "Invalid phone number format"
	default:
		return "Invalid value"
	}
}

func IsValidEmail(email string) bool {
	pattern := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	return regexp.MustCompile(pattern).MatchString(email)
}
