package wire

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"gopkg.in/guregu/null.v4"
)

type BillingWebhookResponse struct{}

// BillingInterval is how often a plan is paid, "monthly" or "yearly".
type BillingInterval string

const (
	BillingIntervalMonthly BillingInterval = "monthly"
	BillingIntervalYearly  BillingInterval = "yearly"
)

type BillingCheckoutRequest struct {
	PlanID   string          `json:"plan_id"`
	Interval BillingInterval `json:"interval"`
}

func (req BillingCheckoutRequest) Validate() error {
	return validation.ValidateStruct(&req,
		validation.Field(&req.PlanID, validation.Required),
		validation.Field(&req.Interval, intervalRules()...),
	)
}

// BillingCheckoutResponse opens the checkout of the provider: the URL of a
// Lemon Squeezy checkout, or the transaction Paddle.js opens.
type BillingCheckoutResponse struct {
	Provider string `json:"provider"`
	URL      string `json:"url,omitempty"`

	PaddleTransactionID string `json:"paddle_transaction_id,omitempty"`
	PaddleClientToken   string `json:"paddle_client_token,omitempty"`
	PaddleSandbox       bool   `json:"paddle_sandbox,omitempty"`
	// CustomerEmail fills in the email in the Paddle checkout.
	CustomerEmail string `json:"customer_email,omitempty"`
	// SuccessURL is where the Paddle checkout goes once paid.
	SuccessURL string `json:"success_url,omitempty"`
}

type SubscriptionPlanUpdateRequest struct {
	PlanID   string          `json:"plan_id"`
	Interval BillingInterval `json:"interval"`
}

func (req SubscriptionPlanUpdateRequest) Validate() error {
	return validation.ValidateStruct(&req,
		validation.Field(&req.PlanID, validation.Required),
		validation.Field(&req.Interval, intervalRules()...),
	)
}

func intervalRules() []validation.Rule {
	return []validation.Rule{validation.Required, validation.In(BillingIntervalMonthly, BillingIntervalYearly)}
}

type SubscriptionPlanUpdateResponse = Subscription

type SubscriptionManageResponse struct {
	UpdatePaymentMethodURL string `json:"update_payment_method_url"`
	CustomerPortalURL      string `json:"customer_portal_url"`
}

type Subscription struct {
	ID                         string      `json:"id"`
	DisplayName                string      `json:"display_name"`
	Source                     string      `json:"source"`
	Status                     string      `json:"status"`
	StatusFormatted            string      `json:"status_formatted"`
	CreatedAt                  time.Time   `json:"created_at"`
	UpdatedAt                  time.Time   `json:"updated_at"`
	RenewsAt                   null.Time   `json:"renews_at"`
	TrialEndsAt                null.Time   `json:"trial_ends_at"`
	EndsAt                     null.Time   `json:"ends_at"`
	UserID                     string      `json:"user_id"`
	LemonsqueezySubscriptionID null.String `json:"lemonsqueezy_subscription_id"`
	LemonsqueezyCustomerID     null.String `json:"lemonsqueezy_customer_id"`
	LemonsqueezyOrderID        null.String `json:"lemonsqueezy_order_id"`
	LemonsqueezyProductID      null.String `json:"lemonsqueezy_product_id"`
	LemonsqueezyVariantID      null.String `json:"lemonsqueezy_variant_id"`
	// PlanID is the plan the subscription pays for, empty if its product isn't
	// one, and Interval how often.
	PlanID   string          `json:"plan_id"`
	Interval BillingInterval `json:"interval"`
	// Active mirrors model.Subscription.IsActive so the client does not have to
	// keep its own copy of the LemonSqueezy status vocabulary.
	Active     bool `json:"active"`
	Manageable bool `json:"manageable"`
	// Movable is whether the subscription can move from Lemon Squeezy to
	// Paddle now, keeping its plan and billing date.
	Movable bool `json:"movable"`
	// CreditAddonQuantity is how many units of extra credits it pays for.
	CreditAddonQuantity int `json:"credit_addon_quantity"`
	// CreditPack marks a standalone monthly credit subscription.
	CreditPack bool `json:"credit_pack"`
}

type SubscriptionMoveResponse = BillingCheckoutResponse

// SubscriptionMoveLinkRequest opens the move checkout from the token of a
// link sent to the owner, without logging in.
type SubscriptionMoveLinkRequest struct {
	Token string `json:"token"`
}

func (req SubscriptionMoveLinkRequest) Validate() error {
	return validation.ValidateStruct(&req,
		validation.Field(&req.Token, validation.Required, validation.Length(1, 500)),
	)
}

type SubscriptionListResponse = []*Subscription

// SubscriptionToWire converts the subscription to plan, which is nil if its
// product isn't one.
func SubscriptionToWire(subscription *model.Subscription, userID string, plan *model.Plan) *Subscription {
	if subscription == nil {
		return nil
	}

	var planID string
	interval := BillingIntervalMonthly
	if plan != nil {
		planID = plan.ID
		if plan.Yearly(subscription) {
			interval = BillingIntervalYearly
		}
	}

	return &Subscription{
		ID:                         subscription.ID,
		DisplayName:                subscription.DisplayName,
		Source:                     string(subscription.Source),
		Status:                     subscription.Status,
		StatusFormatted:            subscription.StatusFormatted,
		CreatedAt:                  subscription.CreatedAt,
		UpdatedAt:                  subscription.UpdatedAt,
		RenewsAt:                   subscription.RenewsAt,
		TrialEndsAt:                subscription.TrialEndsAt,
		EndsAt:                     subscription.EndsAt,
		UserID:                     subscription.UserID,
		LemonsqueezySubscriptionID: subscription.LemonsqueezySubscriptionID,
		LemonsqueezyCustomerID:     subscription.LemonsqueezyCustomerID,
		LemonsqueezyOrderID:        subscription.LemonsqueezyOrderID,
		LemonsqueezyProductID:      subscription.LemonsqueezyProductID,
		LemonsqueezyVariantID:      subscription.LemonsqueezyVariantID,
		PlanID:                     planID,
		Interval:                   interval,
		Active:                     subscription.IsActive(),
		Manageable:                 subscription.UserID == userID && subscription.ProviderID() != "",
		CreditAddonQuantity:        subscription.CreditAddonQuantity,
	}
}

type BillingPlan struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Price       float32 `json:"price"`
	Default     bool    `json:"default"`
	Popular     bool    `json:"popular"`
	Hidden      bool    `json:"hidden"`

	LemonSqueezyProductID string `json:"lemonsqueezy_product_id"`
	LemonSqueezyVariantID string `json:"lemonsqueezy_variant_id"`

	YearlyPrice                 float32 `json:"yearly_price"`
	LemonSqueezyYearlyVariantID string  `json:"lemonsqueezy_yearly_variant_id"`

	PaddleProductID     string `json:"paddle_product_id"`
	PaddlePriceID       string `json:"paddle_price_id"`
	PaddleYearlyPriceID string `json:"paddle_yearly_price_id"`

	DiscordRoleID string `json:"discord_role_id"`

	FeatureMaxCollaborators     int  `json:"feature_max_collaborators"`
	FeatureUsageCreditsPerMonth int  `json:"feature_usage_credits_per_month"`
	FeatureMaxGuilds            int  `json:"feature_max_guilds"`
	FeatureMaxCommands          int  `json:"feature_max_commands"`
	FeatureMaxVariables         int  `json:"feature_max_variables"`
	FeatureMaxSecrets           int  `json:"feature_max_secrets"`
	FeatureMaxMessages          int  `json:"feature_max_messages"`
	FeatureMaxEventListeners    int  `json:"feature_max_event_listeners"`
	FeaturePrioritySupport      bool `json:"feature_priority_support"`
	FeatureRotatingStatus       bool `json:"feature_rotating_status"`
	FeatureServerProfiles       bool `json:"feature_server_profiles"`
	FeatureAnimatedProfile      bool `json:"feature_animated_profile"`
	FeaturePersonas             bool `json:"feature_personas"`
	FeatureVoiceAudio           bool `json:"feature_voice_audio"`

	FeatureMaxScheduledEventListeners int `json:"feature_max_scheduled_event_listeners"`
	FeatureMinScheduleIntervalSeconds int `json:"feature_min_schedule_interval_seconds"`

	FeatureMaxWebhookEventListeners int `json:"feature_max_webhook_event_listeners"`

	FeatureMaxAIPromptsPerMonth int `json:"feature_max_ai_prompts_per_month"`
}

type BillingPlanListResponse = []*BillingPlan

// BillingSale is a discount on the first payment of yearly plans. Checkouts
// of yearly plans apply its code.
type BillingSale struct {
	Name    string    `json:"name"`
	Code    string    `json:"code"`
	Percent int       `json:"percent"`
	EndsAt  time.Time `json:"ends_at"`
}

// BillingSaleGetResponse has the sale that runs now, if there is one.
type BillingSaleGetResponse struct {
	Sale *BillingSale `json:"sale"`
}

// BillingCreditAddon is extra credits sold on top of the plans in PlanIDs,
// which is empty if none are sold. Each unit adds Credits every month.
type BillingCreditAddon struct {
	Credits     int      `json:"credits"`
	Price       float32  `json:"price"`
	YearlyPrice float32  `json:"yearly_price"`
	MaxQuantity int      `json:"max_quantity"`
	PlanIDs     []string `json:"plan_ids"`
}

type BillingCreditAddonGetResponse = BillingCreditAddon

// BillingCreditPack is a monthly credit subscription, available when Enabled.
type BillingCreditPack struct {
	Enabled     bool    `json:"enabled"`
	Credits     int     `json:"credits"`
	Price       float32 `json:"price"`
	MaxQuantity int     `json:"max_quantity"`
}

type BillingCreditPackGetResponse = BillingCreditPack

type CreditPackCheckoutRequest struct {
	Quantity int `json:"quantity"`
}

func (req CreditPackCheckoutRequest) Validate() error {
	return validation.ValidateStruct(&req,
		validation.Field(&req.Quantity, validation.Required, validation.Min(1)),
	)
}

type SubscriptionCreditAddonUpdateRequest struct {
	Quantity int `json:"quantity"`
}

func (req SubscriptionCreditAddonUpdateRequest) Validate() error {
	return validation.ValidateStruct(&req,
		validation.Field(&req.Quantity, validation.Min(0)),
	)
}

type SubscriptionCreditAddonUpdateResponse = Subscription

type SubscriptionCreditAddonPreviewRequest = SubscriptionCreditAddonUpdateRequest

// SubscriptionCreditAddonPreviewResponse is what a change of extra credits
// costs right away. Action is "charge", "credit" toward future payments, or
// "none". RecurringAmount is what the subscription costs each period after.
// Amounts are in the smallest unit of the customer's currency, like cents.
type SubscriptionCreditAddonPreviewResponse struct {
	Action          string `json:"action"`
	Amount          string `json:"amount"`
	RecurringAmount string `json:"recurring_amount"`
	CurrencyCode    string `json:"currency_code"`
}
