# Coding standards

Judgement calls a review checks, on top of what `scripts/check` enforces.

## Dashboard

- A new value on a card looks like the value lines already there: symbol in front, same font size, and at most a short note in brackets.
- An extra line beside the sums (a note, an amount that does not count) is left out when its value is zero or missing, without a placeholder text.
- Dashboard and Jahresabrechnung show the same amounts for the same apartment and period. A difference is fixed in the calculation, never explained in a help text.
- Help texts on the Dashboard name no Sonderkosten: what a viewer sees of them depends on a right.

## Tests

- A test that asserts something is absent from a page also asserts something that is there. An empty, locked or error page passes the absence alone.
