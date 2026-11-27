// Package ledger builds Furima's double-entry ledger transactions. Every
// transaction's entries sum to zero, so money is only ever moved, never
// created or lost. Amounts are whole yen.
package ledger

// Accounts used by Furima. A seller's account is SellerAccount(id).
const (
	PSPClearing = "psp_clearing" // money the PSP collected from buyers
	Escrow      = "escrow"       // held until the buyer confirms receipt
	Fees        = "fees"         // Furima's commission
)

// FeePercent is Furima's commission on each sale.
const FeePercent = 10

// Entry is one line of a ledger transaction. A positive amount flows into
// the account, a negative one flows out.
type Entry struct {
	Account   string
	AmountJPY int64
}

// SellerAccount returns the ledger account that holds a seller's earnings.
func SellerAccount(sellerID string) string {
	return "seller:" + sellerID
}

// Charge returns the entries for a successful charge: the amount moves from
// PSPClearing into Escrow.
//
// TODO(week 4): two entries, -amount and +amount.
func Charge(amountJPY int64) []Entry {
	return nil
}

// Payout returns the entries that release escrow when the buyer confirms
// receipt. For ¥3,000: escrow -3,000, seller +2,700, fees +300.
//
// TODO(week 4): the fee is amount * FeePercent / 100, which rounds down.
// Give the seller amount - fee rather than computing their share separately,
// so the entries always sum to exactly zero.
func Payout(sellerID string, amountJPY int64) []Entry {
	return nil
}

// Balanced reports whether entries sum to zero. Call it before writing a
// transaction, and in tests.
//
// TODO(week 4): sum the amounts.
func Balanced(entries []Entry) bool {
	return false
}
