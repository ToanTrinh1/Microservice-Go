package validator

import (
	"github.com/gin-gonic/gin"
)

// BindJSON binds JSON request body to a struct and validates it.
// Returns ValidationErrors if binding or validation fails.
// Returns nil if successful.
//
// Usage:
//
//	var params models.LoginInput
//	if errs := validator.BindJSON(ctx, &params); errs != nil {
//	    response.ValidationErrorResponse(ctx, *errs)
//	    return
//	}
func BindJSON(ctx *gin.Context, obj interface{}) *ValidationErrors {
	if err := ctx.ShouldBindJSON(obj); err != nil {
		errs := TranslateErrors(err)
		return &errs
	}
	return nil
}

// BindQuery binds query parameters to a struct and validates it.
// Returns ValidationErrors if binding or validation fails.
func BindQuery(ctx *gin.Context, obj interface{}) *ValidationErrors {
	if err := ctx.ShouldBindQuery(obj); err != nil {
		errs := TranslateErrors(err)
		return &errs
	}
	return nil
}

// BindUri binds URI parameters to a struct and validates it.
// Returns ValidationErrors if binding or validation fails.
func BindUri(ctx *gin.Context, obj interface{}) *ValidationErrors {
	if err := ctx.ShouldBindUri(obj); err != nil {
		errs := TranslateErrors(err)
		return &errs
	}
	return nil
}

// BindForm binds form data to a struct and validates it.
// Returns ValidationErrors if binding or validation fails.
func BindForm(ctx *gin.Context, obj interface{}) *ValidationErrors {
	if err := ctx.ShouldBind(obj); err != nil {
		errs := TranslateErrors(err)
		return &errs
	}
	return nil
}

// MustBindJSON binds and validates JSON, returning error bool for simple checks.
// Use BindJSON if you need access to detailed validation errors.
//
// Usage:
//
//	var params models.LoginInput
//	if !validator.MustBindJSON(ctx, &params) {
//	    return // response already sent
//	}
func MustBindJSON(ctx *gin.Context, obj interface{}, errorHandler func(*gin.Context, ValidationErrors)) bool {
	if errs := BindJSON(ctx, obj); errs != nil {
		errorHandler(ctx, *errs)
		return false
	}
	return true
}

// Validate validates an already populated struct.
// Use this when you need to validate a struct that was populated manually.
func Validate(obj interface{}) *ValidationErrors {
	errs := ValidateStruct(obj)
	if errs.HasErrors() {
		return &errs
	}
	return nil
}
