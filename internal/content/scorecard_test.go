package content

import (
	"strings"
	"testing"
)

// answersTotalling returns a full set of answers that add up to points.
func answersTotalling(points int) []int {
	answers := make([]int, QuestionCount())
	for i := range answers {
		answers[i] = min(points, maxPoints)
		points -= answers[i]
	}
	return answers
}

func TestScoreBands(t *testing.T) {
	for points, want := range map[int]string{
		0: "At risk", 9: "At risk", 10: "Drifting", 15: "Drifting", 16: "Healthy", 20: "Healthy",
	} {
		r := Score(answersTotalling(points))
		if r.Points != points || r.Max != 20 || r.Band.Name != want {
			t.Errorf("%d points: got %d/%d %s, want %s", points, r.Points, r.Max, r.Band.Name, want)
		}
	}
}

func TestScoreWeakestArea(t *testing.T) {
	cases := []struct {
		name    string
		answers []int
		want    string
	}{
		{"perfect", []int{2, 2, 2, 2, 2, 2, 2, 2, 2, 2}, ""},
		{"tie goes to the first", []int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0}, "Data and reporting"},
		// Direction scores fewer points but a higher share of them.
		{"by share, not points", []int{2, 2, 2, 1, 0, 1, 2, 2, 2, 1}, "Change and stability"},
		{"one-question area", []int{2, 2, 2, 2, 2, 2, 2, 2, 1, 0}, "Direction"},
	}
	for _, c := range cases {
		got := ""
		if w := Score(c.answers).Weakest; w != nil {
			got = w.Title
		}
		if got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

// TestHintsDontMentionScoring checks that hints talk about the answers on
// offer, since the page never shows points while people are answering.
func TestHintsDontMentionScoring(t *testing.T) {
	for _, a := range Areas {
		for _, q := range a.Questions {
			if strings.Contains(strings.ToLower(q.Hint), "score") {
				t.Errorf("%q: hint mentions scoring: %s", q.Text, q.Hint)
			}
		}
	}
}
