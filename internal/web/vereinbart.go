package web

import "github.com/larknafets/nebenkostenrechner/internal/store"

func inAbrechnung(kp store.Kostenposition) bool { return kp.Umlagefaehig }

// vereinbartZuerst returns list in two blocks: the positions with "In der
// Abrechnung" first, then those not agreed in the lease, each in the
// configured order. ab is the index of the first of the second block
// (len(list) if there is none): the pages put their divider there (#641).
func vereinbartZuerst[T any](list []T, vereinbart func(T) bool) (sortiert []T, ab int) {
	var ja, nein []T
	for _, x := range list {
		if vereinbart(x) {
			ja = append(ja, x)
		} else {
			nein = append(nein, x)
		}
	}
	return append(ja, nein...), len(ja)
}
