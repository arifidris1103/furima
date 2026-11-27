package cli

// TODO(week 6):
//
//	furima admin payouts [--addr localhost:9093]
//	    list held payouts with their scores and rule hits, then approve or
//	    reject one (ListHeldPayouts and ReviewPayout). These RPCs aren't
//	    routed by Envoy, so this command connects to payment-svc directly
//	    and needs the admin token.
