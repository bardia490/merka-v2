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

func ValidateFloat(in string) (correct bool, msg string) {
	for _, c := range in {
		if !((c >= '0' && c <= '9') || c == '-' || c == '_' || c == ',' || c == '.') {
			return false, fmt.Sprintf("✗ '%c' is not a valid character.", c)
		}
	}
	return true, "✓ Valid Number"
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
		if !slices.Contains(options, in) {
			return true, "✓ Valid"
		}
		return false, fmt.Sprintf("✗ '%s' is not in the allowed list.", in)
	}
}
