// Shows the Abschlag, Miete and Einmalzahlung fields of an apartment with
// Mietverhältnisse for the months that have them and lets the prefill follow
// the month ("YYYY-MM"). data-zeiten lists those months, the first match counts.
// fixkosten_mietfelder_test.go runs it.
function fixkostenMietfelder(monat, fieldsets) {
  fieldsets.forEach(function (fs) {
    var z = JSON.parse(fs.dataset.zeiten).find(function (z) { return monat >= z.von && (!z.bis || monat <= z.bis); });
    fs.hidden = !z;
    fs.querySelectorAll("input").forEach(function (i) {
      i.disabled = !z;
      // Only an untouched field follows, what was typed stays.
      if (z && z.werte && i.value === i.dataset.vor) i.value = i.dataset.vor = z.werte[i.dataset.feld] || "";
    });
  });
}
