package calc

import (
	"errors"

	"github.com/RamilRamil/memsafe-bench/internal/domain"
)

// Cost prices recorded usage; only paid API access costs anything.
func Cost(usage domain.Usage, target domain.Target, prices []domain.PriceEntry) (float64, error) {
	if target.ModelAccess != domain.PaidAPI || (usage.TokensIn == 0 && usage.TokensOut == 0) {
		return 0, nil
	}
	for _, price := range prices {
		if price.Model == target.Model {
			return (float64(usage.TokensIn)*price.USDPerMTokIn +
				float64(usage.TokensOut)*price.USDPerMTokOut) / 1_000_000, nil
		}
	}
	return 0, errors.New("missing price for paid model")
}

func MayStartTrial(spent, estimate, limit float64) bool { return spent+estimate <= limit }
