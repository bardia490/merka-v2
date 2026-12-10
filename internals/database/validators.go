package database

import (
	"fmt"
	"slices"
)

// string functions

// the msg is an optional field that tells the user whats wrong with the input
type validateStringInput func(in string) (correct bool, msg string)

var currentStringValidator validateStringInput = defaultStringValidator

var Valid string = "✓ Valid"

// accept any argument
var defaultStringValidator validateStringInput = func(in string) (correct bool, msg string) {
	return true, Valid
}

// this function overwrites the currentStringValidator so the user can define their own validators
// this action can be reseted using the ResetValidateStringInput function
func SetValidateStringInput(f validateStringInput) {
	currentStringValidator = f
}

// this function overwrites the currentStringValidator to the default validator
func ResetValidateStringInput() {
	currentStringValidator = defaultStringValidator
}

func ValidateFloat(in string) (correct bool) {
	for _, c := range in {
		if !((c >= '0' && c <= '9') || c == '-' || c == '_' || c == ',' || c == '.') {
			return false
		}
	}
	return true
}

func SetValidationBasedOnFloats() {
	currentStringValidator = func(in string) (bool, string) {
		if ValidateFloat(in) {
			return true, "✓ Valid Number"
		}
		return false, fmt.Sprintf("✗ '%s' is not a valid number.", in)
	}
}

// sets the currentStringValidator to a function that returns true if the
// value being validated is in the [options] slice and returns false otherwise
func SetValidateBasedOnOptions(options []string) {
	currentStringValidator = func(in string) (correct bool, msg string) {
		if slices.Contains(options, in) {
			return true, "✓ Valid"
		}
		return false, fmt.Sprintf("✗ '%s' is not in the allowed list.", in)
	}
}

// sets the currentStringValidator to a function that returns true if the
// value being validated is NOT in the [options] slice and returns false otherwise
func SetValidateBasedOnNotInOptions(options []string) {
	currentStringValidator = func(in string) (correct bool, msg string) {
		if !slices.Contains(options, in) && in != "" {
			return true, "✓ Valid"
		}
		return false, fmt.Sprintf("✗ '%s' is not in the allowed list.", in)
	}
}

// sets the currentStringValidator to a function that returns true if the
// user submited [validator] returns true on that variable and returns false otherwise.
// the final_error_msg flag is used to show a unified message to user in case validation
// fails (the final error_msg will be formated by the function).
func SetValidationBasedOnUserFunc(validator func(string) bool, final_error_msg string) {
	currentStringValidator = func(in string) (correct bool, msg string) {
		if validator(in) {
			return true, "✓ Valid"
		}
		return false, "✗ " + final_error_msg
	}
}
