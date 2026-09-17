package subnet

import (
	"context"
	"net/netip"
)

type ctxKey int

const (
	ctxKeyAddr ctxKey = iota
)

// WithAddr returns a copy of ctx carrying addr, which [AddrFrom] retrieves.
func WithAddr(ctx context.Context, addr netip.Addr) context.Context {
	return context.WithValue(ctx, ctxKeyAddr, addr)
}

// AddrFrom returns the client address carried by ctx and reports whether one is
// present.
func AddrFrom(ctx context.Context) (netip.Addr, bool) {
	addr, ok := ctx.Value(ctxKeyAddr).(netip.Addr)
	return addr, ok
}
