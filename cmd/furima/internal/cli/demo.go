package cli

// TODO(week 2), once ReserveListing works:
//
//	furima demo race <listing-id> --buyers 100
//	    100 goroutines call PlaceOrder at the same moment, each as its own
//	    buyer with its own key. Count the outcomes with a sync.WaitGroup and
//	    atomic counters, and print "won: 1, already sold: 99, errors: 0".
//
//	furima demo retry <listing-id>
//	    send PlaceOrder 5 times with one key: 1 order comes back 5 times.
