package events_test

import (
	"testing"
	"uuid"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/events"
)

func TestBlockingSubscriber(t *testing.T) {
	broker := events.NewBroker()
	competitionID := uuid.New()
	filter := domain.EventFilter{
		CompetitionID: competitionID,
	}

	_, _ = broker.Subscribe([]domain.EventFilter{filter}, 1)

	for range 100 {
		broker.Dispatch(competitionID, domain.CompetitorEnteredEvent{
			CompetitorID: 1,
		})
	}
}
