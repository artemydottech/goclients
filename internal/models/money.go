package models

import "math"

const MaxMoneyMinor int64 = 9007199254740991

func PriceMinor(price float64) (int64, error) {
	if math.IsNaN(price) || math.IsInf(price, 0) || price < 0 || price > float64(MaxMoneyMinor)/100 {
		return 0, Invalid("price cannot be represented safely in minor units")
	}
	amount := math.Round(price * 100)
	if amount > float64(MaxMoneyMinor) {
		return 0, Invalid("price is too large")
	}
	return int64(amount), nil
}
