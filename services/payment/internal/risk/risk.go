// Package risk scores payments for fraud at two checkpoints: before the
// charge (check 1, inside CreatePayment) and before the payout (check 2,
// when order.completed arrives).
//
// Each rule that fires adds points, and the total decides what happens.
// Every outcome reuses a path payment-svc already has, so no other service
// needs fraud code.
package risk

import (
	"context"
	"errors"
	"time"
)

// Checkpoint says where a check runs.
type Checkpoint string

// The two checkpoints.
const (
	AtCharge Checkpoint = "charge"
	AtPayout Checkpoint = "payout"
)

// Decision is what payment-svc does with a score.
type Decision string

// The three decisions.
const (
	Allow  Decision = "allow"
	Review Decision = "review" // the charge goes ahead, the payout is held
	Block  Decision = "block"  // no charge: FAILED with reason "risk_blocked"
)

// Score thresholds: under ReviewAt allows, from BlockAt blocks.
const (
	ReviewAt = 50
	BlockAt  = 80
)

// RulesVersion is saved with every assessment, so an old decision can still
// be explained after the rules change. Bump it whenever a rule changes.
const RulesVersion = "v1"

// Budget is how long one check may take. If a check errors or runs out of
// time, payments under FailOpenBelowJPY are allowed and larger ones go to
// review, so fraud checks can never break checkout.
const (
	Budget           = 30 * time.Millisecond
	FailOpenBelowJPY = 10_000
)

// Signals is everything the rules look at. payment-svc fills it from
// Postgres counts and the CreatePayment request before scoring.
type Signals struct {
	Checkpoint            Checkpoint
	AmountJPY             int64
	BuyerAccountAge       time.Duration
	FailedPaymentsLast10m int   // the buyer's failed payments in the last 10 minutes
	PurchasesLastHour     int   // the buyer's purchases in the last hour
	PairOrdersLast7Days   int   // completed orders between this buyer and seller in 7 days
	CategoryMedianJPY     int64 // median recent price in the listing's category, 0 if unknown
	FlaggedAtCharge       bool  // check 1 said "review"
}

// Assessment is the result of one check. It is saved to risk_assessments.
type Assessment struct {
	Score    int
	Decision Decision
	RuleHits []string
}

// Scorer turns signals into an assessment. Engine implements it with the
// rules in rules.go; a trained model could replace it later without
// touching payment logic.
type Scorer interface {
	Score(ctx context.Context, s Signals) (Assessment, error)
}

// Engine is the rule-based Scorer.
type Engine struct{}

var errNotImplemented = errors.New("not implemented yet")

// Score adds up the points of every rule that fires at s.Checkpoint and
// decides.
//
// TODO(week 6): loop over Rules, skip rules for the other checkpoint, sum
// the points of those that fire and record their names in RuleHits. Then
// pick the Decision: at AtCharge, BlockAt or more blocks and ReviewAt or
// more reviews. At AtPayout there's no block: ReviewAt or more, or
// FlaggedAtCharge, means Review (hold the payout).
func (Engine) Score(ctx context.Context, s Signals) (Assessment, error) {
	return Assessment{}, errNotImplemented
}
