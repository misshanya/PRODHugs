package telegram

import (
	"go-service-template/internal/models"
	"slices"
	"testing"
)

func TestNewYearHug(t *testing.T) {
	const kind = models.HugTypeNewYear
	if !models.ValidHugType(kind) || models.IsHugTypeUnlocked(0, models.HugTypeSoul) {
		t.Fatal("unexpected hug access")
	}
	for _, tier := range models.IntimacyTiers {
		info := models.ComputeIntimacyInfo(tier.MinScore)
		if !models.IsHugTypeUnlocked(tier.MinScore, kind) || !slices.Contains(info.AvailableHugTypes, kind) || info.AvailableHugTypes[0] != models.HugTypeStandard {
			t.Fatalf("invalid types at level %d", tier.Level)
		}
	}
	if got := invitationText("A&B", kind, nil); got != "🎄 <b>A&amp;B</b> хочет обнять тебя по-новогоднему!" {
		t.Fatal(got)
	}
	if hugTypeCompletedNoun(kind) != "новогодние обнимашки" {
		t.Fatal("missing completion text")
	}
}
