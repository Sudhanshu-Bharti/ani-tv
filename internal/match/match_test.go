package match

import (
	"testing"

	"ani-tv/internal/anicli"
)

func res(titles ...string) []anicli.Result {
	var rs []anicli.Result
	for i, t := range titles {
		rs = append(rs, anicli.Result{Index: i + 1, Title: t})
	}
	return rs
}

var frieren = res(
	"Frieren: Beyond Journey’s End",
	"Frieren: Beyond Journey’s End Season 2",
	"Sousou no Frieren 3rd Season",
	"Rascal Does Not Dream of a Dear Friend",
)

func TestExactEnglish(t *testing.T) {
	best, ok := Best([]string{"Frieren: Beyond Journey's End", "Sousou no Frieren"}, frieren)
	if best.Index != 1 || !ok {
		t.Fatalf("got %+v confident=%v", best, ok)
	}
}

func TestSeasonRespected(t *testing.T) {
	best, _ := Best([]string{"Frieren: Beyond Journey’s End Season 2", "Sousou no Frieren 2nd Season"}, frieren)
	if best.Index != 2 {
		t.Fatalf("got %+v", best)
	}
	best, _ = Best([]string{"Sousou no Frieren 3rd Season"}, frieren)
	if best.Index != 3 {
		t.Fatalf("got %+v", best)
	}
}

func TestPrefersExact(t *testing.T) {
	best, ok := Best([]string{"Monster"}, res("Monster Musume", "Monster", "Monster Strike"))
	if best.Title != "Monster" || !ok {
		t.Fatalf("got %+v confident=%v", best, ok)
	}
}

func TestNotConfident(t *testing.T) {
	_, ok := Best([]string{"Blue Lock"}, res("Blue Lock Episode Nagi", "Blue Lock vs U-20"))
	if ok {
		t.Fatal("should not be confident")
	}
}

func TestNumberInTitleIsNotSeason(t *testing.T) {
	best, ok := Best([]string{"Kaiju No. 8"}, res("Kaiju No. 8", "Kaiju No. 8 Season 2"))
	if best.Index != 1 || !ok {
		t.Fatalf("got %+v confident=%v", best, ok)
	}
}

func TestNoResults(t *testing.T) {
	best, ok := Best([]string{"x"}, nil)
	if best != (anicli.Result{}) || ok {
		t.Fatalf("got %+v %v", best, ok)
	}
}
