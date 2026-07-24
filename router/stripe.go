package router

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"github.com/stripe/stripe-go/v82"
	billingportalsession "github.com/stripe/stripe-go/v82/billingportal/session"
	"github.com/stripe/stripe-go/v82/checkout/session"
	"github.com/stripe/stripe-go/v82/customer"
	stripesub "github.com/stripe/stripe-go/v82/subscription"
	"github.com/stripe/stripe-go/v82/webhook"
)

var errStripeUnavailable = errors.New("stripe not configured")

func (r *Router) stripeConfigured() bool {
	return r.config.StripeSecretKey != ""
}

func writeStripeUnavailable(w http.ResponseWriter) {
	writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "stripe not configured"})
}

func (r *Router) handleStripeConfig(w http.ResponseWriter, _ *http.Request) {
	if !r.stripeConfigured() {
		writeStripeUnavailable(w)
		return
	}

	prices, billingOptions := r.stripePrices.buildCatalog(r.config)
	writeJSON(w, http.StatusOK, map[string]any{
		"publishableKey": r.config.StripePublishableKey,
		"billingOptions": billingOptions,
		"prices":         prices,
	})
}

func (r *Router) stripePriceIDForBilling(billing string) (string, bool) {
	switch billing {
	case "", "monthly":
		if r.config.StripePriceID == "" {
			return "", false
		}
		return r.config.StripePriceID, true
	case "yearly":
		if r.config.StripePriceIDYearly == "" {
			return "", false
		}
		return r.config.StripePriceIDYearly, true
	default:
		return "", false
	}
}

func (r *Router) handleCreateCheckoutSession(w http.ResponseWriter, req *http.Request) {
	if !r.stripeConfigured() {
		writeStripeUnavailable(w)
		return
	}

	var body struct {
		Billing string `json:"billing"`
	}
	if req.Body != nil {
		_ = json.NewDecoder(req.Body).Decode(&body)
	}
	priceID, ok := r.stripePriceIDForBilling(body.Billing)
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid billing option or stripe price not configured"})
		return
	}

	user, ok := userFromContext(req.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	customerID, err := r.db.GetStripeCustomerID(req.Context(), user.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to look up customer"})
		return
	}

	if customerID == "" {
		cust, err := customer.New(&stripe.CustomerParams{
			Email: stripe.String(user.Email),
			Name:  stripe.String(user.Name),
		})
		if err != nil {
			logStripeError("failed to create customer", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create stripe customer"})
			return
		}
		customerID = cust.ID
		if err := r.db.SetStripeCustomerID(req.Context(), user.ID, customerID); err != nil {
			log.Printf("stripe: failed to persist customer id: %v", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to save customer"})
			return
		}
	}

	buildCheckoutParams := func(custID string) *stripe.CheckoutSessionParams {
		p := &stripe.CheckoutSessionParams{
			Customer: stripe.String(custID),
			Mode:     stripe.String(string(stripe.CheckoutSessionModeSubscription)),
			LineItems: []*stripe.CheckoutSessionLineItemParams{
				{
					Price:    stripe.String(priceID),
					Quantity: stripe.Int64(1),
				},
			},
			SuccessURL: stripe.String(joinUIBasePath(r.config.UIBaseURL, "/subscription?billing=success")),
			CancelURL:  stripe.String(joinUIBasePath(r.config.UIBaseURL, "/subscription?checkout=canceled")),
		}
		if r.config.StripeTrialPeriodDays > 0 {
			p.SubscriptionData = &stripe.CheckoutSessionSubscriptionDataParams{
				TrialPeriodDays: stripe.Int64(int64(r.config.StripeTrialPeriodDays)),
			}
		}
		return p
	}

	sess, err := session.New(buildCheckoutParams(customerID))
	if err != nil {
		var stripeErr *stripe.Error
		if errors.As(err, &stripeErr) &&
			stripeErr.Code == stripe.ErrorCodeResourceMissing &&
			stripeErr.Param == "customer" {
			log.Printf("stripe: stale Customer id in DB for user %d; clearing and recreating (%s)", user.ID, stripeErr.Msg)
			if clrErr := r.db.ClearStripeCustomerID(req.Context(), user.ID); clrErr != nil {
				log.Printf("stripe: failed to clear stale customer id: %v", clrErr)
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create checkout session"})
				return
			}
			cust, cerr := customer.New(&stripe.CustomerParams{
				Email: stripe.String(user.Email),
				Name:  stripe.String(user.Name),
			})
			if cerr != nil {
				logStripeError("failed to create customer after stale id", cerr)
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create stripe customer"})
				return
			}
			customerID = cust.ID
			if err := r.db.SetStripeCustomerID(req.Context(), user.ID, customerID); err != nil {
				log.Printf("stripe: failed to persist new customer id: %v", err)
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to save customer"})
				return
			}
			sess, err = session.New(buildCheckoutParams(customerID))
		}
	}
	if err != nil {
		logStripeError("failed to create checkout session", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create checkout session"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"url": sess.URL})
}

func (r *Router) handleCreatePortalSession(w http.ResponseWriter, req *http.Request) {
	if !r.stripeConfigured() {
		writeStripeUnavailable(w)
		return
	}

	user, ok := userFromContext(req.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	customerID, err := r.db.GetStripeCustomerID(req.Context(), user.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to look up customer"})
		return
	}
	if customerID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "no Stripe customer on file; complete checkout before managing billing"})
		return
	}

	sess, err := billingportalsession.New(&stripe.BillingPortalSessionParams{
		Customer:  stripe.String(customerID),
		ReturnURL: stripe.String(joinUIBasePath(r.config.UIBaseURL, "/subscription?billing=sync")),
	})
	if err != nil {
		logStripeError("failed to create portal session", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create portal session"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"url": sess.URL})
}

func (r *Router) handleSyncSubscription(w http.ResponseWriter, req *http.Request) {
	if !r.stripeConfigured() {
		writeStripeUnavailable(w)
		return
	}

	user, ok := userFromContext(req.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	customerID, err := r.db.GetStripeCustomerID(req.Context(), user.ID)
	if err != nil {
		log.Printf("stripe: sync subscription: GetStripeCustomerID: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to look up customer"})
		return
	}
	if customerID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "no Stripe customer on file"})
		return
	}

	params := &stripe.SubscriptionListParams{
		Customer: stripe.String(customerID),
	}
	params.Limit = stripe.Int64(30)

	iter := stripesub.List(params)
	var newest *stripe.Subscription
	for iter.Next() {
		s := iter.Subscription()
		if s == nil {
			continue
		}
		if newest == nil || s.Created > newest.Created {
			newest = s
		}
	}
	if err := iter.Err(); err != nil {
		logStripeError("sync subscription list", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to list subscriptions"})
		return
	}

	if newest == nil {
		writeJSON(w, http.StatusOK, map[string]any{"synced": false})
		return
	}

	if err := r.db.SetSubscriptionByCustomerID(req.Context(), customerID, string(newest.Status), subscriptionPriceID(newest)); err != nil {
		log.Printf("stripe: sync subscription persist: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to update subscription"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"synced": true,
		"status": string(newest.Status),
	})
}

func (r *Router) handleStripeWebhook(w http.ResponseWriter, req *http.Request) {
	if r.config.StripeWebhookSecret == "" {
		log.Printf("stripe: webhook secret not configured")
		writeStripeUnavailable(w)
		return
	}

	const maxBodyBytes = int64(65536)
	req.Body = http.MaxBytesReader(w, req.Body, maxBodyBytes)

	payload, err := io.ReadAll(req.Body)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "failed to read body"})
		return
	}

	sig := req.Header.Get("Stripe-Signature")
	event, err := webhook.ConstructEventWithOptions(payload, sig, r.config.StripeWebhookSecret,
		webhook.ConstructEventOptions{IgnoreAPIVersionMismatch: false},
	)
	if err != nil {
		log.Printf("stripe: webhook signature verification failed: %v", err)
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid webhook signature"})
		return
	}

	switch event.Type {
	case "customer.subscription.created", "customer.subscription.updated":
		var sub stripe.Subscription
		if err := json.Unmarshal(event.Data.Raw, &sub); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "failed to parse subscription"})
			return
		}
		if sub.Customer == nil || sub.Customer.ID == "" {
			log.Printf("stripe: subscription event missing customer id")
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid subscription payload"})
			return
		}
		if err := r.db.SetSubscriptionByCustomerID(req.Context(), sub.Customer.ID, string(sub.Status), subscriptionPriceID(&sub)); err != nil {
			log.Printf("stripe: failed to update subscription status: %v", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to update subscription"})
			return
		}

	case "customer.subscription.deleted":
		var sub stripe.Subscription
		if err := json.Unmarshal(event.Data.Raw, &sub); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "failed to parse subscription"})
			return
		}
		if sub.Customer == nil || sub.Customer.ID == "" {
			log.Printf("stripe: subscription deleted event missing customer id")
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid subscription payload"})
			return
		}
		if err := r.db.SetSubscriptionByCustomerID(req.Context(), sub.Customer.ID, "canceled", nil); err != nil {
			log.Printf("stripe: failed to cancel subscription: %v", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to update subscription"})
			return
		}
	}

	w.WriteHeader(http.StatusOK)
}

func (r *Router) handleSubscriptionStatus(w http.ResponseWriter, req *http.Request) {
	user, ok := userFromContext(req.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	status, err := r.db.GetSubscriptionStatus(req.Context(), user.ID)
	if err != nil {
		log.Printf("stripe: failed to get subscription status: %v", err)
		writeJSON(w, http.StatusOK, map[string]string{"status": "", "price_id": ""})
		return
	}
	priceID, err := r.db.GetSubscriptionPriceID(req.Context(), user.ID)
	if err != nil {
		log.Printf("stripe: failed to get subscription price id: %v", err)
		priceID = ""
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": status, "price_id": priceID})
}

func subscriptionPriceID(sub *stripe.Subscription) *string {
	if sub == nil || sub.Items == nil || len(sub.Items.Data) == 0 {
		return nil
	}
	for _, item := range sub.Items.Data {
		if item == nil || item.Deleted {
			continue
		}
		if item.Price != nil && item.Price.ID != "" {
			id := item.Price.ID
			return &id
		}
	}
	return nil
}

func logStripeError(msg string, err error) {
	var stripeErr *stripe.Error
	if errors.As(err, &stripeErr) {
		log.Printf("stripe: %s: [%d %s] %s", msg, stripeErr.HTTPStatusCode, stripeErr.Code, stripeErr.Msg)
		return
	}
	log.Printf("stripe: %s: %v", msg, err)
}
