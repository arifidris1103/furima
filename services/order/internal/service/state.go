package service

// State is an order's place in checkout, stored as text in orders.state.
type State string

// The order states. CANCELLED and COMPLETED are final.
const (
	StateCreated        State = "CREATED"
	StatePendingPayment State = "PENDING_PAYMENT"
	StatePaid           State = "PAID"
	StateShipped        State = "SHIPPED"
	StateCompleted      State = "COMPLETED"
	StateCancelled      State = "CANCELLED"
)

// transitions lists every move the order state machine allows. In the
// database each move is one conditional UPDATE ... WHERE state = <from>, so
// this table documents the rules and lets the service reject an impossible
// move before it touches the database.
var transitions = map[State][]State{
	StateCreated:        {StatePendingPayment, StateCancelled},
	StatePendingPayment: {StatePaid, StateCancelled},
	StatePaid:           {StateShipped},
	StateShipped:        {StateCompleted},
}

// CanMove reports whether an order may go from one state to another.
func CanMove(from, to State) bool {
	for _, next := range transitions[from] {
		if next == to {
			return true
		}
	}
	return false
}
