package panel

import (
	"errors"
	"testing"
)

func TestSealedSponsorsAreEmpty(t *testing.T) {
	got, err := (&PanelService{}).GetSponsors()
	if err != nil {
		t.Fatalf("GetSponsors returned error: %v", err)
	}
	if len(got.Sponsors) != 0 {
		t.Fatalf("GetSponsors returned %d sponsors, want 0 on sealed build", len(got.Sponsors))
	}
}

func TestSealedSponsorLogosAreRejected(t *testing.T) {
	_, _, err := (&PanelService{}).GetSponsorLogo("acme.png")
	if !errors.Is(err, ErrSponsorLogoUnknown) {
		t.Fatalf("GetSponsorLogo err = %v, want ErrSponsorLogoUnknown", err)
	}
}
