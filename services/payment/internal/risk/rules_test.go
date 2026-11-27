package risk

import "testing"

// TestRules checks each rule against the design's table. Rules are pure
// functions, so no database is needed. Add a firing case and a quiet case
// for every rule, then delete the Skip.
func TestRules(t *testing.T) {
	t.Skip("TODO(week 6): implement the rules, finish the cases, then delete this line")

	cases := []struct {
		name string
		rule func(Signals) int
		in   Signals
		want int
	}{
		{"card testing fires at 3 failures", cardTesting, Signals{FailedPaymentsLast10m: 3}, 80},
		{"card testing is quiet at 2 failures", cardTesting, Signals{FailedPaymentsLast10m: 2}, 0},
		// TODO(week 6): velocity, new account big spend, repeat pair, price outlier.
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.rule(tc.in); got != tc.want {
				t.Errorf("got %d points, want %d", got, tc.want)
			}
		})
	}
}
