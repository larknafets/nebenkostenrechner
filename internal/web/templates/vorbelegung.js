// The preassigned Abrechnungsmonat ("YYYY-MM") of a reading date
// ("YYYY-MM-DD"), "" for anything else: the same rule as store.VorbelegterMonat,
// vorbelegung_test.go runs both. fruehestens is the month of the last reading
// ("YYYY-MM", "" without one). Plain string arithmetic, so no time zone can
// shift the day.
function vorbelegterMonat(datum, fruehestens) {
  const t = /^(\d{4})-(\d{2})-(\d{2})$/.exec(datum || '');
  if (!t) return '';
  let jahr = +t[1], monat = +t[2];
  if (+t[3] <= 10 && --monat === 0) { monat = 12; jahr--; }
  const wert = String(jahr).padStart(4, '0') + '-' + String(monat).padStart(2, '0');
  return wert < fruehestens ? fruehestens : wert;
}
