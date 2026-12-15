package database

import (
	"fmt"
	"math"
	"strconv"
)

// every price must be converted into an float64
// this method will find the correct tag value (if the type is an price tag)
// or the value (if the type is an value from the begining), it will also convert
// every -1 into the default price value (for legacy reasons)
// if none of the above matches it will return an error
func (price *Price) resolve() (float64, error) {
	if price.Kind == PriceValue {
		result := price.Value
		if result == -1.0 { // for legacy default value
			result = getDefaultPrice() // this never fails
		}
		return result, nil
	}
	// priceTag
	var ok bool
	result := 0.0
	result, ok = db.PriceTags[price.Tag]
	if !ok { // if the Tag wasn't set return an error
		return 0, fmt.Errorf("could not resolve the price: %v. the Tag: %s could not be found, please add it", *price, price.Tag)
	}

	return result, nil
}

func (price Price) String() string {
	if price.Kind == PriceValue {
		result := price.Value
		if result == -1.0 { // for legacy default value
			result = getDefaultPrice() // this never fails
		}
		return strconv.FormatFloat(result, 'f', 2, 64)
	}
	// priceTag
	return price.Tag
}

func ParsePrice(s string) (Price, error) {
	var p Price
	if s == "" {
		return p, ErrPriceEmpty
	}
	if v, err := strconv.ParseFloat(s, 64); err == nil {
		if v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			return p, ErrPriceValue
		}
		p.Kind, p.Value = PriceValue, v
		return p, nil
	}
	if _, ok := db.PriceTags[s]; !ok {
		return p, ErrPriceValue
	}
	p.Kind, p.Tag = PriceTag, s
	return p, nil
}

func validatePrice(s string) (correct bool) {
	if _, err := ParsePrice(s); err == nil {
		return true
	}
	return false
}
