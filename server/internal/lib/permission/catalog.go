// Package permission is the single source of truth for the permission
// catalog, the fixed ids of the system roles and the permissions an
// event_staff assignment grants inside one event.
package permission

import "github.com/google/uuid"

// Permission keys. Handlers ask for these, never for role names.
const (
	EventsView   = "events.view"
	EventsCreate = "events.create"
	EventsEdit   = "events.edit"
	// EventsEditPublished only limits API keys: a session needs EventsEdit alone.
	EventsEditPublished = "events.edit_published"
	EventsDelete        = "events.delete"
	EventsPublish       = "events.publish"
	EventsStaff         = "events.staff"
	AttendeesView       = "attendees.view"
	AttendeesExport     = "attendees.export"
	AttendeesManage     = "attendees.manage"
	CheckinScan         = "checkin.scan"
	CheckinOverride     = "checkin.override"
	SeriesManage        = "series.manage"
	SeriesCertIssue     = "series.cert_issue"
	MaterialsPolicy     = "materials.policy"
	MasterManage        = "master.manage"
	CommsSend           = "comms.send"
	CommsTemplates      = "comms.templates"
	ReportsView         = "reports.view"
	StorefrontEdit      = "storefront.edit"
	StorefrontPublish   = "storefront.publish"
	SettingsManage      = "settings.manage"
	UsersView           = "users.view"
	UsersManage         = "users.manage"
	RolesManage         = "roles.manage"
	AuditView           = "audit.view"
)

// Definition describes one permission for the permissions table and the UI.
type Definition struct {
	Key         string `json:"key"`
	Module      string `json:"module"`
	Label       string `json:"label"`
	Description string `json:"description"`
}

// Catalog lists every permission, grouped by module. Boot syncs it into the
// permissions table (see AccessRepository.SyncCatalog).
var Catalog = []Definition{
	{EventsView, "events", "Lihat acara", "Melihat semua acara beserta detailnya."},
	{EventsCreate, "events", "Buat acara", "Membuat acara baru."},
	{EventsEdit, "events", "Ubah acara", "Mengubah data dan pengaturan acara."},
	{EventsEditPublished, "events", "Ubah acara terbit lewat kunci API", "Memberi kunci API hak mengubah isi dan gambar acara yang sudah terbit. Panel cukup memakai Ubah acara."},
	{EventsDelete, "events", "Hapus acara", "Menghapus acara."},
	{EventsPublish, "events", "Terbitkan acara", "Menerbitkan atau menarik acara."},
	{EventsStaff, "events", "Kelola petugas acara", "Menugaskan pengelola dan petugas acara."},
	{AttendeesView, "attendees", "Lihat peserta", "Melihat daftar peserta acara."},
	{AttendeesExport, "attendees", "Ekspor peserta", "Mengunduh data peserta."},
	{AttendeesManage, "attendees", "Kelola peserta", "Persetujuan, impor, ubah dan aksi massal peserta."},
	{CheckinScan, "checkin", "Pindai check-in", "Memindai tiket untuk check-in."},
	{CheckinOverride, "checkin", "Koreksi check-in", "Koreksi, checkout dan masuk ulang."},
	{SeriesManage, "series", "Kelola acara berseri", "Mengelola acara berseri dan portalnya."},
	{SeriesCertIssue, "series", "Terbitkan sertifikat", "Menerbitkan sertifikat acara berseri."},
	{MaterialsPolicy, "series", "Atur akses materi", "Memperluas akses materi acara."},
	{MasterManage, "master", "Kelola data master", "Kategori, pemateri dan lokasi."},
	{CommsSend, "comms", "Kirim komunikasi", "Mengirim dan mengulang email atau WhatsApp."},
	{CommsTemplates, "comms", "Kelola template komunikasi", "Template email dan WhatsApp."},
	{ReportsView, "reports", "Lihat laporan", "Monitor, log pindai dan riwayat kirim."},
	{StorefrontEdit, "storefront", "Ubah draf tampilan", "Mengubah draf tema dan SEO halaman publik."},
	{StorefrontPublish, "storefront", "Terbitkan tampilan", "Menerbitkan, memulihkan tampilan dan mengubah identitas situs."},
	{SettingsManage, "system", "Kelola pengaturan", "Penyelenggara dan metrik sistem."},
	{UsersView, "system", "Lihat pengguna", "Melihat pengguna, peran dan katalog izin."},
	{UsersManage, "system", "Kelola pengguna", "Mengubah peran dan status pengguna."},
	{RolesManage, "system", "Kelola peran", "Membuat peran dan mengatur matriks izin."},
	{AuditView, "system", "Lihat log audit", "Melihat riwayat perubahan akses."},
}

// Fixed ids of the system roles, seeded by migration 000033.
var (
	RoleSuperUserID   = uuid.MustParse("019b0000-0000-7000-8000-000000000001")
	RoleAdminID       = uuid.MustParse("019b0000-0000-7000-8000-000000000002")
	RoleKoordinatorID = uuid.MustParse("019b0000-0000-7000-8000-000000000003")
	RoleEditorID      = uuid.MustParse("019b0000-0000-7000-8000-000000000004")
	RoleMemberID      = uuid.MustParse("019b0000-0000-7000-8000-000000000005")
)

// Event staff roles stored in event_staff.role.
const (
	EventRoleManager = "manager"
	EventRoleStaff   = "staff"
)

var eventStaffPerms = map[string]Set{
	EventRoleManager: NewSet(EventsView, EventsEdit, EventsStaff, AttendeesView, AttendeesExport,
		AttendeesManage, CheckinScan, CheckinOverride, CommsSend, ReportsView),
	EventRoleStaff: NewSet(EventsView, AttendeesView, CheckinScan),
}

// EventStaffPerms returns what an event_staff role grants inside its event;
// an unknown role grants nothing.
func EventStaffPerms(eventRole string) Set {
	return eventStaffPerms[eventRole]
}

// KeyScopes lists the permission keys an integration API key may carry.
// settings.manage is never included because it can mint new keys.
var KeyScopes = []string{
	EventsView,
	EventsEdit,
	EventsEditPublished,
	StorefrontEdit,
	StorefrontPublish,
}

// AllKeys returns every catalog key.
func AllKeys() []string {
	keys := make([]string, len(Catalog))
	for i, d := range Catalog {
		keys[i] = d.Key
	}
	return keys
}
