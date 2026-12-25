package web

import (
	"sync"
	"time"
)

const (
	maxLoginFehler    = 10
	loginFensterDauer = time.Minute
	demoResetAbstand  = 10 * time.Second
)

// loginLimit throttles password guessing and the demo reset. The app is only
// reached through Home Assistant Ingress, so all requests share one source
// address and the limit is global, not per client.
//
// shortcut: in-memory, resets on restart. While locked, the real Vermieter is
// locked out too (at most loginFensterDauer); upgrade to per-client limits if
// the app is ever exposed directly.
type loginLimit struct {
	mu          sync.Mutex
	now         func() time.Time
	fenster     time.Time // start of the current failure window
	fehler      int
	demoMu      sync.Mutex // serializes demoReset; guards letzterDemo
	letzterDemo time.Time
}

func newLoginLimit(now func() time.Time) *loginLimit {
	return &loginLimit{now: now}
}

// versuch counts one password login attempt before its password is checked,
// so concurrent requests cannot slip past the limit. It reports whether the
// attempt is refused (locked) and, if so, how long until the window passes.
// A refused attempt is not counted. Otherwise the returned func takes back
// exactly this one attempt; call it only after the password was correct. It
// never resets the counter and never touches other attempts.
func (l *loginLimit) versuch() (gesperrt bool, rest time.Duration, zurueck func()) {
	if l == nil {
		return false, 0, func() {}
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if l.fehler == 0 || !now.Before(l.fenster.Add(loginFensterDauer)) {
		l.fenster, l.fehler = now, 0
	}
	if l.fehler >= maxLoginFehler {
		return true, l.fenster.Add(loginFensterDauer).Sub(now), func() {}
	}
	l.fehler++
	fenster := l.fenster
	return false, 0, func() {
		l.mu.Lock()
		defer l.mu.Unlock()
		// Only within the same window; an expired one already forgot it.
		if l.fenster.Equal(fenster) && l.fehler > 0 {
			l.fehler--
		}
	}
}

// demoReset runs reset unless one succeeded less than demoResetAbstand ago.
// Check, reset and recording happen under demoMu, so a concurrent demo login
// waits for the reset instead of getting a session on half-reset data. Only
// a successful reset starts the cooldown.
func (l *loginLimit) demoReset(reset func() error) error {
	if l == nil {
		return reset()
	}
	l.demoMu.Lock()
	defer l.demoMu.Unlock()
	now := l.now()
	if !l.letzterDemo.IsZero() && now.Sub(l.letzterDemo) < demoResetAbstand {
		return nil
	}
	if err := reset(); err != nil {
		return err
	}
	l.letzterDemo = now
	return nil
}
