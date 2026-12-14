# H.5-Q2 corrective candidate

Prior independently reviewed checkpoint: 653ca297ee4342bfa0ad4f73d4ffae9370b847f6.
Review reported F1 unrelated protected computation restriction, F2 static
ALTAR availability regression, and F3 inherited acquisition expiry.

Q2.1 separates expression accumulation from publication history.
Q2.2 retains condition and recovery dependencies conservatively.
Q2.3 associates possible existing mutation destinations even when skipped.
Q2.4 carries control dependencies across invocation and CHOIR.
Q2.5 removes unconditional registration-time value stamping.
Q2.6 adds paired conditional, unrelated protected computation, and actual
loopback ALTAR registration/publication regression fixtures.

The fixtures use deterministically expired associated metadata, not
sleep-based expiry or actual provider acquisition. Independent review
must repeat live acquisition and the historical differential corpus.

Residual limitations: control continuation remains conservative after
conditions, loops, calls and recovery. Lexical destination analysis may
overmark. Consequence provenance, protected metadata-dependent
admission, lifetime restoration and skipped observations need further
adversarial review. No claim of comprehensive information flow security
or F1/F2 closure until qualification. F3 and size resource channels
remain Q3 obligations. Existing publication summary remains active.

Native gofmt, full unfiltered tests, vet, build, race on compatible host,
and independent review required. No authoritative adoption authorized.
