package mcpserver

import (
	"encoding/json"
	"maps"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// EventLink is one extra button on the event page.
type EventLink struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// EventContent holds every event field an agent may change, so get_event
// returns exactly what update_event accepts. The status is not one of them.
type EventContent struct {
	Slug                         string      `json:"slug"`
	Title                        string      `json:"title"`
	Subtitle                     string      `json:"subtitle"`
	OrganizerName                string      `json:"organizer_name"`
	DescriptionHTML              string      `json:"description_html"`
	Speaker                      string      `json:"speaker"`
	SpeakerID                    *string     `json:"speaker_id"`
	Location                     string      `json:"location"`
	LocationID                   *string     `json:"location_id"`
	Gate                         string      `json:"gate"`
	StartsAt                     string      `json:"starts_at"`
	Timezone                     string      `json:"timezone"`
	HijriDate                    string      `json:"hijri_date"`
	EndTimeLabel                 string      `json:"end_time_label"`
	RegistrationOpensAt          string      `json:"registration_opens_at"`
	RegistrationClosesAt         string      `json:"registration_closes_at"`
	Capacity                     int         `json:"capacity"`
	EnableAreaQuota              bool        `json:"enable_area_quota"`
	IkhwanCapacity               *int        `json:"ikhwan_capacity"`
	AkhwatCapacity               *int        `json:"akhwat_capacity"`
	IkhwanGate                   string      `json:"ikhwan_gate"`
	AkhwatGate                   string      `json:"akhwat_gate"`
	AllowFamilyRegistration      bool        `json:"allow_family_registration"`
	MaxTicketsPerContact         int         `json:"max_tickets_per_contact"`
	WaitlistOfferHours           int         `json:"waitlist_offer_hours"`
	RequirePhone                 bool        `json:"require_phone"`
	RequireApproval              bool        `json:"require_approval"`
	AllowReentry                 bool        `json:"allow_reentry"`
	IsPrivate                    bool        `json:"is_private"`
	IsSeries                     bool        `json:"is_series"`
	Price                        int         `json:"price"`
	ConsumptionEnabled           bool        `json:"consumption_enabled"`
	ConsumptionPortionsPerPerson int         `json:"consumption_portions_per_person"`
	ConsumptionFieldKey          string      `json:"consumption_field_key"`
	ConsumptionNote              string      `json:"consumption_note"`
	ThemeColor                   string      `json:"theme_color"`
	CTAText                      string      `json:"cta_text"`
	ExtraLinks                   []EventLink `json:"extra_links"`
	TicketHolderInfo             string      `json:"ticket_holder_info"`
}

// EventDetailOutput is what get_event and every event write return.
type EventDetailOutput struct {
	ID      string `json:"id"`
	Status  string `json:"status"`
	Version string `json:"version"`
	URL     string `json:"url"`
	// BannerURL is site-relative and empty when the event has no image.
	BannerURL string `json:"banner_url"`
	EventContent
}

func eventURL(publicURL, slug string) string {
	return publicURL + "/e/" + slug
}

// eventDetailResult turns the REST event, or the error that replaced it, into
// a tool result.
func eventDetailResult(data json.RawMessage, errRes *mcp.CallToolResult, publicURL string) (*mcp.CallToolResult, EventDetailOutput, error) {
	if errRes != nil {
		return errRes, EventDetailOutput{}, nil
	}
	var ev rawEvent
	if isNullJSON(data) || json.Unmarshal(data, &ev) != nil {
		return errorResult("Respons detail acara tidak dapat dibaca."), EventDetailOutput{}, nil
	}
	if ev.ExtraLinks == nil {
		ev.ExtraLinks = []EventLink{}
	}
	return nil, EventDetailOutput{
		ID: ev.ID, Status: ev.Status, Version: ev.Version, URL: eventURL(publicURL, ev.Slug),
		BannerURL: ev.BannerURL, EventContent: ev.EventContent,
	}, nil
}

func textField(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}

func flagField(description string) map[string]any {
	return map[string]any{"type": "boolean", "description": description}
}

func countField(description string) map[string]any {
	return map[string]any{"type": "integer", "description": description}
}

// orNull lets null clear an optional field.
func orNull(field map[string]any) map[string]any {
	out := maps.Clone(field)
	out["type"] = []any{field["type"], "null"}
	return out
}

func timeField(description string) map[string]any {
	return map[string]any{"type": "string", "format": "date-time", "description": description + " RFC 3339 dengan offset, misalnya 2027-03-07T09:00:00+07:00; tahun 2000–2100."}
}

// eventContentFields describes EventContent to the agent. Limits stay in the
// REST validation, which answers with the same messages as the panel.
var eventContentFields = map[string]any{
	"slug":                            textField("Alamat halaman /e/<slug>: huruf kecil, angka, dan tanda hubung. Tidak dapat diubah setelah ada pendaftar."),
	"title":                           textField("Judul acara."),
	"subtitle":                        textField("Subjudul."),
	"organizer_name":                  textField("Nama penyelenggara di halaman acara."),
	"description_html":                textField("Deskripsi dalam HTML sederhana; server membersihkannya. Maks. 20.000 karakter."),
	"speaker":                         textField("Nama pemateri."),
	"speaker_id":                      orNull(textField("UUID pemateri dari data master, atau null.")),
	"location":                        textField("Nama atau alamat lokasi."),
	"location_id":                     orNull(textField("UUID lokasi dari data master, atau null.")),
	"gate":                            textField("Gerbang masuk."),
	"starts_at":                       timeField("Waktu mulai."),
	"timezone":                        textField("Zona waktu IANA, misalnya Asia/Jakarta."),
	"hijri_date":                      textField("Tanggal Hijriah apa adanya dari penyelenggara; jangan dihitung sendiri."),
	"end_time_label":                  textField("Keterangan waktu selesai, misalnya Dzuhur."),
	"registration_opens_at":           timeField("Pendaftaran dibuka."),
	"registration_closes_at":          timeField("Pendaftaran ditutup; harus setelah dibuka."),
	"capacity":                        countField("Kuota peserta, minimal 1."),
	"enable_area_quota":               flagField("Pisahkan kuota ikhwan dan akhwat."),
	"ikhwan_capacity":                 orNull(countField("Kuota ikhwan, atau null.")),
	"akhwat_capacity":                 orNull(countField("Kuota akhwat, atau null.")),
	"ikhwan_gate":                     textField("Gerbang ikhwan."),
	"akhwat_gate":                     textField("Gerbang akhwat."),
	"allow_family_registration":       flagField("Satu kontak boleh mendaftarkan beberapa orang."),
	"max_tickets_per_contact":         countField("Batas tiket per kontak untuk pendaftaran keluarga."),
	"waitlist_offer_hours":            countField("Lama tawaran daftar tunggu berlaku, dalam jam."),
	"require_phone":                   flagField("Nomor WhatsApp wajib diisi."),
	"require_approval":                flagField("Pendaftaran menunggu persetujuan panitia."),
	"allow_reentry":                   flagField("Peserta boleh keluar lalu masuk lagi."),
	"is_private":                      flagField("Sembunyikan dari agenda publik."),
	"is_series":                       flagField("Acara bagian dari kajian berseri."),
	"price":                           countField("Harga dalam rupiah bulat; 0 berarti gratis. Hanya informasi."),
	"consumption_enabled":             flagField("Aktifkan pembagian konsumsi."),
	"consumption_portions_per_person": countField("Porsi konsumsi per orang."),
	"consumption_field_key":           textField("Kunci isian formulir yang menentukan konsumsi."),
	"consumption_note":                textField("Catatan konsumsi."),
	"theme_color":                     textField("Warna halaman acara, #rrggbb, atau teks kosong untuk bawaan."),
	"cta_text":                        textField("Teks tombol daftar."),
	"extra_links": map[string]any{
		"type":        "array",
		"description": "Tautan tambahan; mengganti seluruh daftar.",
		"items": map[string]any{
			"type": "object", "additionalProperties": false, "required": []string{"label", "url"},
			"properties": map[string]any{"label": textField("Teks tautan."), "url": textField("Alamat HTTPS.")},
		},
	},
	"ticket_holder_info": textField("Info yang hanya dilihat pemegang tiket."),
}
