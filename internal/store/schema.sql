CREATE TABLE IF NOT EXISTS apartments (
    id                 INTEGER PRIMARY KEY,
    name               TEXT NOT NULL,
    qm                 REAL NOT NULL,
    flurstueck_groesse REAL NOT NULL DEFAULT 0,
    mieter_name        TEXT NOT NULL DEFAULT '',
    mieter_anschrift   TEXT NOT NULL DEFAULT '',
    status             TEXT NOT NULL DEFAULT 'vermietet',
    mieter_seit        TEXT NOT NULL DEFAULT '' -- read only by the migration to mietverhaeltnisse
);

-- One tenancy per row (#647). einzug is its first Abrechnungsmonat
-- (YYYY-MM-01), auszug its last one, '' = no end.
CREATE TABLE IF NOT EXISTS mietverhaeltnisse (
    id           INTEGER PRIMARY KEY,
    apartment_id INTEGER NOT NULL REFERENCES apartments(id),
    name         TEXT NOT NULL DEFAULT '',
    anschrift    TEXT NOT NULL DEFAULT '',
    einzug       TEXT NOT NULL,
    auszug       TEXT NOT NULL DEFAULT '',
    du           INTEGER NOT NULL DEFAULT 0,
    vornamen     TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS meters (
    id           INTEGER PRIMARY KEY,
    key          TEXT NOT NULL UNIQUE,
    type         TEXT NOT NULL,
    unit         TEXT NOT NULL,
    apartment_id INTEGER REFERENCES apartments(id),
    label        TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS periods (
    id                         INTEGER PRIMARY KEY,
    reading_date               TEXT NOT NULL,
    monat                      TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS meter_readings (
    id           INTEGER PRIMARY KEY,
    period_id    INTEGER NOT NULL REFERENCES periods(id),
    meter_id     INTEGER NOT NULL REFERENCES meters(id),
    zaehlerstand REAL NOT NULL,
    UNIQUE(period_id, meter_id)
);

CREATE TABLE IF NOT EXISTS kostenpositionen (
    id           INTEGER PRIMARY KEY,
    key          TEXT NOT NULL UNIQUE,
    label        TEXT NOT NULL,
    umlagefaehig INTEGER NOT NULL DEFAULT 1,
    steuer       TEXT NOT NULL DEFAULT 'wohnflaeche' CHECK (steuer IN ('wohnflaeche', 'abrechnung', 'nicht_abziehbar')),
    sort         INTEGER NOT NULL DEFAULT 0
);

-- haus is a single-row table (id is always 1) for house-wide Stammdaten
-- that belong to neither apartment nor Kostenposition.
CREATE TABLE IF NOT EXISTS haus (
    id                     INTEGER PRIMARY KEY CHECK (id = 1),
    strom_weiterberechnen  INTEGER NOT NULL DEFAULT 1,
    heizung_waerme_gewichtung REAL NOT NULL DEFAULT 0.7,
    vermieter_name         TEXT NOT NULL DEFAULT '',
    vermieter_anschrift    TEXT NOT NULL DEFAULT '',
    objekt_anschrift       TEXT NOT NULL DEFAULT '',
    iban                   TEXT NOT NULL DEFAULT '',
    kontoinhaber           TEXT NOT NULL DEFAULT '',
    telefon                TEXT NOT NULL DEFAULT '',
    email                  TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS fixkosten_eingaben (
    id                  INTEGER PRIMARY KEY,
    monat               TEXT NOT NULL,
    strompreis          REAL,
    frischwasser_preis  REAL,
    abwasser_preis      REAL,
    einspeisung_preis   REAL,
    wallbox_zuordnung   TEXT NOT NULL DEFAULT 'je_wohnung' CHECK (wallbox_zuordnung IN ('wohnung1', 'je_wohnung', 'getrennt')),
    pv_gutschrift_w1    INTEGER NOT NULL DEFAULT 0,
    pv_reihenfolge      TEXT NOT NULL DEFAULT 'wallboxen|waermepumpe|wohnung2' CHECK (pv_reihenfolge IN (
        'wallboxen|waermepumpe|wohnung2', 'wallboxen|wohnung2|waermepumpe', 'waermepumpe|wallboxen|wohnung2',
        'waermepumpe|wohnung2|wallboxen', 'wohnung2|wallboxen|waermepumpe', 'wohnung2|waermepumpe|wallboxen')),
    pv_wallbox_zuerst   TEXT NOT NULL DEFAULT 'wallbox1' CHECK (pv_wallbox_zuerst IN ('wallbox1', 'wallbox2'))
);

CREATE TABLE IF NOT EXISTS fixkosten_werte (
    id                    INTEGER PRIMARY KEY,
    fixkosten_eingabe_id  INTEGER NOT NULL REFERENCES fixkosten_eingaben(id),
    kostenposition_id     INTEGER NOT NULL REFERENCES kostenpositionen(id),
    wert                  REAL NOT NULL,
    logik                 TEXT NOT NULL DEFAULT '',
    typ                   TEXT NOT NULL DEFAULT '',
    UNIQUE(fixkosten_eingabe_id, kostenposition_id)
);

CREATE TABLE IF NOT EXISTS fixkosten_personen (
    id                    INTEGER PRIMARY KEY,
    fixkosten_eingabe_id  INTEGER NOT NULL REFERENCES fixkosten_eingaben(id),
    apartment_id          INTEGER NOT NULL REFERENCES apartments(id),
    personen              REAL NOT NULL,
    UNIQUE(fixkosten_eingabe_id, apartment_id)
);

CREATE TABLE IF NOT EXISTS nebenkosten_abschlaege (
    id                    INTEGER PRIMARY KEY,
    fixkosten_eingabe_id  INTEGER NOT NULL REFERENCES fixkosten_eingaben(id),
    apartment_id          INTEGER NOT NULL REFERENCES apartments(id),
    wert                  REAL NOT NULL,
    UNIQUE(fixkosten_eingabe_id, apartment_id)
);

-- Monthly rent per apartment, recorded on the Fixkosteneingabe like the
-- Abschlag. Income information only, it goes into no calculation.
CREATE TABLE IF NOT EXISTS mieten (
    id                    INTEGER PRIMARY KEY,
    fixkosten_eingabe_id  INTEGER NOT NULL REFERENCES fixkosten_eingaben(id),
    apartment_id          INTEGER NOT NULL REFERENCES apartments(id),
    wert                  REAL NOT NULL,
    UNIQUE(fixkosten_eingabe_id, apartment_id)
);

-- One-off payment per apartment, recorded on the Fixkosteneingabe (#557).
-- Positive is a payment of the Mieter:in, negative a payout. No row means 0,
-- a row never holds 0. Whether it counts depends on the Wohnungsstatus, see
-- WirksameEinmalzahlung.
CREATE TABLE IF NOT EXISTS einmalzahlungen (
    id                    INTEGER PRIMARY KEY,
    fixkosten_eingabe_id  INTEGER NOT NULL REFERENCES fixkosten_eingaben(id),
    apartment_id          INTEGER NOT NULL REFERENCES apartments(id),
    wert                  REAL NOT NULL,
    UNIQUE(fixkosten_eingabe_id, apartment_id)
);

-- Berechtigungen (ADR 0009): which rights the logged-in Mieter:innen have.
-- Only rows with rolle "angemeldet_eigene" are read, rows of older versions
-- ("mieter", "nicht_angemeldet", "angemeldet_fremde") stay. Only rows the
-- Vermieter saved exist, a missing row means the default of the right (see
-- Rechte in berechtigungen.go).
CREATE TABLE IF NOT EXISTS berechtigungen (
    recht   TEXT NOT NULL,
    rolle   TEXT NOT NULL,
    erlaubt INTEGER NOT NULL CHECK (erlaubt IN (0, 1)),
    PRIMARY KEY (recht, rolle)
);

-- Sonderkosten: invoices outside the Kostenpositionen. monat is the
-- Abrechnungsmonat (YYYY-MM-01), logik only set for Objekt haus + umlegbar.
CREATE TABLE IF NOT EXISTS sonderkosten (
    id              INTEGER PRIMARY KEY,
    monat           TEXT NOT NULL,
    betreff         TEXT NOT NULL,
    beschreibung    TEXT NOT NULL DEFAULT '',
    art             TEXT NOT NULL,
    firma           TEXT NOT NULL,
    rechnungsnummer TEXT NOT NULL DEFAULT '',
    rechnungsdatum  TEXT NOT NULL DEFAULT '',
    bezahlt_am      TEXT NOT NULL DEFAULT '',
    steuer          TEXT NOT NULL DEFAULT 'nicht_abziehbar',
    betrag          REAL NOT NULL CHECK (betrag > 0),
    objekt          TEXT NOT NULL CHECK (objekt IN ('haus', 'wohnung1', 'wohnung2')),
    umlegbar        INTEGER NOT NULL CHECK (umlegbar IN (0, 1)),
    logik           TEXT NOT NULL DEFAULT '',
    in_fixkosten    INTEGER NOT NULL DEFAULT 0 CHECK (in_fixkosten IN (0, 1))
);
