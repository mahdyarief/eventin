package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/app"
	"eventin/internal/models"
)

const agreeOption = "Ya, saya bersedia"

func statementField(key, label string) map[string]any {
	return map[string]any{"field_key": key, "label": label, "field_type": "checkbox", "required": true, "options": []string{agreeOption}}
}

// checkEventPrice covers the admission price: free unless set, whole
// non-negative rupiah only. The event is left at Rp50.000.
func checkEventPrice(t *testing.T, server *fiber.App, superToken, eventPath, slug string, event map[string]any) {
	t.Helper()
	save := func(price any, wantStatus int, wantPublic float64) {
		t.Helper()
		event["price"] = price
		if status, out := adminCall(t, server, "PATCH", eventPath, superToken, event); status != wantStatus {
			t.Fatalf("save price %v: %d %v, want %d", price, status, out, wantStatus)
		}
		_, out := adminCall(t, server, "GET", "/api/v1/events/"+slug, "", nil)
		if public, _ := out["data"].(map[string]any); public["price"] != wantPublic {
			t.Fatalf("public price after saving %v = %v, want %v", price, public["price"], wantPublic)
		}
	}
	if event["price"] != float64(0) {
		t.Fatalf("price of an event created without one = %v, want 0", event["price"])
	}
	save(50_000, 200, 50_000)
	for _, invalid := range []any{-1, 1.5, "50000", "gratis"} {
		save(invalid, 400, 50_000)
	}
	save(0, 200, 0)
	save(50_000, 200, 50_000)
}

// testGenderQuotaRegistration drives a free dauroh with organizer-supplied
// facts, a mandatory WhatsApp number, required statements and separate
// Ikhwan/Akhwat quotas: each group closes on its own, also under concurrency.
func testGenderQuotaRegistration(t *testing.T, application *app.Application, db *sql.DB, server *fiber.App, superToken string) {
	t.Helper()
	const (
		slug    = "dauroh-kuota-gender"
		speaker = "Ustadz Fatahillah Aly, S.Ag., M.Ag. حفظه الله"
		hijri   = "30 Rajab 1448 H" // as given by the organizer, not the computed date
	)
	now := time.Now()
	status, out := adminCall(t, server, "POST", "/api/v1/events", superToken, map[string]any{
		"slug": slug, "title": "DAUROH RAMADAN 2027", "subtitle": "MENYAMBUT RAMADAN DENGAN ILMU",
		"organizer_name": "MT AL MUMTAHANAH", "speaker": speaker, "hijri_date": hijri, "end_time_label": "Dzuhur",
		"location": "Masjid Baiturrahman, Mitra Dago Parahyangan, Antapani, Kota Bandung",
		"timezone": "Asia/Jakarta", "status": "published", "require_phone": true,
		"capacity": 5, "enable_area_quota": true, "ikhwan_capacity": 2, "akhwat_capacity": 3,
		"starts_at": now.Add(48 * time.Hour), "registration_opens_at": now.Add(-time.Hour), "registration_closes_at": now.Add(24 * time.Hour),
		"description_html": "<ol><li>Wajib mengikuti seluruh rangkaian dauroh.</li></ol>",
	})
	if status != 201 {
		t.Fatalf("create event: %d %v", status, out)
	}
	created := out["data"].(map[string]any)
	eventPath := "/api/v1/events/" + created["id"].(string)
	checkEventPrice(t, server, superToken, eventPath, slug, created)
	if status, out := adminCall(t, server, "PUT", eventPath+"/form-fields", superToken, map[string]any{"fields": []map[string]any{
		{"field_key": "domisili", "label": "Domisili (kota/kabupaten)", "field_type": "text", "required": true},
		{"field_key": "usia", "label": "Usia", "field_type": "number", "required": true,
			"eligibility": map[string]any{"operator": "between", "number": 1, "number_max": 120}},
		statementField("pernyataan_1", "Bersedia mengikuti seluruh rangkaian dauroh dari awal sampai akhir."),
		statementField("pernyataan_2", "Tidak membawa anak berusia di bawah 10 tahun."),
	}}); status != 200 {
		t.Fatalf("save form fields: %d %v", status, out)
	}

	status, out = adminCall(t, server, "GET", "/api/v1/events/"+slug, "", nil)
	public, _ := out["data"].(map[string]any)
	for key, want := range map[string]any{
		"subtitle": "MENYAMBUT RAMADAN DENGAN ILMU", "organizer_name": "MT AL MUMTAHANAH", "speaker": speaker,
		"hijri_date": hijri, "end_time_label": "Dzuhur", "require_phone": true,
	} {
		if public[key] != want {
			t.Fatalf("public event %s = %v, want %v (status %d)", key, public[key], want, status)
		}
	}

	answers := func() map[string]any {
		return map[string]any{"domisili": "Kota Bandung", "usia": 30, "pernyataan_1": []string{agreeOption}, "pernyataan_2": []string{agreeOption}}
	}
	seq := 0
	register := func(name, area string, want int, mutate func(body, answers map[string]any)) {
		t.Helper()
		seq++
		body := map[string]any{"name": "Peserta", "email": fmt.Sprintf("dauroh%d@example.com", seq), "phone": "0812-3456-7890", "area": area, "answers": answers()}
		if mutate != nil {
			mutate(body, body["answers"].(map[string]any))
		}
		status, out := adminCall(t, server, "POST", "/api/v1/events/"+slug+"/registrations", "", body)
		if status != want {
			t.Fatalf("%s: %d %v, want %d", name, status, out, want)
		}
		if data, _ := out["data"].(map[string]any); want == 201 && data["area"] != area {
			t.Fatalf("%s: ticket area %v, want %s", name, data["area"], area)
		}
	}

	register("ikhwan", "ikhwan", 201, nil)
	register("akhwat", "akhwat", 201, nil)
	register("no gender", "", 400, nil)
	register("statement not ticked", "ikhwan", 400, func(_, a map[string]any) { a["pernyataan_2"] = []string{} })
	register("statement missing", "akhwat", 400, func(_, a map[string]any) { delete(a, "pernyataan_1") })
	register("invalid email", "ikhwan", 400, func(b, _ map[string]any) { b["email"] = "bukan-email" })
	register("missing whatsapp", "ikhwan", 400, func(b, _ map[string]any) { b["phone"] = "" })
	register("invalid whatsapp", "ikhwan", 400, func(b, _ map[string]any) { b["phone"] = "nomor saya" })
	register("age not a number", "ikhwan", 400, func(_, a map[string]any) { a["usia"] = "tiga puluh" })
	register("age below minimum", "ikhwan", 400, func(_, a map[string]any) { a["usia"] = 0 })
	register("age above maximum", "ikhwan", 400, func(_, a map[string]any) { a["usia"] = "121" })
	register("missing domicile", "ikhwan", 400, func(_, a map[string]any) { a["domisili"] = " " })

	// One Ikhwan seat is left: of eight simultaneous sign-ups exactly one wins.
	var won atomic.Int32
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			guest := models.Registration{Name: "Balapan", Email: fmt.Sprintf("balapan%d@example.com", i), Phone: "081234567890", Area: models.AreaIkhwan}
			if _, _, err := application.Repositories.Event.Register(context.Background(), slug, guest, fmt.Sprintf("race-token-%d", i), fmt.Sprintf("RACECODE%04d", i)); err == nil {
				won.Add(1)
			}
		})
	}
	wg.Wait()
	var ikhwan int
	if err := db.QueryRow(`SELECT count(*) FROM registrations r JOIN events e ON e.id = r.event_id WHERE e.slug = $1 AND r.area = 'ikhwan'`, slug).Scan(&ikhwan); err != nil {
		t.Fatal(err)
	}
	if won.Load() != 1 || ikhwan != 2 {
		t.Fatalf("concurrent ikhwan sign-ups: %d won, %d registered; want 1 and 2", won.Load(), ikhwan)
	}

	// Ikhwan is closed while Akhwat stays open until its own quota fills.
	register("ikhwan full", "ikhwan", 409, nil)
	register("akhwat 2", "akhwat", 201, nil)
	register("akhwat 3", "akhwat", 201, nil)
	register("akhwat full", "akhwat", 409, nil)

	// With every seat taken, the waitlist applies the same form rules.
	waiting := map[string]any{"name": "Menunggu", "email": "menunggu@example.com", "phone": "081234567890", "area": "ikhwan"}
	if status, out := adminCall(t, server, "POST", "/api/v1/events/"+slug+"/waitlist", "", waiting); status != 400 {
		t.Fatalf("waitlist without answers: %d %v, want 400", status, out)
	}
	waiting["answers"] = answers()
	if status, out := adminCall(t, server, "POST", "/api/v1/events/"+slug+"/waitlist", "", waiting); status != 201 {
		t.Fatalf("waitlist with answers: %d %v, want 201", status, out)
	}

	// Exported tickets carry the organizer's Hijri date next to the start time.
	tickets, _, err := application.Repositories.Event.ActiveTicketsForExport(context.Background(), uuid.MustParse(strings.TrimPrefix(eventPath, "/api/v1/events/")))
	if err != nil || len(tickets) == 0 || tickets[0].HijriDate != hijri || tickets[0].EndTimeLabel != "Dzuhur" || tickets[0].Price != 50_000 {
		t.Fatalf("ticket export event facts: %v %+v", err, tickets)
	}
}
