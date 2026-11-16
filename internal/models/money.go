package models

import (
	"math"
	"math/big"
	"strconv"
)

const MaxMoneyMinor int64 = 9007199254740991

func PriceMinor(price float64) (int64, error) {
	if math.IsNaN(price) || math.IsInf(price, 0) || price < 0 || price > float64(MaxMoneyMinor)/100 {
		return 0, Invalid("price cannot be represented safely in minor units")
	}
	decimal, ok := new(big.Rat).SetString(strconv.FormatFloat(price, 'f', -1, 64))
	if !ok {
		return 0, Invalid("invalid price")
	}
	decimal.Mul(decimal, big.NewRat(100, 1))
	quotient, remainder := new(big.Int), new(big.Int)
	quotient.QuoRem(decimal.Num(), decimal.Denom(), remainder)
	if remainder.Mul(remainder, big.NewInt(2)).Cmp(decimal.Denom()) >= 0 {
		quotient.Add(quotient, big.NewInt(1))
	}
	if !quotient.IsInt64() || quotient.Int64() > MaxMoneyMinor {
		return 0, Invalid("price is too large")
	}
	return quotient.Int64(), nil
}
