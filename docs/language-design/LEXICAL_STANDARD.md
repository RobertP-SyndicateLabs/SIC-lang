# Lexical Standard

Status: Preliminary canonical vocabulary.

## Vocabulary classes

Arcane roots:
SIGIL, SCROLL, WORK, CHAMBER, OMEN, CHOIR, WEAVE,
ALTAR, ARCWORK, SCRIBE, ENTANGLE, EPHEMERAL,
INVISIBLE, SEALED.

Operative words:
LET, SET, RAISE, LOWER, SUMMON, BESTOW,
DISCERN, OTHERWISE, REPEAT, CEASE, SAY.

Connectors:
BE, AS, WITH, BY, TO, FROM.

Technical vocabulary:
INTEGER, TEXT, BOOLEAN, JSON, PORT and established
protocol terminology.

## Proposed transitions

IF -> DISCERN
ELSE -> OTHERWISE
ENDIF -> CEASE DISCERN
WHILE -> REPEAT WHILE
ENDWHILE -> CEASE REPEAT
ENDWORK -> CEASE WORK
ENDCHAMBER -> CEASE CHAMBER
ENDCHOIR -> CEASE CHOIR
ENDWEAVE -> CEASE WEAVE
ENDALTAR -> CEASE ALTAR
ENDARCWORK -> CEASE ARCWORK
ENDOMEN -> CEASE OMEN
END EPHEMERAL -> CEASE EPHEMERAL
LOG / SCRIBE -> SCRIBE
FALLS_TO_RUIN -> FALLS TO RUIN
BIND_CHANT -> BIND CHANT
STARTS_WITH -> STARTS WITH
ENDS_WITH -> ENDS WITH

Transitions require source-level reconciliation.

BESTOW must not silently replace SEND BACK or
THUS WE ANSWER WITH without semantic analysis.

Temporal spaced spellings remain candidates.

LOWER may have contextual arithmetic and textual meanings
if recognition remains unambiguous.

Reserved words, contextual phrases, runtime-provided names,
internal token labels and commented-out constructs must be
classified separately.

The acquired lexical inventory is not itself a finalized
canonical reserved-word list.

## Lexical integrity

Reject illegal characters and unknown instructions.
Define identifier case and Unicode policies.
Do not silently repair misspellings.
Preserve literal content.
Do not accept arbitrary natural-language synonyms.
