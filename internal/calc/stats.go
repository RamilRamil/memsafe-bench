package calc

import (
	"errors"
	"math"

	"github.com/RamilRamil/memsafe-bench/internal/domain"
)

const z95 = 1.96

// Wilson returns k/n with its 95% interval (constitution VII).
func Wilson(k, n int) (domain.RateWithInterval, error) {
	if k < 0 || k > n {
		return domain.RateWithInterval{}, errors.New("expected 0 <= k <= n")
	}
	if n == 0 {
		return domain.RateWithInterval{}, nil
	}
	rate := float64(k) / float64(n)
	adjustment := z95 * z95 / float64(n)
	denominator := 1 + adjustment
	center := (rate + adjustment/2) / denominator
	margin := z95 * math.Sqrt((rate*(1-rate)+adjustment/4)/float64(n)) / denominator
	low, high := 0.0, 1.0
	if k > 0 {
		low = min(rate, max(0, center-margin))
	}
	if k < n {
		high = max(rate, min(1, center+margin))
	}
	return domain.RateWithInterval{K: k, N: n, Rate: &rate, Low: &low, High: &high}, nil
}
