// The browser's copy of parseZahlDE (zahl.go): NaN for what is no number.
// zahl_test.go runs it against the same cases.
function leseZahl(s, punktDezimal) {
  s = s.trim();
  if (s.includes(',')) {
    if (!/^-?(\d*|[1-9]\d{0,2}(\.\d{3})+),\d*$/.test(s)) return NaN;
    s = s.replace(/\./g, '').replace(',', '.');
  } else if (/^-?[1-9]\d{0,2}(\.\d{3})+$/.test(s) && (!punktDezimal || s.split('.').length > 2)) {
    s = s.replace(/\./g, '');
  } else if (!/^-?\d*\.?\d*$/.test(s) || (!punktDezimal && /^-?(\d{4,}|0\d+)\.\d{3}$/.test(s))) {
    return NaN;
  }
  return /\d/.test(s) && isFinite(s) ? Number(s) : NaN;
}
