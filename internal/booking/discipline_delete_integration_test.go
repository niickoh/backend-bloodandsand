package booking_test

import (
	"context"
	"fmt"
	"time"
	"testing"
)

// Deleting a discipline clears its timetable; with history it is archived; with students coming, it waits.
func TestDeleteDiscipline(t *testing.T) {
	a := newApp(t)
	ctx := context.Background()
	newDisc := func(slug string) int64 {
		t.Helper()
		var id int64
		if err := a.Pool.QueryRow(ctx, `INSERT INTO disciplines (slug, name, tagline, short, description, duration_min, price, image, uses_credit, sort)
			VALUES ($1, $1, '', '', '', 60, 10000, 'box', TRUE, 99) RETURNING id`, fmt.Sprintf("%s-%d", slug, time.Now().UnixNano())).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	session := func(disc int64, in string, booked bool) {
		t.Helper()
		var sid int64
		if err := a.Pool.QueryRow(ctx, `INSERT INTO class_sessions (discipline_id, starts_at, ends_at, capacity)
			VALUES ($1, now() + $2::interval, now() + $2::interval + interval '1 hour', 3) RETURNING id`, disc, in).Scan(&sid); err != nil {
			t.Fatal(err)
		}
		if booked {
			if _, err := a.Pool.Exec(ctx, `INSERT INTO bookings (code, session_id, name, email, status, payment) VALUES ($1, $2, 'Ana Pérez', 'ana@correo.cl', 'confirmed', 'staff')`, fmt.Sprintf("c%d-%d", sid, time.Now().UnixNano()), sid); err != nil {
				t.Fatal(err)
			}
		}
	}
	listed := func(id int64) bool {
		list, err := a.Catalog.Disciplines(ctx, false)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range list {
			if d.ID == id {
				return true
			}
		}
		return false
	}

	// Students booked ahead: refuse until those classes are cancelled.
	busy := newDisc("ocupada")
	session(busy, "3 days", true)
	_, err := a.Catalog.DeleteDiscipline(ctx, busy)
	wantCode(t, err, "in_use")

	// Past class with a booking + weekly template + empty future class: archived, timetable gone.
	old := newDisc("antigua")
	session(old, "-3 days", true)
	session(old, "3 days", false)
	if _, err := a.Pool.Exec(ctx, `INSERT INTO class_templates (discipline_id, weekday, start_time, capacity) VALUES ($1, 1, '10:00', 3)`, old); err != nil {
		t.Fatal(err)
	}
	archived, err := a.Catalog.DeleteDiscipline(ctx, old)
	if err != nil || !archived {
		t.Fatalf("debía archivarse: archived=%v err=%v", archived, err)
	}
	var left int
	if err := a.Pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM class_templates WHERE discipline_id = $1) + (SELECT count(*) FROM class_sessions WHERE discipline_id = $1 AND starts_at > now())`, old).Scan(&left); err != nil || left != 0 {
		t.Fatalf("debía quedar sin horario ni clases futuras: %d %v", left, err)
	}
	if listed(old) {
		t.Fatal("la disciplina archivada no debía listarse")
	}

	// Nothing attached: really deleted.
	clean := newDisc("limpia")
	if archived, err := a.Catalog.DeleteDiscipline(ctx, clean); err != nil || archived {
		t.Fatalf("debía borrarse: archived=%v err=%v", archived, err)
	}
}
