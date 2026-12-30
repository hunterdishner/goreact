package router

import (
	"log"
	"sync"
	"time"

	"github.com/hunterdishner/sillplate/config"
	"github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/price"
)

const defaultStripePriceCacheTTL = 10 * time.Minute

type catalogPrice struct {
	PriceID       string `json:"priceId"`
	UnitAmount    int64  `json:"unitAmount"`
	Currency      string `json:"currency"`
	Interval      string `json:"interval"`
	IntervalCount int64  `json:"intervalCount"`
	ProductName   string `json:"productName,omitempty"`
}

type priceFetcher func(priceID string) (catalogPrice, error)

type stripePriceCache struct {
	mu      sync.RWMutex
	ttl     time.Duration
	entries map[string]cacheEntry
	fetch   priceFetcher
	now     func() time.Time
}

type cacheEntry struct {
	price     catalogPrice
	expiresAt time.Time
}

func newStripePriceCache(cfg *config.Config, ttl time.Duration) *stripePriceCache {
	if ttl <= 0 {
		ttl = defaultStripePriceCacheTTL
	}
	return &stripePriceCache{
		ttl:     ttl,
		entries: make(map[string]cacheEntry),
		fetch:   stripePriceFetcher(cfg),
		now:     time.Now,
	}
}

func stripePriceFetcher(cfg *config.Config) priceFetcher {
	return func(priceID string) (catalogPrice, error) {
		if cfg.StripeSecretKey == "" {
			return catalogPrice{}, errStripeUnavailable
		}
		p, err := price.Get(priceID, &stripe.PriceParams{
			Expand: []*string{stripe.String("product")},
		})
		if err != nil {
			return catalogPrice{}, err
		}
		return catalogPriceFromStripe(p), nil
	}
}

func catalogPriceFromStripe(p *stripe.Price) catalogPrice {
	entry := catalogPrice{
		PriceID:    p.ID,
		UnitAmount: p.UnitAmount,
		Currency:   string(p.Currency),
	}
	if p.Recurring != nil {
		entry.Interval = string(p.Recurring.Interval)
		entry.IntervalCount = p.Recurring.IntervalCount
	}
	if p.Product != nil {
		entry.ProductName = p.Product.Name
	}
	return entry
}

func (c *stripePriceCache) get(priceID string) (catalogPrice, bool) {
	c.mu.RLock()
	entry, ok := c.entries[priceID]
	c.mu.RUnlock()
	if !ok || c.now().After(entry.expiresAt) {
		return catalogPrice{}, false
	}
	return entry.price, true
}

func (c *stripePriceCache) set(priceID string, p catalogPrice) {
	c.mu.Lock()
	c.entries[priceID] = cacheEntry{
		price:     p,
		expiresAt: c.now().Add(c.ttl),
	}
	c.mu.Unlock()
}

func (c *stripePriceCache) retrieve(priceID string) (catalogPrice, bool) {
	if p, ok := c.get(priceID); ok {
		return p, true
	}
	p, err := c.fetch(priceID)
	if err != nil {
		log.Printf("stripe: failed to retrieve price %s: %v", priceID, err)
		return catalogPrice{}, false
	}
	c.set(priceID, p)
	return p, true
}

type intervalPrice struct {
	interval string
	priceID  string
}

func configuredIntervalPrices(cfg *config.Config) []intervalPrice {
	out := make([]intervalPrice, 0, 2)
	if cfg.StripePriceID != "" {
		out = append(out, intervalPrice{interval: "monthly", priceID: cfg.StripePriceID})
	}
	if cfg.StripePriceIDYearly != "" {
		out = append(out, intervalPrice{interval: "yearly", priceID: cfg.StripePriceIDYearly})
	}
	return out
}

func (c *stripePriceCache) buildCatalog(cfg *config.Config) (map[string]catalogPrice, []string) {
	intervals := configuredIntervalPrices(cfg)
	if len(intervals) == 0 {
		return map[string]catalogPrice{}, nil
	}

	prices := make(map[string]catalogPrice, len(intervals))
	billingOptions := make([]string, 0, len(intervals))

	if len(intervals) == 1 {
		if p, ok := c.retrieve(intervals[0].priceID); ok {
			prices[intervals[0].interval] = p
			billingOptions = append(billingOptions, intervals[0].interval)
		}
		return prices, billingOptions
	}

	type result struct {
		interval string
		price    catalogPrice
		ok       bool
	}
	results := make(chan result, len(intervals))
	var wg sync.WaitGroup
	for _, item := range intervals {
		wg.Add(1)
		go func(item intervalPrice) {
			defer wg.Done()
			p, ok := c.retrieve(item.priceID)
			results <- result{interval: item.interval, price: p, ok: ok}
		}(item)
	}
	wg.Wait()
	close(results)

	for r := range results {
		if !r.ok {
			continue
		}
		prices[r.interval] = r.price
		billingOptions = append(billingOptions, r.interval)
	}
	sortBillingOptions(billingOptions)
	return prices, billingOptions
}

func sortBillingOptions(opts []string) {
	order := map[string]int{"monthly": 0, "yearly": 1}
	for i := 0; i < len(opts); i++ {
		for j := i + 1; j < len(opts); j++ {
			if order[opts[j]] < order[opts[i]] {
				opts[i], opts[j] = opts[j], opts[i]
			}
		}
	}
}
