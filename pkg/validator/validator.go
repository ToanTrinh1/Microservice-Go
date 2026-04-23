package validator

import (
	"reflect"
	"regexp"
	"strings"
	"sync"
	"unicode"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/locales/en"
	"github.com/go-playground/locales/vi"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	en_translations "github.com/go-playground/validator/v10/translations/en"
)

var (
	validate   *validator.Validate
	translator ut.Translator
	once       sync.Once
)

// Init initializes the custom validator with translations and custom rules.
// This should be called once during application startup.
func Init() {
	once.Do(func() {
		if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
			validate = v
			setupTranslator(v)
			registerCustomValidators(v)
			registerTagNameFunc(v)
		}
	})
}

// setupTranslator configures the universal translator for validation messages
func setupTranslator(v *validator.Validate) {
	enLocale := en.New()
	viLocale := vi.New()
	uni := ut.New(enLocale, enLocale, viLocale)

	var found bool
	translator, found = uni.GetTranslator("en")
	if !found {
		translator, _ = uni.GetTranslator("en")
	}

	// Register default English translations
	_ = en_translations.RegisterDefaultTranslations(v, translator)

	// Override with custom messages
	registerCustomTranslations(v, translator)
}

// registerTagNameFunc uses json tag names for field names in error messages
func registerTagNameFunc(v *validator.Validate) {
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return fld.Name
		}
		return name
	})
}

// registerCustomTranslations registers custom error message translations
func registerCustomTranslations(v *validator.Validate, trans ut.Translator) {
	translations := []struct {
		tag         string
		translation string
		override    bool
	}{
		{"required", "{0} is required", true},
		{"email", "{0} must be a valid email address", true},
		{"min", "{0} must be at least {1} characters", true},
		{"max", "{0} must not exceed {1} characters", true},
		{"url", "{0} must be a valid URL", true},
		{"gte", "{0} must be greater than or equal to {1}", true},
		{"lte", "{0} must be less than or equal to {1}", true},
		{"gt", "{0} must be greater than {1}", true},
		{"lt", "{0} must be less than {1}", true},
		{"len", "{0} must be exactly {1} characters", true},
		{"oneof", "{0} must be one of the allowed values", true},
		{"uuid", "{0} must be a valid UUID", true},
		{"numeric", "{0} must be numeric", true},
		{"alpha", "{0} must contain only letters", true},
		{"alphanum", "{0} must contain only letters and numbers", true},
		{"password", "{0} must contain at least 8 characters with uppercase, lowercase, number and special character", true},
		{"password_medium", "{0} must contain at least 8 characters with uppercase and lowercase letters", true},
		{"phone", "{0} must be a valid phone number", true},
		{"phone_vn", "{0} must be a valid Vietnamese phone number", true},
		{"username", "{0} must be 3-30 characters and contain only letters, numbers, underscores or hyphens", true},
		{"no_spaces", "{0} must not contain spaces", true},
		{"no_special", "{0} must not contain special characters", true},
		{"slug", "{0} must be a valid slug (lowercase letters, numbers, and hyphens)", true},
	}

	for _, t := range translations {
		_ = v.RegisterTranslation(t.tag, trans, func(ut ut.Translator) error {
			return ut.Add(t.tag, t.translation, t.override)
		}, func(ut ut.Translator, fe validator.FieldError) string {
			t, _ := ut.T(fe.Tag(), fe.Field(), fe.Param())
			return t
		})
	}
}

// registerCustomValidators registers all custom validation rules
func registerCustomValidators(v *validator.Validate) {
	// Strong password: min 8 chars, uppercase, lowercase, number, special char
	_ = v.RegisterValidation("password", validateStrongPassword)

	// Medium password: min 8 chars, uppercase, lowercase
	_ = v.RegisterValidation("password_medium", validateMediumPassword)

	// General phone number
	_ = v.RegisterValidation("phone", validatePhone)

	// Vietnamese phone number
	_ = v.RegisterValidation("phone_vn", validatePhoneVN)

	// Username validation
	_ = v.RegisterValidation("username", validateUsername)

	// No spaces allowed
	_ = v.RegisterValidation("no_spaces", validateNoSpaces)

	// No special characters
	_ = v.RegisterValidation("no_special", validateNoSpecialChars)

	// URL slug validation
	_ = v.RegisterValidation("slug", validateSlug)

	// Safe string (no HTML/SQL injection patterns)
	_ = v.RegisterValidation("safe_string", validateSafeString)
}

// validateStrongPassword validates strong password requirements
// - At least 8 characters
// - At least one uppercase letter
// - At least one lowercase letter
// - At least one digit
// - At least one special character
func validateStrongPassword(fl validator.FieldLevel) bool {
	password := fl.Field().String()
	if len(password) < 8 {
		return false
	}

	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsDigit(char):
			hasDigit = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}

	return hasUpper && hasLower && hasDigit && hasSpecial
}

// validateMediumPassword validates medium password requirements
// - At least 8 characters
// - At least one uppercase letter
// - At least one lowercase letter
func validateMediumPassword(fl validator.FieldLevel) bool {
	password := fl.Field().String()
	if len(password) < 8 {
		return false
	}

	var hasUpper, hasLower bool
	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		}
	}

	return hasUpper && hasLower
}

// validatePhone validates international phone number format
var phoneRegex = regexp.MustCompile(`^\+?[1-9]\d{6,14}$`)

func validatePhone(fl validator.FieldLevel) bool {
	phone := fl.Field().String()
	phone = strings.ReplaceAll(phone, " ", "")
	phone = strings.ReplaceAll(phone, "-", "")
	return phoneRegex.MatchString(phone)
}

// validatePhoneVN validates Vietnamese phone number format
// Supports formats: 0xxx, +84xxx, 84xxx
var phoneVNRegex = regexp.MustCompile(`^(0|\+84|84)(3[2-9]|5[2689]|7[06-9]|8[1-9]|9[0-46-9])\d{7}$`)

func validatePhoneVN(fl validator.FieldLevel) bool {
	phone := fl.Field().String()
	phone = strings.ReplaceAll(phone, " ", "")
	phone = strings.ReplaceAll(phone, "-", "")
	return phoneVNRegex.MatchString(phone)
}

// validateUsername validates username format
// - 3-30 characters
// - Only letters, numbers, underscores, and hyphens
// - Must start with a letter
var usernameRegex = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]{2,29}$`)

func validateUsername(fl validator.FieldLevel) bool {
	return usernameRegex.MatchString(fl.Field().String())
}

// validateNoSpaces ensures string has no spaces
func validateNoSpaces(fl validator.FieldLevel) bool {
	return !strings.Contains(fl.Field().String(), " ")
}

// validateNoSpecialChars ensures string has only alphanumeric characters
var alphanumRegex = regexp.MustCompile(`^[a-zA-Z0-9]+$`)

func validateNoSpecialChars(fl validator.FieldLevel) bool {
	s := fl.Field().String()
	if s == "" {
		return true // empty is valid, use 'required' for mandatory
	}
	return alphanumRegex.MatchString(s)
}

// validateSlug validates URL slug format
var slugRegex = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

func validateSlug(fl validator.FieldLevel) bool {
	s := fl.Field().String()
	if s == "" {
		return true
	}
	return slugRegex.MatchString(s)
}

// validateSafeString checks for potentially dangerous patterns
var dangerousPatterns = regexp.MustCompile(`(?i)(<script|javascript:|on\w+\s*=|<iframe|<object|<embed|<form|<input|<button|;|\||&{2}|SELECT\s+|INSERT\s+|UPDATE\s+|DELETE\s+|DROP\s+|UNION\s+|--|\*\/|\/\*)`)

func validateSafeString(fl validator.FieldLevel) bool {
	s := fl.Field().String()
	return !dangerousPatterns.MatchString(s)
}

// GetTranslator returns the configured translator
func GetTranslator() ut.Translator {
	return translator
}

// GetValidator returns the configured validator instance
func GetValidator() *validator.Validate {
	return validate
}
