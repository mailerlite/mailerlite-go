package mailerlite

import (
	"context"
	"fmt"
	"net/http"
)

const campaignEndpoint = "/campaigns"

// CampaignService defines an interface for campaign-related operations.
type CampaignService interface {
	List(ctx context.Context, options *ListCampaignOptions) (*RootCampaigns, *Response, error)
	Get(ctx context.Context, campaignID string) (*RootCampaign, *Response, error)
	Create(ctx context.Context, campaign *CreateCampaign) (*RootCampaign, *Response, error)
	Update(ctx context.Context, campaignID string, campaign *UpdateCampaign) (*RootCampaign, *Response, error)
	Schedule(ctx context.Context, campaignID string, campaign *ScheduleCampaign) (*RootCampaign, *Response, error)
	Cancel(ctx context.Context, campaignID string) (*RootCampaign, *Response, error)
	Subscribers(ctx context.Context, options *ListCampaignSubscriberOptions) (*RootCampaignSubscribers, *Response, error)
	Languages(ctx context.Context) (*RootCampaignLanguages, *Response, error)
	Delete(ctx context.Context, campaignID string) (*Response, error)
	EcommerceStats(ctx context.Context, campaignID string, options *EcommerceReportOptions) (*RootEcommerceReport, *Response, error)
	EcommerceOrders(ctx context.Context, campaignID string, options *EcommerceReportOptions) (*RootEcommerceReportOrders, *Response, error)
	StartDeliverabilityCheck(ctx context.Context, campaignID string) (*RootDeliverabilityCheck, *Response, error)
	GetDeliverabilityCheck(ctx context.Context, campaignID, checkID string) (*RootDeliverabilityCheck, *Response, error)
}

// campaignService implements CampaignService.
type campaignService struct {
	*service
}

// RootCampaigns - campaigns response
type RootCampaigns struct {
	Data  []Campaign `json:"data"`
	Links Links      `json:"links"`
	Meta  Meta       `json:"meta"`
}

// RootCampaign - single campaign response
type RootCampaign struct {
	Data Campaign `json:"data"`
}

type RootCampaignSubscribers struct {
	Data  []CampaignSubscriber `json:"data"`
	Links Links                `json:"links"`
	Meta  Meta                 `json:"meta"`
}

type RootCampaignLanguages struct {
	Data []CampaignLanguage
}

type Campaign struct {
	ID                         string             `json:"id"`
	AccountID                  string             `json:"account_id"`
	Name                       string             `json:"name"`
	Type                       string             `json:"type"`
	Status                     string             `json:"status"`
	MissingData                []interface{}      `json:"missing_data"`
	Settings                   CampaignSettings   `json:"settings"`
	Filter                     [][]CampaignFilter `json:"filter"`
	FilterForHumans            [][]string         `json:"filter_for_humans"`
	DeliverySchedule           string             `json:"delivery_schedule"`
	LanguageID                 string             `json:"language_id"`
	CreatedAt                  string             `json:"created_at"`
	UpdatedAt                  string             `json:"updated_at"`
	ScheduledFor               string             `json:"scheduled_for"`
	QueuedAt                   string             `json:"queued_at"`
	StartedAt                  string             `json:"started_at"`
	FinishedAt                 string             `json:"finished_at"`
	StoppedAt                  interface{}        `json:"stopped_at"`
	DefaultEmailID             string             `json:"default_email_id"`
	Emails                     []Email            `json:"emails"`
	UsedInAutomations          bool               `json:"used_in_automations"`
	TypeForHumans              string             `json:"type_for_humans"`
	Stats                      Stats              `json:"stats"`
	IsStopped                  bool               `json:"is_stopped"`
	HasWinner                  interface{}        `json:"has_winner"`
	WinnerVersionForHuman      interface{}        `json:"winner_version_for_human"`
	WinnerSendingTimeForHumans interface{}        `json:"winner_sending_time_for_humans"`
	WinnerSelectedManuallyAt   interface{}        `json:"winner_selected_manually_at"`
	UsesEcommerce              bool               `json:"uses_ecommerce"`
	UsesSurvey                 bool               `json:"uses_survey"`
	CanBeScheduled             bool               `json:"can_be_scheduled"`
	Warnings                   []interface{}      `json:"warnings"`
	InitialCreatedAt           interface{}        `json:"initial_created_at"`
	IsCurrentlySendingOut      bool               `json:"is_currently_sending_out"`
}

type CampaignSettings struct {
	TrackOpens         bool `json:"track_opens"`
	UseGoogleAnalytics bool `json:"use_google_analytics"`
	EcommerceTracking  bool `json:"ecommerce_tracking"`
}

type CampaignFilter struct {
	Operator string        `json:"operator"`
	Args     []interface{} `json:"args"`
}

type Email struct {
	ID            string      `json:"id"`
	AccountID     string      `json:"account_id"`
	EmailableID   string      `json:"emailable_id"`
	EmailableType string      `json:"emailable_type"`
	Type          string      `json:"type"`
	From          string      `json:"from"`
	FromName      string      `json:"from_name"`
	Name          string      `json:"name"`
	Subject       string      `json:"subject"`
	PlainText     string      `json:"plain_text"`
	ScreenshotURL string      `json:"screenshot_url"`
	PreviewURL    string      `json:"preview_url"`
	CreatedAt     string      `json:"created_at"`
	UpdatedAt     string      `json:"updated_at"`
	IsDesigned    bool        `json:"is_designed"`
	LanguageID    float64     `json:"language_id"`
	IsWinner      bool        `json:"is_winner"`
	Stats         Stats       `json:"stats"`
	SendAfter     interface{} `json:"send_after"`
	TrackOpens    bool        `json:"track_opens"`
}

type Stats struct {
	Sent              int             `json:"sent"`
	OpensCount        int             `json:"opens_count"`
	UniqueOpensCount  int             `json:"unique_opens_count"`
	OpenRate          OpenRate        `json:"open_rate"`
	ClicksCount       int             `json:"clicks_count"`
	UniqueClicksCount int             `json:"unique_clicks_count"`
	ClickRate         ClickRate       `json:"click_rate"`
	UnsubscribesCount int             `json:"unsubscribes_count"`
	UnsubscribeRate   UnsubscribeRate `json:"unsubscribe_rate"`
	SpamCount         int             `json:"spam_count"`
	SpamRate          SpamRate        `json:"spam_rate"`
	HardBouncesCount  int             `json:"hard_bounces_count"`
	HardBounceRate    HardBounceRate  `json:"hard_bounce_rate"`
	SoftBouncesCount  int             `json:"soft_bounces_count"`
	SoftBounceRate    SoftBounceRate  `json:"soft_bounce_rate"`
	ForwardsCount     int             `json:"forwards_count"`
	ClickToOpenRate   ClickToOpenRate `json:"click_to_open_rate"`
}

// ListCampaignOptions - modifies the behavior of campaignService.List method
type ListCampaignOptions struct {
	Filters *[]Filter `json:"filters,omitempty"`
	Page    int       `url:"page,omitempty"`
	Limit   int       `url:"limit,omitempty"`
}

// GetCampaignOptions - modifies the behavior of campaignService.Get method
type GetCampaignOptions struct {
	ID int `json:"id,omitempty"`
}

type UpdateCampaign CreateCampaign

// CreateCampaign - modifies the behavior of campaignService.Create method
type CreateCampaign struct {
	Name           string          `json:"name"`
	LanguageID     int             `json:"language_id,omitempty"`
	Type           string          `json:"type"`
	Emails         []Emails        `json:"emails"`
	Groups         []string        `json:"groups,omitempty"`
	Segments       []string        `json:"segments,omitempty"`
	AbSettings     *AbSettings     `json:"ab_settings,omitempty"`
	ResendSettings *ResendSettings `json:"resend_settings,omitempty"`
}

// Emails - an email of CreateCampaign and UpdateCampaign.
// Editor and TemplateID work only with campaignService.Create. Set Editor to EmailEditorSimple to build the email
// with the simple editor, and then edit it with EmailService. Do not set Content with the simple editor.
// TemplateID is optional, and works only with EmailEditorSimple. Use a simple editor template from the shared gallery,
// or a template that you saved from your own email with EmailService.CreateTemplate (convert its Data.ID to an int).
// The API copies the template into the new email. Without TemplateID, the email starts from the default blank template.
// Use the same Editor and the same TemplateID on every email of the campaign.
type Emails struct {
	Subject    string `json:"subject"`
	FromName   string `json:"from_name"`
	From       string `json:"from"`
	ReplyTo    string `json:"reply_to,omitempty"`
	Content    string `json:"content,omitempty"`
	Editor     string `json:"editor,omitempty"`
	TemplateID int    `json:"template_id,omitempty"`
}

type AbSettings struct {
	TestType        string `json:"test_type"`
	SelectWinnerBy  string `json:"select_winner_by"`
	AfterTimeAmount int    `json:"after_time_amount"`
	AfterTimeUnit   string `json:"after_time_unit"`
	TestSplit       int    `json:"test_split"`
	BValue          BValue `json:"b_value"`
}

type BValue struct {
	Subject  string `json:"subject,omitempty"`
	FromName string `json:"from_name,omitempty"`
	From     string `json:"from,omitempty"`
}

type ResendSettings struct {
	TestType       string `json:"test_type"`
	SelectWinnerBy string `json:"select_winner_by"`
	BValue         BValue `json:"b_value"`
}

// ScheduleCampaign - modifies the behavior of campaignService.Schedule method
type ScheduleCampaign struct {
	Delivery string    `json:"delivery"`
	Schedule *Schedule `json:"schedule,omitempty"`
	Resend   *Resend   `json:"resend,omitempty"`
}

type Schedule struct {
	Date       string `json:"date"`
	Hours      string `json:"hours"`
	Minutes    string `json:"minutes"`
	TimezoneID int    `json:"timezone_id,omitempty"`
}

type Resend struct {
	Delivery   string `json:"delivery"`
	Date       string `json:"date"`
	Hours      string `json:"hours"`
	Minutes    string `json:"minutes"`
	TimezoneID int    `json:"timezone_id,omitempty"`
}

type CampaignSubscriber struct {
	ID          string     `json:"id"`
	OpensCount  int        `json:"opens_count"`
	ClicksCount int        `json:"clicks_count"`
	Subscriber  Subscriber `json:"subscriber"`
}

type CampaignLanguage struct {
	Id        string `json:"id"`
	Shortcode string `json:"shortcode"`
	Iso639    string `json:"iso639"`
	Name      string `json:"name"`
	Direction string `json:"direction"`
}

type ListCampaignSubscriberOptions struct {
	CampaignID string    `url:"-"`
	Filters    *[]Filter `json:"filters,omitempty"`
	Page       int       `url:"page,omitempty"`
	Sort       string    `url:"sort,omitempty"`
	Limit      int       `url:"limit,omitempty"`
	Include    string    `url:"include,omitempty"`
}

// List - list of campaigns
func (s *campaignService) List(ctx context.Context, options *ListCampaignOptions) (*RootCampaigns, *Response, error) {
	req, err := s.client.newRequest(http.MethodGet, campaignEndpoint, options)
	if err != nil {
		return nil, nil, err
	}

	root := new(RootCampaigns)
	res, err := s.client.do(ctx, req, root)
	if err != nil {
		return nil, res, err
	}

	return root, res, nil
}

// Get - get a single campaign ID
func (s *campaignService) Get(ctx context.Context, campaignID string) (*RootCampaign, *Response, error) {
	path := fmt.Sprintf("%s/%s", campaignEndpoint, campaignID)
	req, err := s.client.newRequest(http.MethodGet, path, nil)
	if err != nil {
		return nil, nil, err
	}

	root := new(RootCampaign)
	res, err := s.client.do(ctx, req, root)
	if err != nil {
		return nil, res, err
	}

	return root, res, nil
}

func (s *campaignService) Create(ctx context.Context, campaign *CreateCampaign) (*RootCampaign, *Response, error) {
	req, err := s.client.newRequest(http.MethodPost, campaignEndpoint, campaign)
	if err != nil {
		return nil, nil, err
	}

	root := new(RootCampaign)
	res, err := s.client.do(ctx, req, root)
	if err != nil {
		return nil, res, err
	}

	return root, res, nil
}

func (s *campaignService) Update(ctx context.Context, campaignID string, campaign *UpdateCampaign) (*RootCampaign, *Response, error) {
	path := fmt.Sprintf("%s/%s", campaignEndpoint, campaignID)
	req, err := s.client.newRequest(http.MethodPut, path, campaign)
	if err != nil {
		return nil, nil, err
	}

	root := new(RootCampaign)
	res, err := s.client.do(ctx, req, root)
	if err != nil {
		return nil, res, err
	}

	return root, res, nil
}

func (s *campaignService) Schedule(ctx context.Context, campaignID string, campaign *ScheduleCampaign) (*RootCampaign, *Response, error) {
	path := fmt.Sprintf("%s/%s/schedule", campaignEndpoint, campaignID)
	req, err := s.client.newRequest(http.MethodPost, path, campaign)
	if err != nil {
		return nil, nil, err
	}

	root := new(RootCampaign)
	res, err := s.client.do(ctx, req, root)
	if err != nil {
		return nil, res, err
	}

	return root, res, nil
}

// Cancel - cancel a single campaign
func (s *campaignService) Cancel(ctx context.Context, campaignID string) (*RootCampaign, *Response, error) {
	path := fmt.Sprintf("%s/%s/cancel", campaignEndpoint, campaignID)
	req, err := s.client.newRequest(http.MethodPost, path, nil)
	if err != nil {
		return nil, nil, err
	}

	root := new(RootCampaign)
	res, err := s.client.do(ctx, req, root)
	if err != nil {
		return nil, res, err
	}

	return root, res, nil
}

// Subscribers - get subscribers activity of a campaign
func (s *campaignService) Subscribers(ctx context.Context, options *ListCampaignSubscriberOptions) (*RootCampaignSubscribers, *Response, error) {
	path := fmt.Sprintf("%s/%s/reports/subscriber-activity", campaignEndpoint, options.CampaignID)

	req, err := s.client.newRequest(http.MethodGet, path, options)
	if err != nil {
		return nil, nil, err
	}

	root := new(RootCampaignSubscribers)
	res, err := s.client.do(ctx, req, root)
	if err != nil {
		return nil, res, err
	}

	return root, res, nil
}

func (s *campaignService) Languages(ctx context.Context) (*RootCampaignLanguages, *Response, error) {
	path := fmt.Sprintf("%s/languages", campaignEndpoint)
	req, err := s.client.newRequest(http.MethodGet, path, nil)
	if err != nil {
		return nil, nil, err
	}

	root := new(RootCampaignLanguages)
	res, err := s.client.do(ctx, req, root)
	if err != nil {
		return nil, res, err
	}

	return root, res, nil
}

func (s *campaignService) Delete(ctx context.Context, campaignID string) (*Response, error) {
	path := fmt.Sprintf("%s/%s", campaignEndpoint, campaignID)

	req, err := s.client.newRequest(http.MethodDelete, path, nil)
	if err != nil {
		return nil, err
	}

	res, err := s.client.do(ctx, req, nil)
	if err != nil {
		return res, err
	}

	return res, nil
}

func (s *campaignService) EcommerceStats(ctx context.Context, campaignID string, options *EcommerceReportOptions) (*RootEcommerceReport, *Response, error) {
	path := fmt.Sprintf("%s/%s/reports/ecommerce", campaignEndpoint, campaignID)
	root := new(RootEcommerceReport)
	res, err := send(ctx, s.service, http.MethodGet, path, options, root)
	if err != nil {
		return nil, res, err
	}

	return root, res, nil
}

func (s *campaignService) EcommerceOrders(ctx context.Context, campaignID string, options *EcommerceReportOptions) (*RootEcommerceReportOrders, *Response, error) {
	path := fmt.Sprintf("%s/%s/reports/ecommerce/orders", campaignEndpoint, campaignID)
	root := new(RootEcommerceReportOrders)
	res, err := send(ctx, s.service, http.MethodGet, path, options, root)
	if err != nil {
		return nil, res, err
	}

	return root, res, nil
}

type RootDeliverabilityCheck struct {
	Data DeliverabilityCheck `json:"data"`
}

type DeliverabilityCheck struct {
	ID          string  `json:"id"`
	CampaignID  string  `json:"campaign_id"`
	Status      string  `json:"status"`
	CheckedAt   string  `json:"checked_at"`
	CompletedAt *string `json:"completed_at"`
	// IsOutdated is true once the email has changed since the check ran.
	IsOutdated       bool `json:"is_outdated"`
	HasSendingDomain bool `json:"has_sending_domain"`
	// Score is nil until the check is complete.
	Score     *int                        `json:"score"`
	Checks    []DeliverabilityCheckResult `json:"checks"`
	Placement DeliverabilityPlacement     `json:"placement"`
}

type DeliverabilityCheckResult struct {
	Type       string                  `json:"type"`
	Category   string                  `json:"category"`
	Status     string                  `json:"status"`
	Conclusion *string                 `json:"conclusion"`
	Findings   []DeliverabilityFinding `json:"findings"`
}

// DeliverabilityFinding holds the fields of every finding type; Type says which ones are set.
type DeliverabilityFinding struct {
	Type         string   `json:"type"`
	Phrase       string   `json:"phrase,omitempty"`
	Location     string   `json:"location,omitempty"`
	URL          string   `json:"url,omitempty"`
	Src          string   `json:"src,omitempty"`
	Text         string   `json:"text,omitempty"`
	Status       *int     `json:"status,omitempty"`
	Tag          string   `json:"tag,omitempty"`
	Alternatives []string `json:"alternatives,omitempty"`
	Message      string   `json:"message,omitempty"`
	Line         int      `json:"line,omitempty"`
	Value        string   `json:"value,omitempty"`
	Rule         string   `json:"rule,omitempty"`
	Description  string   `json:"description,omitempty"`
	Score        float64  `json:"score,omitempty"`
	Domain       *string  `json:"domain,omitempty"`
	Error        *string  `json:"error,omitempty"`
	Policy       *string  `json:"policy,omitempty"`
	List         string   `json:"list,omitempty"`
}

type DeliverabilityPlacement struct {
	Status                string                             `json:"status"`
	CompletedAt           *string                            `json:"completed_at"`
	Weighted              bool                               `json:"weighted"`
	Percentages           DeliverabilityPlacementPercentages `json:"percentages"`
	UntestedAudienceShare *float64                           `json:"untested_audience_share"`
	Providers             []DeliverabilityPlacementProvider  `json:"providers"`
	SpamWarnings          []DeliverabilitySpamWarning        `json:"spam_warnings"`
}

type DeliverabilityPlacementPercentages struct {
	Inbox      float64 `json:"inbox"`
	Spam       float64 `json:"spam"`
	NotChecked float64 `json:"not_checked"`
}

type DeliverabilityPlacementProvider struct {
	Provider      string                             `json:"provider"`
	Status        string                             `json:"status"`
	AudienceShare float64                            `json:"audience_share"`
	Percentages   DeliverabilityPlacementPercentages `json:"percentages"`
}

type DeliverabilitySpamWarning struct {
	Provider      string  `json:"provider"`
	AudienceShare float64 `json:"audience_share"`
}

// StartDeliverabilityCheck checks a draft campaign's content and inbox placement. Inbox placement takes a few
// minutes, so poll GetDeliverabilityCheck. A running check is returned instead of a new one; 10 starts per hour per account.
func (s *campaignService) StartDeliverabilityCheck(ctx context.Context, campaignID string) (*RootDeliverabilityCheck, *Response, error) {
	if err := checkEmailID(campaignID); err != nil {
		return nil, nil, err
	}

	path := fmt.Sprintf("%s/%s/deliverability-checks", campaignEndpoint, campaignID)
	root := new(RootDeliverabilityCheck)
	res, err := send(ctx, s.service, http.MethodPost, path, nil, root)
	if err != nil {
		return nil, res, err
	}

	return root, res, nil
}

func (s *campaignService) GetDeliverabilityCheck(ctx context.Context, campaignID, checkID string) (*RootDeliverabilityCheck, *Response, error) {
	for _, id := range []string{campaignID, checkID} {
		if err := checkEmailID(id); err != nil {
			return nil, nil, err
		}
	}

	path := fmt.Sprintf("%s/%s/deliverability-checks/%s", campaignEndpoint, campaignID, checkID)
	root := new(RootDeliverabilityCheck)
	res, err := send(ctx, s.service, http.MethodGet, path, nil, root)
	if err != nil {
		return nil, res, err
	}

	return root, res, nil
}
