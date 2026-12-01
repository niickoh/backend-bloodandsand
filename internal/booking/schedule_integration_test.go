package booking_test

import (
	"context"
	"testing"
	"time"

	"github.com/bloodandsand/backend/internal/schedule"
)

// Changing the timetable never offers a block twice and never drops booked students.
func TestScheduleChangesKeepOneClassPerBlock(t *testing.T) {
	a := newApp(t)
	ctx := context.Background()
	loc := a.Schedule.Location()
	day := time.Now().In(loc).AddDate(0, 0, 3)
	date := day.Format(time.DateOnly)
	at := func(hm string) time.Time {
		t0, _ := time.ParseInLocation("2006-01-02 15:04", date+" "+hm, loc)
		return t0
	}
	var semi int64
	if err := a.Pool.QueryRow(ctx, `SELECT id FROM disciplines WHERE slug = 'semi-personalizado'`).Scan(&semi); err != nil {
		t.Fatal(err)
	}
	// block returns how many scheduled semi classes start at hm, and the seats they offer in total.
	block := func(hm string) (n, capacity int) {
		t.Helper()
		if err := a.Pool.QueryRow(ctx, `SELECT count(*), COALESCE(sum(capacity), 0) FROM class_sessions WHERE discipline_id = $1 AND starts_at = $2 AND status = 'scheduled'`,
			semi, at(hm)).Scan(&n, &capacity); err != nil {
			t.Fatal(err)
		}
		return
	}

	in := schedule.TemplateInput{DisciplineID: semi, Weekday: schedule.Weekday(day), StartTime: "10:00", Capacity: 3, Active: true}
	tpl, err := a.Schedule.CreateTemplate(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.Schedule.Generate(ctx, 7); err != nil {
		t.Fatal(err)
	}
	var sid int64
	if err := a.Pool.QueryRow(ctx, `SELECT id FROM class_sessions WHERE template_id = $1 AND starts_at = $2`, tpl.ID, at("10:00")).Scan(&sid); err != nil {
		t.Fatal(err)
	}
	// Two students already in (as the coach would add them).
	for _, email := range []string{"uno@correo.cl", "dos@correo.cl"} {
		if _, err := a.Pool.Exec(ctx, `INSERT INTO bookings (code, session_id, name, email, status, payment) VALUES ($1, $2, 'Alumno Prueba', $1, 'confirmed', 'staff')`, email, sid); err != nil {
			t.Fatal(err)
		}
	}

	// Coach moves the weekly class to 11:00: the 2 booked students keep 10:00, but no new seats there.
	in.StartTime = "11:00"
	if _, _, err := a.Schedule.UpdateTemplate(ctx, tpl.ID, in, 7); err != nil {
		t.Fatal(err)
	}
	if n, c := block("10:00"); n != 1 || c != 2 {
		t.Fatalf("10:00 debía quedar con sus 2 alumnos y sin cupos nuevos: %d clases, %d cupos", n, c)
	}
	if n, c := block("11:00"); n != 1 || c != 3 {
		t.Fatalf("11:00 debía ofrecerse con 3 cupos: %d clases, %d cupos", n, c)
	}

	// Back to 10:00: the class with the 2 students becomes the slot again; 3 seats in total, 1 free.
	in.StartTime = "10:00"
	if _, _, err := a.Schedule.UpdateTemplate(ctx, tpl.ID, in, 7); err != nil {
		t.Fatal(err)
	}
	if n, c := block("10:00"); n != 1 || c != 3 {
		t.Fatalf("10:00 debía ser una sola clase de 3 cupos: %d clases, %d cupos", n, c)
	}
	if n, _ := block("11:00"); n != 0 {
		t.Fatalf("11:00 vacía debía desaparecer: %d", n)
	}

	// A second class of the same modality in a busy block is refused.
	_, err = a.Schedule.CreateSession(ctx, schedule.SessionInput{DisciplineID: semi, Date: date, Start: "10:00", Capacity: 3})
	wantCode(t, err, "slot_taken")

	// Moving one class doesn't make the generator recreate the original time.
	if _, _, err := a.Schedule.UpdateSession(ctx, a.Pool, sid, schedule.SessionPatch{Start: ptr("12:00")}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Schedule.Generate(ctx, 7); err != nil {
		t.Fatal(err)
	}
	if n, _ := block("10:00"); n != 0 {
		t.Fatalf("la clase movida no debía repetirse a las 10:00: %d", n)
	}
	if n, c := block("12:00"); n != 1 || c != 3 {
		t.Fatalf("12:00 debía tener la clase movida: %d clases, %d cupos", n, c)
	}
}

func ptr[T any](v T) *T { return &v }
