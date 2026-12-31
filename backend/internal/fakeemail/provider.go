package fakeemail

import (
	"context"
	"slices"
	"sync"

	"github.com/climblive/platform/backend/internal/emaildelivery"
	"github.com/go-errors/errors"
)

type Delivery struct {
	Recipient string
	Code      string
}

type Provider struct {
	mu         sync.Mutex
	deliveries []Delivery
}

var _ emaildelivery.Provider = (*Provider)(nil)

func (p *Provider) SendCode(ctx context.Context, recipient, code string) error {
	if err := ctx.Err(); err != nil {
		return errors.Wrap(err, 0)
	}
	message, err := emaildelivery.CodeMessage(recipient, code)
	if err != nil {
		return err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.deliveries = append(p.deliveries, Delivery{Recipient: message.Recipient, Code: code})
	return nil
}

func (p *Provider) Deliveries() []Delivery {
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.Clone(p.deliveries)
}
