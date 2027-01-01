package models

import (
	"time"

	"github.com/google/uuid"
)

// PublicEvent is the storefront contract for GET /api/v1/events and
// GET /api/v1/events/:slug. It lists every field explicitly, so operational
// data on Event (attendance, approvals, analytics, staff notes,
// ticket-holder info) can never leak by gaining a JSON tag.
type PublicEvent struct {
	ID                      uuid.UUID          `json:"id"`
	Slug                    string             `json:"slug"`
	Title                   string             `json:"title"`
	Subtitle                string             `json:"subtitle"`
	OrganizerName           string             `json:"organizer_name"`
	HijriDate               string             `json:"hijri_date"`
	EndTimeLabel            string             `json:"end_time_label"`
	RequirePhone            bool               `json:"require_phone"`
	Price                   int                `json:"price"`
	Speaker                 string             `json:"speaker"`
	Location                string             `json:"location"`
	LocationMapsURL         string             `json:"location_maps_url,omitempty"`
	Gate                    string             `json:"gate"`
	StartsAt                time.Time          `json:"starts_at"`
	Timezone                string             `json:"timezone"`
	RegistrationOpensAt     time.Time          `json:"registration_opens_at"`
	RegistrationClosesAt    time.Time          `json:"registration_closes_at"`
	Capacity                int                `json:"capacity"`
	Registered              int                `json:"registered"`
	EnableAreaQuota         bool               `json:"enable_area_quota"`
	IkhwanCapacity          *int               `json:"ikhwan_capacity,omitempty"`
	AkhwatCapacity          *int               `json:"akhwat_capacity,omitempty"`
	IkhwanGate              string             `json:"ikhwan_gate"`
	AkhwatGate              string             `json:"akhwat_gate"`
	IkhwanRegistered        int                `json:"ikhwan_registered"`
	AkhwatRegistered        int                `json:"akhwat_registered"`
	AllowFamilyRegistration bool               `json:"allow_family_registration"`
	MaxTicketsPerContact    int                `json:"max_tickets_per_contact"`
	WaitlistOfferHours      int                `json:"waitlist_offer_hours"`
	WaitlistOffered         int                `json:"waitlist_offered"`
	WaitlistWaiting         int                `json:"waitlist_waiting"`
	IsPrivate               bool               `json:"is_private"`
	IsSeries                bool               `json:"is_series"`
	Series                  *PublicEventSeries `json:"series,omitempty"`
	RequireApproval         bool               `json:"require_approval"`
	Status                  string             `json:"status"`
	CancelledAt             *time.Time         `json:"cancelled_at"`
	CancelReason            string             `json:"cancel_reason"`
	ArchivedAt              *time.Time         `json:"archived_at"`
	BannerURL               string             `json:"banner_url"`
	DescriptionHTML         string             `json:"description_html"`
	ThemeColor              string             `json:"theme_color"`
	CTAText                 string             `json:"cta_text"`
	ExtraLinks              []EventLink        `json:"extra_links"`
	WhatsAppTemplate        string             `json:"whatsapp_template,omitempty"`
	Sessions                []EventSession     `json:"sessions,omitempty"`
	FormFields              []EventFormField   `json:"form_fields,omitempty"`
}

// NewPublicEvent copies the storefront fields of a decorated event.
func NewPublicEvent(e Event) PublicEvent {
	links := e.ExtraLinks
	if links == nil {
		links = []EventLink{}
	}
	return PublicEvent{
		ID: e.ID, Slug: e.Slug, Title: e.Title, Speaker: e.Speaker,
		Subtitle: e.Subtitle, OrganizerName: e.OrganizerName, HijriDate: e.HijriDate,
		EndTimeLabel: e.EndTimeLabel, RequirePhone: e.RequirePhone, Price: e.Price,
		Location: e.Location, LocationMapsURL: e.LocationMapsURL, Gate: e.Gate,
		StartsAt: e.StartsAt, Timezone: e.Timezone,
		RegistrationOpensAt: e.RegistrationOpensAt, RegistrationClosesAt: e.RegistrationClosesAt,
		Capacity: e.Capacity, Registered: e.Registered,
		EnableAreaQuota: e.EnableAreaQuota, IkhwanCapacity: e.IkhwanCapacity, AkhwatCapacity: e.AkhwatCapacity,
		IkhwanGate: e.IkhwanGate, AkhwatGate: e.AkhwatGate,
		IkhwanRegistered: e.IkhwanRegistered, AkhwatRegistered: e.AkhwatRegistered,
		AllowFamilyRegistration: e.AllowFamilyRegistration, MaxTicketsPerContact: e.MaxTicketsPerContact,
		WaitlistOfferHours: e.WaitlistOfferHours, WaitlistOffered: e.WaitlistOffered, WaitlistWaiting: e.WaitlistWaiting,
		IsPrivate: e.IsPrivate, IsSeries: e.IsSeries, Series: e.Series, RequireApproval: e.RequireApproval,
		Status: e.Status, CancelledAt: e.CancelledAt, CancelReason: e.CancelReason, ArchivedAt: e.ArchivedAt,
		BannerURL: e.BannerURL, DescriptionHTML: e.DescriptionHTML, ThemeColor: e.ThemeColor, CTAText: e.CTAText,
		ExtraLinks: links, WhatsAppTemplate: e.WhatsAppTemplate,
		Sessions: e.Sessions, FormFields: e.FormFields,
	}
}

// NewPublicEvents maps an agenda list to its storefront contract.
func NewPublicEvents(events []Event) []PublicEvent {
	out := make([]PublicEvent, len(events))
	for i, e := range events {
		out[i] = NewPublicEvent(e)
	}
	return out
}
