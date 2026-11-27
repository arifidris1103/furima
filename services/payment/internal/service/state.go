package service

// State is a payment's place in its lifecycle, stored as text in
// payments.state.
type State string

// The payment states. FAILED, REFUNDED and PAID_OUT are final.
const (
	StatePending    State = "PENDING"
	StateSucceeded  State = "SUCCEEDED"
	StateFailed     State = "FAILED"
	StateCancelled  State = "CANCELLED"
	StateRefunded   State = "REFUNDED"
	StatePayoutHeld State = "PAYOUT_HELD"
	StatePaidOut    State = "PAID_OUT"
)

// transitions lists every move the payment state machine allows. Each one
// is a single conditional UPDATE ... WHERE state = <from> in the database.
var transitions = map[State][]State{
	StatePending:    {StateSucceeded, StateFailed, StateCancelled},
	StateCancelled:  {StateRefunded}, // the charge succeeded after we cancelled
	StateSucceeded:  {StatePaidOut, StatePayoutHeld},
	StatePayoutHeld: {StatePaidOut, StateRefunded},
}

// CanMove reports whether a payment may go from one state to another.
func CanMove(from, to State) bool {
	for _, next := range transitions[from] {
		if next == to {
			return true
		}
	}
	return false
}
