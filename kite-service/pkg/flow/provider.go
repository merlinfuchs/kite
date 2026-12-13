package flow

import (
	"context"
	"time"

	"github.com/kitecloud/kite/kite-service/pkg/provider"
)

type FlowProviders struct {
	Discord         provider.DiscordProvider
	Roblox          provider.RobloxProvider
	HTTP            provider.HTTPProvider
	AI              provider.AIProvider
	Decision        provider.DecisionProvider
	Log             provider.LogProvider
	Variable        provider.VariableProvider
	MessageTemplate provider.MessageTemplateProvider
	Cooldown        provider.CooldownProvider
	ResumePoint     ResumePointProvider
	Secret          provider.SecretProvider
	Integration     provider.IntegrationProvider
}

type ResumePointProvider interface {
	CreateResumePoint(ctx context.Context, p ResumePoint) (ResumePoint, error)
}

type MockResumePointProvider struct{}

func (m *MockResumePointProvider) CreateResumePoint(ctx context.Context, p ResumePoint) (ResumePoint, error) {
	return ResumePoint{}, nil
}

type ResumePointType string

const (
	ResumePointTypeModal             ResumePointType = "modal"
	ResumePointTypeMessageComponents ResumePointType = "message_components"
	ResumePointTypeTimer             ResumePointType = "timer"
	// ResumePointTypeWait waits for a message or reaction. It's a timer too,
	// which continues with the timeout branch at ResumeAt.
	ResumePointTypeWait ResumePointType = "wait"
)

type ResumePoint struct {
	ID     string
	Type   ResumePointType
	NodeID string
	State  FlowContextState

	// ResumeAt and InteractionToken are only set for timers and waits.
	ResumeAt         time.Time
	InteractionToken string

	// Wait is only set for waits.
	Wait *Wait
}
