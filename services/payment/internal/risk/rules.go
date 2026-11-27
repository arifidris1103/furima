package risk

// Rule is one fraud rule: a pure function from signals to points, so it can
// be tested without a database. Points returns 0 when the rule doesn't fire.
type Rule struct {
	Name   string
	At     []Checkpoint
	Points func(Signals) int
}

// Rules is the rule set from the design.
var Rules = []Rule{
	{Name: "card_testing", At: []Checkpoint{AtCharge}, Points: cardTesting},
	{Name: "velocity", At: []Checkpoint{AtCharge}, Points: velocity},
	{Name: "new_account_big_spend", At: []Checkpoint{AtCharge}, Points: newAccountBigSpend},
	{Name: "repeat_pair", At: []Checkpoint{AtPayout}, Points: repeatPair},
	{Name: "price_outlier", At: []Checkpoint{AtCharge, AtPayout}, Points: priceOutlier},
}

// cardTesting: 3 or more failed payments by this buyer in the last 10
// minutes is worth 80 points.
func cardTesting(s Signals) int {
	// TODO(week 6)
	return 0
}

// velocity: 5 or more purchases by this buyer in the last hour is worth 30.
func velocity(s Signals) int {
	// TODO(week 6)
	return 0
}

// newAccountBigSpend: an account younger than 24 hours spending ¥30,000 or
// more is worth 40.
func newAccountBigSpend(s Signals) int {
	// TODO(week 6)
	return 0
}

// repeatPair: this buyer and seller completing 3 or more orders in 7 days
// is worth 50.
func repeatPair(s Signals) int {
	// TODO(week 6)
	return 0
}

// priceOutlier: a price more than 5 times the category's median is worth
// 25. Skip it when the median is unknown (0).
func priceOutlier(s Signals) int {
	// TODO(week 6)
	return 0
}
