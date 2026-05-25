package payment

import "context"

// IntentRequest is the provider-agnostic payment initiation payload.
type IntentRequest struct {
	Amount      float64
	Currency    string
	Description string
	InvoiceID   string
	Metadata    map[string]string
}

// IntentResponse is the normalised response from any payment provider.
type IntentResponse struct {
	IntentID     string // provider transaction / intent ID
	ClientSecret string // Stripe client_secret for frontend confirmation
	Status       string // pending | completed | requires_payment_method
}

// WebhookEvent is the normalised payload decoded from a provider webhook.
type WebhookEvent struct {
	Type      string // e.g. "payment_intent.succeeded"
	IntentID  string
	Amount    float64
	Currency  string
	Status    string // completed | failed | refunded
	Metadata  map[string]string
}

// Provider is the single interface every payment gateway must implement.
// Add new gateways (SSLCommerz, bKash API, etc.) by satisfying this interface.
type Provider interface {
	// Name returns a stable identifier used in logs and DB records.
	Name() string
	// CreateIntent initiates a payment and returns tracking identifiers.
	CreateIntent(ctx context.Context, req *IntentRequest) (*IntentResponse, error)
	// VerifyWebhook authenticates and decodes an inbound webhook payload.
	VerifyWebhook(payload []byte, signature string) (*WebhookEvent, error)
}

// Registry maps PaymentMethod strings to their Provider implementation.
type Registry struct {
	stripe Provider
	local  Provider
}

func NewRegistry(stripe, local Provider) *Registry {
	return &Registry{stripe: stripe, local: local}
}

// ForMethod selects the correct provider for a payment method string.
func (r *Registry) ForMethod(method string) Provider {
	switch method {
	case "stripe", "card":
		return r.stripe
	default: // cash, bkash, bank_transfer
		return r.local
	}
}
