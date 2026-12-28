package engine_test

import (
	"github.com/LedgerParity/ledger-parity-core/pkg/types"
	"testing"
)

// An internal G address paid through a muxed M address is neither a match nor proven absent.
func TestMuxedBaseAccountIsUnknownNotMissing(t *testing.T) {
	for _, side := range []string{"destination", "sender"} {
		for _, operationID := range []string{"1", ""} {
			p, o := pair()
			p.OperationID, p.ReferenceID = operationID, ""
			if side == "destination" {
				o.Destination, o.DestinationBase = "Mrecipient", p.Recipient
			} else {
				o.Account, o.AccountBase = "Msender", p.Sender
			}
			opt := options()
			opt.Coverage.Accounts = []string{"sender", "recipient"}
			r := run([]types.InternalPayment{p}, []types.OnChainPayment{o}, opt)
			if r.TotalDiscrepancies != 0 || r.TotalMatched != 0 || r.TotalUnknown != 2 {
				t.Fatalf("%s operation %q: %+v", side, operationID, r.Results)
			}
		}
	}
}

// A different muxed ID on the same base account is a different identity.
func TestDifferentMuxedIdentityStillMissing(t *testing.T) {
	p, o := pair()
	p.Recipient, p.OperationID, p.ReferenceID = "Mother", "", ""
	o.Destination, o.DestinationBase = "Mrecipient", "recipient"
	r := run([]types.InternalPayment{p}, []types.OnChainPayment{o}, options())
	if r.Results[0].Discrepancy != types.DiscrepancyMissingOnChain {
		t.Fatalf("%+v", r.Results)
	}
}
