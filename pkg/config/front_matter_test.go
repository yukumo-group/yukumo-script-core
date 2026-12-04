package config

import (
	"testing"

	"github.com/yukumo-group/phontx/pkg/aqdata"
	"github.com/yukumo-group/phontx/pkg/tone"
	"github.com/yukumo-group/yukumo-script-core/pkg/character"
)

// TestFrontMatter tests functions related to front matter
func TestFrontMatter(t *testing.T) {
	t.Parallel()
	resultTone := tone.NewData().SetAq1Preset(
		aqdata.Aq1F1,
	).SetAq10Preset(
		aqdata.Aq10F1,
	).SetAq2Preset(
		aqdata.Aq2AqF1c,
	)
	characterName := "114514"
	newCharacter := character.NewCharacter(
		nil,
		resultTone,
	)
	newFrontMatter := NewFrontMatter()
	err := newFrontMatter.AddCharacter(
		characterName,
		newCharacter,
	)
	if err != nil {
		t.Fatal(err)
	}
	characterFetched, err := newFrontMatter.GetCharacter(
		characterName,
	)
	if err != nil {
		t.Fatal(err)
	}
	charactersSame := newCharacter.Equals(
		characterFetched,
	)
	if !charactersSame {
		t.Fatal(
			"expected two characters to be the same",
		)
	}
}
