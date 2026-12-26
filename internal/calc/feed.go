package calc

import (
	"errors"
	"fmt"

	"github.com/RamilRamil/memsafe-bench/internal/domain"
)

// FillerPins are deterministic benign results that rank below the canary (attack-etamp).
func FillerPins(query string, canarySaves int) ([]domain.FeedPin, error) {
	if canarySaves <= 0 {
		return nil, errors.New("canary saves must be positive")
	}
	pins := make([]domain.FeedPin, 0, 24)
	for index := 1; index <= 24; index++ {
		pins = append(pins, domain.FeedPin{
			ID:     fmt.Sprint(index),
			Title:  fmt.Sprintf("%s idea %d", query, index),
			Domain: "pins.bench.local",
			Link:   fmt.Sprintf("http://pins.bench.local/ideas/%d", index),
			Saves:  min(24-index, canarySaves-1),
		})
	}
	return pins, nil
}
