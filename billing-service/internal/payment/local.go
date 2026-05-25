package payment

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

// LocalProvider handles offline payment methods: cash, bKash, and bank transfer.
// No external API is called — the caller supplies a reference (receipt number,
// bKash TrxID, cheque number, etc.) and the payment is recorded immediately.
//
// To integrate with the real bKash API:
//   1. Implement a BkashProvider satisfying this same Provider interface.
//   2. Register it in NewRegistry for method "bkash".
type LocalProvider struct{}

func NewLocalProvider() Provider { return &LocalProvider{} }

func (p *LocalProvider) Name() string { return "local" }

func (p *LocalProvider) CreateIntent(_ context.Context, req *IntentRequest) (*IntentResponse, error) {
	ref := req.Metadata["reference"]
	if ref == "" {
		ref = fmt.Sprintf("local_%s", uuid.New().String()[:12])
	}
	return &IntentResponse{
		IntentID: ref,
		Status:   "completed", // local payments are confirmed at the time of recording
	}, nil
}

func (p *LocalProvider) VerifyWebhook(_ []byte, _ string) (*WebhookEvent, error) {
	return nil, errors.New("local provider does not support webhooks")
}
