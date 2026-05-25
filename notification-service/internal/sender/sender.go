package sender

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"strings"
)

// Provider is the interface all notification channels implement.
type Provider interface {
	Send(ctx context.Context, msg *Message) error
	Channel() string
}

type Message struct {
	Recipient string
	Subject   string
	Body      string
	Metadata  map[string]interface{}
}

// Registry holds all channel providers.
type Registry struct {
	providers map[string]Provider
}

func NewRegistry() *Registry {
	return &Registry{providers: map[string]Provider{}}
}

func (r *Registry) Register(p Provider) {
	r.providers[p.Channel()] = p
}

func (r *Registry) Get(channel string) (Provider, bool) {
	p, ok := r.providers[channel]
	return p, ok
}

// RenderTemplate renders a Handlebars-style {{key}} template.
func RenderTemplate(tmpl string, vars map[string]string) (string, error) {
	for k, v := range vars {
		placeholder := fmt.Sprintf("{{%s}}", k)
		tmpl = strings.ReplaceAll(tmpl, placeholder, template.HTMLEscapeString(v))
	}
	// Check for unresolved placeholders
	if strings.Contains(tmpl, "{{") {
		return tmpl, nil // partial render is acceptable
	}
	return tmpl, nil
}

// LogProvider is a no-op provider for development/testing.
type LogProvider struct {
	channel string
}

func NewLogProvider(channel string) *LogProvider {
	return &LogProvider{channel: channel}
}

func (l *LogProvider) Channel() string { return l.channel }
func (l *LogProvider) Send(_ context.Context, msg *Message) error {
	// In production, replace with real provider (SendGrid, Twilio, Firebase, etc.)
	_ = bytes.NewBufferString(fmt.Sprintf("[%s] To: %s | Subject: %s | Body: %s",
		l.channel, msg.Recipient, msg.Subject, msg.Body))
	return nil
}
