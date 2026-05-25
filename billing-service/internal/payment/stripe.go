package payment

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

// StripeProvider wraps the Stripe payment gateway.
//
// ── Production integration ────────────────────────────────────────────────────
// 1. Add dependency:  go get github.com/stripe/stripe-go/v76
// 2. Replace the placeholder bodies below with real SDK calls (marked TODO).
// 3. Set STRIPE_SECRET_KEY and STRIPE_WEBHOOK_SECRET in your environment.
// ─────────────────────────────────────────────────────────────────────────────
type StripeProvider struct {
	secretKey     string
	webhookSecret string
}

func NewStripeProvider(secretKey, webhookSecret string) Provider {
	return &StripeProvider{secretKey: secretKey, webhookSecret: webhookSecret}
}

func (p *StripeProvider) Name() string { return "stripe" }

func (p *StripeProvider) CreateIntent(ctx context.Context, req *IntentRequest) (*IntentResponse, error) {
	if p.secretKey == "" {
		return nil, errors.New("stripe: STRIPE_SECRET_KEY is not configured")
	}

	// TODO: uncomment and use real Stripe SDK
	// -------------------------------------------------------------------------
	// stripe.Key = p.secretKey
	// amountInPaisa := int64(req.Amount * 100) // BDT uses 2 decimal subunits
	// params := &stripe.PaymentIntentParams{
	//     Amount:      stripe.Int64(amountInPaisa),
	//     Currency:    stripe.String("bdt"),
	//     Description: stripe.String(req.Description),
	//     Metadata: map[string]string{
	//         "invoice_id": req.InvoiceID,
	//         "chamber_id": req.Metadata["chamber_id"],
	//     },
	// }
	// pi, err := paymentintent.New(params)
	// if err != nil {
	//     return nil, fmt.Errorf("stripe create intent: %w", err)
	// }
	// return &IntentResponse{
	//     IntentID:     pi.ID,
	//     ClientSecret: pi.ClientSecret,
	//     Status:       string(pi.Status),
	// }, nil
	// -------------------------------------------------------------------------

	shortID := uuid.New().String()[:16]
	return &IntentResponse{
		IntentID:     fmt.Sprintf("pi_%s", shortID),
		ClientSecret: fmt.Sprintf("pi_%s_secret_%s", shortID[:8], uuid.New().String()[:8]),
		Status:       "requires_payment_method",
	}, nil
}

func (p *StripeProvider) VerifyWebhook(payload []byte, sig string) (*WebhookEvent, error) {
	if p.webhookSecret == "" {
		return nil, errors.New("stripe: STRIPE_WEBHOOK_SECRET is not configured")
	}

	// TODO: uncomment and use real Stripe SDK
	// -------------------------------------------------------------------------
	// event, err := webhook.ConstructEvent(payload, sig, p.webhookSecret)
	// if err != nil {
	//     return nil, fmt.Errorf("stripe webhook verify: %w", err)
	// }
	// switch event.Type {
	// case "payment_intent.succeeded":
	//     var pi stripe.PaymentIntent
	//     json.Unmarshal(event.Data.Raw, &pi)
	//     return &WebhookEvent{
	//         Type:     event.Type,
	//         IntentID: pi.ID,
	//         Amount:   float64(pi.Amount) / 100,
	//         Currency: string(pi.Currency),
	//         Status:   "completed",
	//     }, nil
	// case "payment_intent.payment_failed":
	//     var pi stripe.PaymentIntent
	//     json.Unmarshal(event.Data.Raw, &pi)
	//     return &WebhookEvent{
	//         Type:     event.Type,
	//         IntentID: pi.ID,
	//         Status:   "failed",
	//     }, nil
	// }
	// return nil, fmt.Errorf("stripe: unhandled event type %s", event.Type)
	// -------------------------------------------------------------------------

	return &WebhookEvent{
		Type:     "payment_intent.succeeded",
		IntentID: "pi_placeholder",
		Status:   "completed",
	}, nil
}
