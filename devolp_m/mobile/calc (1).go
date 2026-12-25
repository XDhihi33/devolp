package main

import (
	"math"
	"strconv"
	"strings"
)

const rateRough = 145000.0
const rateFinish = 210000.0

func calculate(lot, area, finish string) (int64, bool) {
	lot = strings.TrimSpace(lot)
	if lot == "" {
		return 0, false
	}
	for _, r := range lot {
		if r < '0' || r > '9' {
			return 0, false
		}
	}
	a, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(area), ",", "."), 64)
	if err != nil || a <= 0 || math.IsInf(a, 0) || math.IsNaN(a) {
		return 0, false
	}
	var rate float64
	switch strings.ToLower(strings.TrimSpace(finish)) {
	case "черновая":
		rate = rateRough
	case "чистовая":
		rate = rateFinish
	default:
		return 0, false
	}
	return int64(math.Round(a * rate)), true
}
