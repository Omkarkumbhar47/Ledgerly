package exchangerates

import (
	"github.com/omkarkumbhar47/ledgerly/pkg/core"
	"github.com/omkarkumbhar47/ledgerly/pkg/models"
	"github.com/omkarkumbhar47/ledgerly/pkg/settings"
)

// ExchangeRatesDataProvider defines the structure of exchange rates data provider
type ExchangeRatesDataProvider interface {
	// GetLatestExchangeRates returns the common response entities
	GetLatestExchangeRates(c core.Context, uid int64, currentConfig *settings.Config) (*models.LatestExchangeRateResponse, error)
}
