package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/hunterdishner/goreact/config"
	"github.com/stripe/stripe-go/v82"
)

func TestHandleStripeConfigUnavailableWhenStripeUnset(t *testing.T) {
	r := &Router{
		config:       &config.Config{},
		stripePrices: newStripePriceCache(&config.Config{}, time.Minute),
	}

	req := httptest.NewRequest(http.MethodGet, "/stripe/config", nil)
	rec := httptest.NewRecorder()
	r.handleStripeConfig(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}

	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body["error"] == "" {
		t.Fatal("expected error message in response")
	}
}

func TestStripePriceCacheUsesTTL(t *testing.T) {
	now := time.Date(2026, 7, 24, 12, 0, 0, 0, time.UTC)
	fetchCount := 0
	cache := &stripePriceCache{
		ttl:     10 * time.Minute,
		entries: make(map[string]cacheEntry),
		now:     func() time.Time { return now },
		fetch: func(priceID string) (catalogPrice, error) {
			fetchCount++
			return catalogPrice{
				PriceID:       priceID,
				UnitAmount:    999,
				Currency:      "usd",
				Interval:      "month",
				IntervalCount: 1,
				ProductName:   "Pro",
			}, nil
		},
	}

	if _, ok := cache.retrieve("price_monthly"); !ok {
		t.Fatal("expected first retrieve to succeed")
	}
	if fetchCount != 1 {
		t.Fatalf("fetch count = %d, want 1", fetchCount)
	}

	if _, ok := cache.retrieve("price_monthly"); !ok {
		t.Fatal("expected cached retrieve to succeed")
	}
	if fetchCount != 1 {
		t.Fatalf("fetch count = %d, want 1 after cache hit", fetchCount)
	}

	now = now.Add(11 * time.Minute)
	if _, ok := cache.retrieve("price_monthly"); !ok {
		t.Fatal("expected retrieve after expiry to succeed")
	}
	if fetchCount != 2 {
		t.Fatalf("fetch count = %d, want 2 after expiry", fetchCount)
	}
}

func TestBuildCatalogOmitsFailedIntervals(t *testing.T) {
	cache := &stripePriceCache{
		ttl:     time.Minute,
		entries: make(map[string]cacheEntry),
		now:     time.Now,
		fetch: func(priceID string) (catalogPrice, error) {
			if priceID == "price_bad" {
				return catalogPrice{}, errStripeUnavailable
			}
			return catalogPrice{
				PriceID:       priceID,
				UnitAmount:    1200,
				Currency:      "usd",
				Interval:      "year",
				IntervalCount: 1,
			}, nil
		},
	}

	cfg := &config.Config{
		StripeSecretKey:     "sk_test",
		StripePriceID:       "price_bad",
		StripePriceIDYearly: "price_yearly",
	}

	prices, billingOptions := cache.buildCatalog(cfg)
	if len(prices) != 1 {
		t.Fatalf("prices len = %d, want 1", len(prices))
	}
	if _, ok := prices["yearly"]; !ok {
		t.Fatal("expected yearly price in catalog")
	}
	if len(billingOptions) != 1 || billingOptions[0] != "yearly" {
		t.Fatalf("billingOptions = %v, want [yearly]", billingOptions)
	}
}

func TestCatalogPriceFromStripe(t *testing.T) {
	p := &stripe.Price{
		ID:         "price_123",
		UnitAmount: 2900,
		Currency:   stripe.CurrencyUSD,
		Recurring: &stripe.PriceRecurring{
			Interval:      stripe.PriceRecurringIntervalMonth,
			IntervalCount: 1,
		},
		Product: &stripe.Product{Name: "Go React Pro"},
	}

	got := catalogPriceFromStripe(p)
	if got.PriceID != "price_123" || got.UnitAmount != 2900 || got.Currency != "usd" {
		t.Fatalf("unexpected catalog price: %+v", got)
	}
	if got.Interval != "month" || got.IntervalCount != 1 {
		t.Fatalf("unexpected interval fields: %+v", got)
	}
	if got.ProductName != "Go React Pro" {
		t.Fatalf("product name = %q", got.ProductName)
	}
}

func TestStripePriceIDForBilling(t *testing.T) {
	r := &Router{config: &config.Config{
		StripePriceID:       "price_monthly",
		StripePriceIDYearly: "price_yearly",
	}}

	if id, ok := r.stripePriceIDForBilling("monthly"); !ok || id != "price_monthly" {
		t.Fatalf("monthly = %q, %v", id, ok)
	}
	if id, ok := r.stripePriceIDForBilling(""); !ok || id != "price_monthly" {
		t.Fatalf("default monthly = %q, %v", id, ok)
	}
	if id, ok := r.stripePriceIDForBilling("yearly"); !ok || id != "price_yearly" {
		t.Fatalf("yearly = %q, %v", id, ok)
	}
	if _, ok := r.stripePriceIDForBilling("weekly"); ok {
		t.Fatal("expected weekly to be invalid")
	}
}

func TestHandleStripeConfigReturnsCatalog(t *testing.T) {
	cache := &stripePriceCache{
		ttl:     time.Minute,
		entries: make(map[string]cacheEntry),
		now:     time.Now,
		fetch: func(priceID string) (catalogPrice, error) {
			return catalogPrice{
				PriceID:       priceID,
				UnitAmount:    1500,
				Currency:      "usd",
				Interval:      "month",
				IntervalCount: 1,
				ProductName:   "Pro",
			}, nil
		},
	}

	r := &Router{
		config: &config.Config{
			StripeSecretKey:       "sk_test",
			StripePublishableKey:  "pk_test",
			StripePriceID:         "price_monthly",
			StripePriceIDYearly:   "price_yearly",
		},
		stripePrices: cache,
	}

	req := httptest.NewRequest(http.MethodGet, "/stripe/config", nil)
	rec := httptest.NewRecorder()
	r.handleStripeConfig(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var body struct {
		PublishableKey string                    `json:"publishableKey"`
		BillingOptions []string                  `json:"billingOptions"`
		Prices         map[string]catalogPrice   `json:"prices"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.PublishableKey != "pk_test" {
		t.Fatalf("publishableKey = %q", body.PublishableKey)
	}
	if len(body.BillingOptions) != 2 {
		t.Fatalf("billingOptions = %v", body.BillingOptions)
	}
	if len(body.Prices) != 2 {
		t.Fatalf("prices = %v", body.Prices)
	}
}
