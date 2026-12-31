package web

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// This file is the Zugriffs-Module (#316, ADR 0003): the one place that
// answers "may this role do that". Route gates, the navigation and the
// Dashboard ask it, none of them knows how a role is found (Sitzungen) or
// where the Berechtigungen are stored (Matrix).

// RolleVermieter is the role of the Vermieter (and of the demo session).
// Unlike the roles of store.Rollen it has no row in the Berechtigungen: the
// Vermieter may do everything and is never looked up.
const RolleVermieter store.Rolle = "vermieter"

// Sitzungen is the seam that turns a request into a role. Which cookie wins is
// decided by the adapter (production: auth over cookies; tests: a fixed role).
type Sitzungen interface {
	// Rolle returns the role of r, whether it is a demo session and whether
	// it carries a session (cookie) at all.
	Rolle(r *http.Request) (rolle store.Rolle, demo, hatSitzung bool)
}

// wohnungSitzungen is the optional part of Sitzungen that knows the Wohnung of
// a Mieter login (the test adapters with a fixed role have none).
type wohnungSitzungen interface {
	Wohnung(r *http.Request) int64
}

// Matrix is the seam that delivers the saved Berechtigungen (production: the
// store with the database of the request; tests: a map with an injectable
// error).
type Matrix interface {
	Lade(ctx context.Context) (store.Berechtigungen, error)
}

// storeMatrix is the production Matrix: the saved Berechtigungen of the
// database that withDB put into the context of the request.
type storeMatrix struct{}

func (storeMatrix) Lade(ctx context.Context) (store.Berechtigungen, error) {
	return store.GetBerechtigungen(dbFromContext(ctx))
}

// Zugang is built once when the server is built and answers every question
// about access. Logging in and out stays with auth.
type Zugang struct {
	sitzungen Sitzungen
	matrix    Matrix
	// login feeds the login entries of the navigation (which roles exist);
	// zero with the test adapters, then only the demo login exists.
	login auth
}

// NewZugang builds a Zugang from its two seams.
func NewZugang(s Sitzungen, m Matrix) *Zugang {
	return &Zugang{sitzungen: s, matrix: m}
}

// zugangFuer builds the production Zugang: sessions from the cookies of a,
// Berechtigungen from the store.
func zugangFuer(a auth) *Zugang {
	return &Zugang{sitzungen: a, matrix: storeMatrix{}, login: a}
}

// anspruchArt is what an Anspruch demands. The zero value is anspruchNurVermieter
// so that a forgotten value denies instead of opening a route.
type anspruchArt int

const (
	anspruchNurVermieter anspruchArt = iota
	anspruchBraucht
	anspruchOffen
	anspruchAnlegenOderVermieter
	anspruchAngemeldet
)

// Anspruch is what a route demands of the role: a Recht, the Vermieter, any
// login or nothing. Every one but Offen demands a session. "Nur Vermieter" is a
// value of its own, not a pseudo Recht: the Berechtigungen hold only what is
// configurable (ADR 0003).
type Anspruch struct {
	art   anspruchArt
	recht store.Recht
}

// NurVermieter demands the Vermieter role.
var NurVermieter = Anspruch{art: anspruchNurVermieter}

// Offen demands nothing, everybody passes.
var Offen = Anspruch{art: anspruchOffen}

// Angemeldet demands a login, whatever the role.
var Angemeldet = Anspruch{art: anspruchAngemeldet}

// AnlegenOderVermieter is the Anspruch of the routes that correct a reading
// (Teilstand, Ticket #130): it depends on the reading the request names. A
// Teilstand needs the Recht to create a reading (Braucht(RechtAblesungAnlegen)),
// a complete reading is for the Vermieter (NurVermieter). Gate resolves it per
// request (teilstandAnspruch); Erfuellt cannot, it has no request, and denies
// everybody but the Vermieter.
var AnlegenOderVermieter = Anspruch{art: anspruchAnlegenOderVermieter}

// Braucht demands the Recht r (the Vermieter always has it).
func Braucht(r store.Recht) Anspruch { return Anspruch{art: anspruchBraucht, recht: r} }

// matrixLauf loads the Berechtigungen at most once for one request.
type matrixLauf struct {
	once sync.Once
	m    Matrix
	ctx  context.Context
	b    store.Berechtigungen
	err  error
}

func (l *matrixLauf) get() (store.Berechtigungen, error) {
	l.once.Do(func() {
		l.b, l.err = l.m.Lade(l.ctx)
		if l.err != nil {
			log.Printf("berechtigungen: %v", l.err)
		}
	})
	return l.b, l.err
}

// Zugriff is the answer for one request: role and rights as flat facts the
// templates read directly ({{if .Vermieter}}). It has no error to handle:
// when the Berechtigungen cannot be loaded, every right of a non-Vermieter is
// false (fail closed) and Fehler names the cause for the callers that answer
// with an error page. The Berechtigungen are loaded at most once per request
// and only for a Mieter: the Vermieter may do everything, a visitor without
// login nothing. A Mieter Zugriff loads them while it is built (the Kann*
// fields ask Darf), Darf and Fehler then reuse that result.
type Zugriff struct {
	Rolle store.Rolle
	// Vermieter is true for the Vermieter role and the demo session.
	Vermieter bool
	// Demo is true during a demo session, HatSitzung when a session cookie is
	// valid.
	Demo       bool
	HatSitzung bool
	// Wohnung is the apartment ID of the Mieter login, 0 for the Gast and the
	// Vermieter.
	Wohnung int64
	// The rights that decide which pages and buttons the navigation and the
	// pages show (#311), computed once when the Zugriff is built (not on
	// demand). The Vermieter has all of them.
	KannAblesungenAnsehen bool
	KannAblesungAnlegen   bool
	KannFixkostenAnsehen  bool
	// Sonderkosten: the menu item needs ansehen, the "Neue Sonderkosten" button
	// (ticket #404) erfassen. Correcting, deleting and CSV stay with the Vermieter.
	KannSonderkostenAnsehen  bool
	KannSonderkostenErfassen bool
	KannStammdatenAnsehen    bool

	lade *matrixLauf
}

// Darf reports whether the Zugriff may use recht. wohnung is the apartment of
// the card or row the right is asked for: it decides between the cells
// "eigene" and "fremde Wohnung" of a Wohnungs-Recht (Wohnung 1, Wohnung 2,
// Miete, Einmalzahlung; the last two are never granted for a foreign one). For a Haus-Recht pass 0, the one checkbox of Angemeldet counts for
// every apartment. Without a login nothing is granted, whatever the cell
// "Nicht angemeldet" holds (#671). The
// Vermieter may do everything and triggers no query. The Vermieter flag is
// decided once, in bauen; Darf is the only place that turns it into a Recht,
// Erfuellt (NurVermieter) and Personenbezug read the flag for what is no
// Recht.
func (z Zugriff) Darf(recht store.Recht, wohnung int64) bool {
	if z.Vermieter {
		return true
	}
	if z.lade == nil {
		return false
	}
	b, err := z.lade.get()
	if err != nil {
		return false
	}
	return b.Erlaubt(z.zelle(recht, wohnung), recht)
}

// zelle is the cell of the matrix that applies to recht for the apartment
// wohnung: the relation to the subject decides, not the role alone.
func (z Zugriff) zelle(recht store.Recht, wohnung int64) store.Zelle {
	if store.IstWohnungsRecht(recht) && (wohnung == 0 || wohnung != z.Wohnung) {
		return store.ZelleFremde
	}
	return store.ZelleEigene
}

// Fehler returns why the Berechtigungen could not be loaded, nil otherwise
// (and always nil for the Vermieter).
func (z Zugriff) Fehler() error {
	if z.lade == nil {
		return nil
	}
	_, err := z.lade.get()
	return err
}

// Angemeldet reports whether the request belongs to a login.
func (z Zugriff) Angemeldet() bool { return z.Rolle != store.RolleNichtAngemeldet }

// Erfuellt reports whether the role meets a.
func (z Zugriff) Erfuellt(a Anspruch) bool {
	switch a.art {
	case anspruchOffen:
		return true
	case anspruchAngemeldet:
		return z.Angemeldet()
	case anspruchBraucht:
		return z.Darf(a.recht, 0)
	}
	return z.Vermieter
}

// Personenbezug reports whether names, addresses and bank details may be
// shown: only for the Vermieter (Issue #164).
func (z Zugriff) Personenbezug() bool { return z.Vermieter }

// Sichtbar reports whether the Zugriff may see e on the Dashboard: the
// Vermieter everything, the others what the right for e grants in the cell of
// their relation to e (an apartment is the own or a foreign one), nothing for
// an entity without a right. Whether e exists at all (the Wallboxen card) is
// up to the Dashboard.
func (z Zugriff) Sichtbar(e entitaet) bool {
	recht, ok := e.rechtFuer()
	if !ok {
		return z.Vermieter
	}
	return z.Darf(recht, e.ApartmentID)
}

// zugriffCacheKey carries a zugriffCache in the request context (set by
// requestWithDB, so by withDB).
type zugriffCacheKey struct{}

// zugriffCache keeps the Zugriff of one request, so the navigation, the gate
// and the Dashboard share one Matrix load.
type zugriffCache struct {
	mu      sync.Mutex
	von     *Zugang
	zugriff Zugriff
}

// Zugriff returns what the role of r may do.
func (z *Zugang) Zugriff(r *http.Request) Zugriff {
	c, ok := r.Context().Value(zugriffCacheKey{}).(*zugriffCache)
	if !ok {
		return z.bauen(r)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.von != z {
		c.zugriff, c.von = z.bauen(r), z
	}
	return c.zugriff
}

func (z *Zugang) bauen(r *http.Request) Zugriff {
	rolle, demo, hatSitzung := z.sitzungen.Rolle(r)
	zg := Zugriff{Rolle: rolle, Vermieter: rolle == RolleVermieter, Demo: demo, HatSitzung: hatSitzung}
	if w, ok := z.sitzungen.(wohnungSitzungen); ok {
		zg.Wohnung = w.Wohnung(r)
	}
	if zg.Rolle == store.RolleMieter {
		zg.lade = &matrixLauf{m: z.matrix, ctx: r.Context()}
	}
	zg.KannAblesungenAnsehen = zg.Darf(store.RechtAblesungenAnsehen, 0)
	zg.KannAblesungAnlegen = zg.Darf(store.RechtAblesungAnlegen, 0)
	zg.KannFixkostenAnsehen = zg.Darf(store.RechtFixkostenAnsehen, 0)
	zg.KannSonderkostenAnsehen = zg.Darf(store.RechtSonderkostenAnsehen, 0)
	zg.KannSonderkostenErfassen = zg.Darf(store.RechtSonderkostenErfassen, 0)
	zg.KannStammdatenAnsehen = zg.Darf(store.RechtStammdatenAnsehen, 0)
	return zg
}

// Rolle is the cookie adapter of Sitzungen. Demo wins over Vermieter over
// Mieter (resolveSession). Without a valid session nobody has a role, with or
// without a password (#671).
func (a auth) Rolle(r *http.Request) (rolle store.Rolle, demo, hatSitzung bool) {
	kind, _ := a.resolveSession(r)
	demo, hatSitzung = kind == sitzungDemo || kind == sitzungDemoMieter, kind != sitzungKeine
	switch kind {
	case sitzungDemoMieter, sitzungMieter:
		return store.RolleMieter, demo, hatSitzung
	case sitzungDemo, sitzungVermieter:
		return RolleVermieter, demo, hatSitzung
	}
	return store.RolleNichtAngemeldet, demo, hatSitzung
}

// Wohnung returns the apartment ID of the Mieter login of r, 0 for the Gast,
// the Vermieter and the Demo Vermieter:in.
func (a auth) Wohnung(r *http.Request) int64 {
	kind, n := a.resolveSession(r)
	if kind != sitzungMieter && kind != sitzungDemoMieter {
		return 0
	}
	return int64(n)
}

// Gate gates next behind a. A visitor who is not logged in is bounced to the
// login overlay before anything is looked up, so the answer does not tell
// whether the entry named by the request exists. A Mieter without a gets the
// page "Nur für den Vermieter" or "Nicht freigegeben". When the
// Berechtigungen cannot be loaded and a needs them, the answer is 500 (fail
// closed). Only for routes wrapped in withDB (the Berechtigungen come from its
// database).
//
// The bounce always lands on the Dashboard, never back on the gated URL
// itself: a fully gated GET page (e.g. /ablesungen/neu) would loop forever,
// since a query param alone never grants access. The wanted URL travels
// along as "next" and is where a successful login lands (see
// loginRedirectTarget). A gated POST (e.g. .../loeschen) is never itself worth
// landing on: it falls back to the page the form was submitted from, if any.
func (z *Zugang) Gate(a Anspruch, next http.HandlerFunc) http.HandlerFunc {
	if a.art == anspruchOffen {
		// Nothing to check, so no Berechtigungen are loaded either.
		return next
	}
	return func(w http.ResponseWriter, r *http.Request) {
		a := a // resolved per request, never written back to the shared value
		if !z.Zugriff(r).Angemeldet() {
			wantedPath := r.URL.Path
			if r.URL.RawQuery != "" {
				wantedPath += "?" + r.URL.RawQuery
			}
			if r.Method != http.MethodGet {
				wantedPath = refererPath(r)
			}
			redirectToLoginOverlay(w, r, wantedPath, "", "")
			return
		}
		komplett := false
		if a.art == anspruchAnlegenOderVermieter {
			// The id is looked up first: a missing reading answers 404 and an
			// invalid id 400 before any right is checked.
			resolved, ok := teilstandAnspruch(w, r, z.Zugriff(r))
			if !ok {
				return
			}
			a = resolved
			komplett = a.art == anspruchNurVermieter
		}
		zg := z.Zugriff(r)
		if zg.Erfuellt(a) {
			next(w, r)
			return
		}
		// The Teilstand of this form has been completed meanwhile: whoever
		// could complete it hears that, and keeps the values typed (#625).
		// Right first, and ParseForm reads no multipart upload, unlike
		// PostFormValue, which would spool one to disk before the refusal.
		if komplett && r.Method == http.MethodPost && zg.Erfuellt(Braucht(store.RechtAblesungAnlegen)) &&
			r.ParseForm() == nil && r.PostForm.Get("stand") != "" {
			http.Error(w, veraltetText, http.StatusBadRequest)
			return
		}
		if a.art == anspruchBraucht {
			if err := zg.Fehler(); err != nil {
				http.Error(w, fmt.Sprintf("berechtigungen: %v", err), http.StatusInternalServerError)
				return
			}
		}
		// Only a Mieter is left: the Vermieter meets every Anspruch.
		if a.art == anspruchBraucht {
			z.keineBerechtigungSeite(w, r, "Nicht freigegeben", "Die Vermieter:innen haben diese Seite für dich nicht freigegeben.")
		} else {
			z.keineBerechtigungSeite(w, r, "Nur für Vermieter:innen", "Diese Seite ist den Vermieter:innen vorbehalten. Als Mieter:in hast du hier keinen Zugriff.")
		}
	}
}
