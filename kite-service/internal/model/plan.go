package model

import "time"

type Plan struct {
	ID          string
	Title       string
	Description string
	Price       float32
	Default     bool
	Popular     bool
	Hidden      bool

	LemonSqueezyProductID string
	LemonSqueezyVariantID string

	YearlyPrice                 float32
	LemonSqueezyYearlyVariantID string

	PaddleProductID     string
	PaddlePriceID       string
	PaddleYearlyPriceID string

	DiscordRoleID string

	FeatureMaxCollaborators     int
	FeatureUsageCreditsPerMonth int
	FeatureMaxGuilds            int
	FeatureMaxCommands          int
	FeatureMaxVariables         int
	FeatureMaxSecrets           int
	FeatureMaxMessages          int
	FeatureMaxEventListeners    int
	FeaturePrioritySupport      bool
	FeatureRotatingStatus       bool
	FeatureServerProfiles       bool
	FeatureAnimatedProfile      bool
	FeaturePersonas             bool
	FeatureVoiceAudio           bool

	FeatureMaxScheduledEventListeners int
	FeatureMinScheduleIntervalSeconds int

	FeatureMaxWebhookEventListeners int

	FeatureMaxAIPromptsPerMonth int
	FeatureMaxAssetStorage      int64
}

// PriceID is what the provider sells the plan by, monthly or yearly: a Lemon
// Squeezy variant or a Paddle price. It's empty if the provider doesn't sell
// the plan that way.
func (p Plan) PriceID(source SubscriptionSource, yearly bool) string {
	switch source {
	case SubscriptionSourceLemonSqueezy:
		if yearly {
			return p.LemonSqueezyYearlyVariantID
		}
		return p.LemonSqueezyVariantID
	case SubscriptionSourcePaddle:
		if yearly {
			return p.PaddleYearlyPriceID
		}
		return p.PaddlePriceID
	}
	return ""
}

// Yearly is whether the subscription to the plan is paid yearly.
func (p Plan) Yearly(sub *Subscription) bool {
	yearly := p.PriceID(sub.Source, true)
	return yearly != "" && sub.PriceID() == yearly
}

func (p Plan) Features() Features {
	return Features{
		MaxCollaborators:     p.FeatureMaxCollaborators,
		UsageCreditsPerMonth: p.FeatureUsageCreditsPerMonth,
		MaxGuilds:            p.FeatureMaxGuilds,
		MaxCommands:          p.FeatureMaxCommands,
		MaxVariables:         p.FeatureMaxVariables,
		MaxSecrets:           p.FeatureMaxSecrets,
		MaxMessages:          p.FeatureMaxMessages,
		MaxEventListeners:    p.FeatureMaxEventListeners,
		PrioritySupport:      p.FeaturePrioritySupport,
		RotatingStatus:       p.FeatureRotatingStatus,
		ServerProfiles:       p.FeatureServerProfiles,
		AnimatedProfile:      p.FeatureAnimatedProfile,
		Personas:             p.FeaturePersonas,
		VoiceAudio:           p.FeatureVoiceAudio,

		MaxScheduledEventListeners: p.FeatureMaxScheduledEventListeners,
		MinScheduleIntervalSeconds: p.FeatureMinScheduleIntervalSeconds,

		MaxWebhookEventListeners: p.FeatureMaxWebhookEventListeners,

		MaxAIPromptsPerMonth: p.FeatureMaxAIPromptsPerMonth,
		MaxAssetStorage:      p.FeatureMaxAssetStorage,
	}
}

type Features struct {
	MaxCollaborators     int
	UsageCreditsPerMonth int
	MaxGuilds            int
	MaxCommands          int
	MaxVariables         int
	MaxSecrets           int
	MaxMessages          int
	MaxEventListeners    int
	PrioritySupport      bool
	RotatingStatus       bool
	ServerProfiles       bool
	AnimatedProfile      bool
	Personas             bool
	VoiceAudio           bool

	MaxScheduledEventListeners int
	MinScheduleIntervalSeconds int

	MaxWebhookEventListeners int

	// Prompts to the flow AI per month. Unlike other limits, 0 means none.
	MaxAIPromptsPerMonth int
	MaxAssetStorage      int64
}

// DefaultMinScheduleInterval applies to plans that don't set a minimum, so a
// plan config missing the field can't accidentally allow per-second schedules.
const DefaultMinScheduleInterval = 5 * time.Minute

func (f Features) MinScheduleInterval() time.Duration {
	if f.MinScheduleIntervalSeconds <= 0 {
		return DefaultMinScheduleInterval
	}
	return time.Duration(f.MinScheduleIntervalSeconds) * time.Second
}

func (f Features) Merge(other Features) Features {
	return Features{
		MaxCollaborators:     max(f.MaxCollaborators, other.MaxCollaborators),
		UsageCreditsPerMonth: max(f.UsageCreditsPerMonth, other.UsageCreditsPerMonth),
		MaxGuilds:            max(f.MaxGuilds, other.MaxGuilds),
		MaxCommands:          max(f.MaxCommands, other.MaxCommands),
		MaxVariables:         max(f.MaxVariables, other.MaxVariables),
		MaxSecrets:           max(f.MaxSecrets, other.MaxSecrets),
		MaxMessages:          max(f.MaxMessages, other.MaxMessages),
		MaxEventListeners:    max(f.MaxEventListeners, other.MaxEventListeners),
		PrioritySupport:      f.PrioritySupport || other.PrioritySupport,
		RotatingStatus:       f.RotatingStatus || other.RotatingStatus,
		ServerProfiles:       f.ServerProfiles || other.ServerProfiles,
		AnimatedProfile:      f.AnimatedProfile || other.AnimatedProfile,
		Personas:             f.Personas || other.Personas,
		VoiceAudio:           f.VoiceAudio || other.VoiceAudio,

		MaxScheduledEventListeners: max(f.MaxScheduledEventListeners, other.MaxScheduledEventListeners),
		// A shorter interval is the better one, unlike every other field.
		MinScheduleIntervalSeconds: minSet(f.MinScheduleIntervalSeconds, other.MinScheduleIntervalSeconds),

		MaxWebhookEventListeners: max(f.MaxWebhookEventListeners, other.MaxWebhookEventListeners),

		MaxAIPromptsPerMonth: max(f.MaxAIPromptsPerMonth, other.MaxAIPromptsPerMonth),
		MaxAssetStorage:      max(f.MaxAssetStorage, other.MaxAssetStorage),
	}
}

// minSet returns the smaller of a and b, ignoring either if it's unset.
func minSet(a, b int) int {
	if a <= 0 {
		return b
	}
	if b <= 0 {
		return a
	}
	return min(a, b)
}
