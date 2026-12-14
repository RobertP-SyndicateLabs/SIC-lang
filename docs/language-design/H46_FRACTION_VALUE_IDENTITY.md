# H.4d.3c.1 Retained fractional value identity

The internal sicValue representation now retains normalized sicFraction
payloads under a distinct appended value kind. The pointer refers to
an immutable copy of the fraction descriptor; arithmetic never mutates
the underlying INTEGER components.

Exact rendering and normalized identity comparison are available
internally. A whole fraction does not become INTEGER automatically.
Existing accessors do not coerce fractions into TEXT, INTEGER, FLOAT
or BOOLEAN.

This is an internal representation checkpoint, not public grammar or
execution admission. No manuscript path constructs this domain yet.
Structured JSON, protected fixed-cost admission and existing typed
WORK contracts are not expanded by this change. Future integration
must explicitly admit or reject the domain at each boundary.

Native qualification remains pending.
