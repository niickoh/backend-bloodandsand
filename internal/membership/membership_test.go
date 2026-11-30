package membership

import (
	"testing"
	"time"
)

func TestHasCreditOnlyForItsModality(t *testing.T) {
	semi, left := int64(2), 3
	m := &Membership{Status: "active", EndsAt: time.Now().Add(time.Hour), CreditsLeft: &left, DisciplineID: &semi}
	if !m.HasCredit(semi, time.Now()) || m.HasCredit(1, time.Now()) {
		t.Fatal("el plan debe servir solo para su modalidad")
	}
	m.DisciplineID = nil
	if !m.HasCredit(1, time.Now()) {
		t.Fatal("un plan sin modalidad sirve para cualquier clase")
	}
}
