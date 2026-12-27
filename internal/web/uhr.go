package web

import "time"

// uhr is the clock of the forms that preassign a date or month, so a test can
// set the day.
var uhr = time.Now
