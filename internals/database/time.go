package database

import (
	"regexp"
	"strconv"
)

// precompiled regex patterns for getting the time
var (
	hoursRegex   = regexp.MustCompile(`(?i)^\s*(\d+(?:\.\d+)?)\s*h\s*$`)               // Matches: "2.5h", "3 h", "0.5H" (with (?i) case-insensitivity)
	minutesRegex = regexp.MustCompile(`(?i)^\s*(\d+(?:\.\d+)?)\s*m\s*$`)               // Matches: "45m", "30.5 m", "10M"
	clockRegex   = regexp.MustCompile(`^\s*(\d+(?:\.\d+)?)\s*:\s*(\d+(?:\.\d+)?)\s*$`) // Matches: "1:30", "2.5:15", "01 : 45.5"
)

// stores the important results and attributes important for the functions in this file
// TODO: NOT USED RIGHT NOW. either remove it or fully added
type TimeAttributes struct {
	minutes int
}

// Extracts the time out of a string based on either of the following formats
// and returns the number of minutes
// number h: "2.5h", "3 h", "0.5H"
// number m: "45m", "30.5 m", "10M"
// number1 : number2 : "1:30", "2.5:15", "01 : 45.5"
func ExtractTime(input string) (minutes float64, success bool) {
	if minutes, err := strconv.ParseFloat(input, 64); err == nil {
		return minutes, true
	}
	// 1. Check "number h" (Hours)
	if matches := hoursRegex.FindStringSubmatch(input); len(matches) > 1 {
		hours, err := strconv.ParseFloat(matches[1], 64)
		if err == nil {
			return hours * 60, true
		}
	}

	// 2. Check "number m" (Minutes)
	if matches := minutesRegex.FindStringSubmatch(input); len(matches) > 1 {
		minutes, err := strconv.ParseFloat(matches[1], 64)
		if err == nil {
			return minutes, true
		}
	}

	// 3. Check "number1 : number2" (Hours : Minutes)
	if matches := clockRegex.FindStringSubmatch(input); len(matches) > 2 {
		hours, err := strconv.ParseFloat(matches[1], 64)
		if err != nil {
			return 0, false
		}
		minutes, err = strconv.ParseFloat(matches[2], 64)
		if err != nil {
			return 0, false
		}
		return hours*60 + minutes, true
	}
	return 0, false
}

// checks to make sure the string has one of the following formats
// number h: "2.5h", "3 h", "0.5H"
// number m: "45m", "30.5 m", "10M"
// number1 : number2 : "1:30", "2.5:15", "01 : 45.5"
func ValidateTime(in string) (success bool) {
	_, success = ExtractTime(in)
	return success
}
