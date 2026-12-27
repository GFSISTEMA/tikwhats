package channels

import (
	"testing"

	"go.mau.fi/whatsmeow/store"
)

func TestUpdateWhatsAppClientVersionIfNewer(t *testing.T) {
	current := store.WAVersionContainer{2, 3000, 1043045417}

	tests := []struct {
		name       string
		latest     store.WAVersionContainer
		wantUpdate bool
	}{
		{name: "newer revision", latest: store.WAVersionContainer{2, 3000, 1060831439}, wantUpdate: true},
		{name: "same revision", latest: current, wantUpdate: false},
		{name: "older revision", latest: store.WAVersionContainer{2, 3000, 1040000000}, wantUpdate: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var applied store.WAVersionContainer
			called := false
			updated := updateWhatsAppClientVersionIfNewer(current, test.latest, func(version store.WAVersionContainer) {
				called = true
				applied = version
			})

			if updated != test.wantUpdate {
				t.Fatalf("updated = %v, want %v", updated, test.wantUpdate)
			}
			if called != test.wantUpdate {
				t.Fatalf("setter called = %v, want %v", called, test.wantUpdate)
			}
			if updated && applied != test.latest {
				t.Fatalf("applied version = %v, want %v", applied, test.latest)
			}
		})
	}
}
