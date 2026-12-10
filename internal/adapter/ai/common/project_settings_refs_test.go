package common

import (
	"testing"

	"github.com/google/uuid"
)

func TestResolveMailProfileID(t *testing.T) {
	id := uuid.New()
	profiles := []MailProfileRef{{Id: id, Name: "smtp"}}

	got, err := ResolveMailProfileID("smtp", profiles)
	if err != nil || got == nil || *got != id {
		t.Fatalf("by name: got %v, %v", got, err)
	}

	other := uuid.New()
	got, err = ResolveMailProfileID(other.String(), nil)
	if err != nil || got == nil || *got != other {
		t.Fatalf("by uuid: got %v, %v", got, err)
	}

	got, err = ResolveMailProfileID("", profiles)
	if err != nil || got != nil {
		t.Fatalf("empty: got %v, %v", got, err)
	}

	if _, err = ResolveMailProfileID("missing", profiles); err == nil {
		t.Fatal("expected error for unknown profile")
	}
}

func TestResolvePMGroupIDs(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	groups := []PMGroupRef{{Id: a, Name: "a"}, {Id: b, Name: "b"}}

	got, err := ResolvePMGroupIDs([]string{"b", "a"}, groups)
	if err != nil || len(got) != 2 || got[0] != b || got[1] != a {
		t.Fatalf("got %v, %v", got, err)
	}

	got, err = ResolvePMGroupIDs(nil, groups)
	if err != nil || got == nil || len(got) != 0 {
		t.Fatalf("empty: got %#v, %v", got, err)
	}

	_, err = ResolvePMGroupIDs([]string{"zzz"}, groups)
	if err == nil || err.Error() != `pm group "zzz" not found` {
		t.Fatalf("unexpected error: %v", err)
	}
}
