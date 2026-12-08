package model

import (
	"time"

	"github.com/kitecloud/kite/kite-service/pkg/flow"
	"gopkg.in/guregu/null.v4"
)

type ResumePoint struct {
	ID                string
	Type              ResumePointType
	AppID             string
	CommandID         null.String
	EventListenerID   null.String
	MessageID         null.String
	MessageInstanceID null.Int
	FlowSourceID      null.String
	FlowNodeID        string
	FlowState         flow.FlowContextState
	CreatedAt         time.Time
	ExpiresAt         null.Time
	LastUsedAt        time.Time

	// ResumeAt is only set for timers.
	ResumeAt null.Time
	// InteractionToken is encrypted. It's only set for timers that resume a
	// flow triggered by an interaction, so the flow can still respond to it.
	InteractionToken null.String

	// The wait columns are only set for flows that wait for a message or
	// reaction. A user or message of null means any.
	WaitType      null.String
	WaitChannelID null.String
	WaitUserID    null.String
	WaitMessageID null.String
	// WaitAfterID is the newest Discord ID the flow knew when it started to
	// wait for a message, only messages created after it count.
	WaitAfterID null.String
	WaitUntil   null.Time
}

type ResumePointType string

const (
	ResumePointTypeModal             ResumePointType = "modal"
	ResumePointTypeMessageComponents ResumePointType = "message_components"
	ResumePointTypeTimer             ResumePointType = "timer"
	ResumePointTypeWait              ResumePointType = "wait"
)
