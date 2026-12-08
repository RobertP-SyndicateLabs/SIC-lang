# Literary and Arcane Refinement

Checkpoint: I-D.1 initial analytical examination.

## Evaluation dimensions

Readability, writeability, speakability, memorability,
predictability and distinctiveness.

No human usability superiority has been established.

## Arcane vocabulary rule

Distinctive terminology must represent stable computational
concepts. Ordinary connectors and mathematical notation
should remain familiar.

Avoid theatrical verbosity and unrestricted synonyms.

## Linguistic economy candidates

Explicit mutation:
    RAISE SIGIL reserve BY 5

Condensed mutation:
    RAISE reserve BY 5

Condensed mutation is a candidate, not adopted syntax.

Explicit invocation:
    SUMMON WORK Calibrate WITH capacity, demand

Condensed invocation:
    SUMMON Calibrate WITH capacity, demand

Condensed invocation requires lexical and semantic
reconciliation.

## Pronunciation observations

SIGIL: SIJ-il
CHOIR: kwy-er
OMEN: OH-men
ARCWORK: ark-work
EPHEMERAL: ih-FEM-er-ul
DISCERN: dih-SURN
BESTOW: bih-STOH
CEASE: sees

Irregular spelling and pronunciation are potential
human usability concerns requiring participant evaluation.

## Six initial analytical specimens

Arithmetic:
    WORK Calibrate WITH capacity AS INTEGER,
                        demand AS INTEGER:

        LET SIGIL reserve BE capacity - demand
        BESTOW reserve

    CEASE WORK.

Expected mathematical result: 35 for inputs 120 and 85.

Iteration:
    WORK Accumulate WITH limit AS INTEGER:

        LET SIGIL total BE 0
        LET SIGIL count BE 1

        REPEAT WHILE count IS AT MOST limit:
            RAISE total BY count
            RAISE count BY 1
        CEASE REPEAT

        BESTOW total

    CEASE WORK.

Expected mathematical result: 55 for input 10.

Text:
    WORK Recognize WITH message AS TEXT:

        LET SIGIL normalized BE LOWER(TRIM(message))
        BESTOW normalized STARTS WITH "warning"

    CEASE WORK.

Expected result: TRUE for " Warning: unstable ".

Containment:
    WORK MAIN:

        LET SIGIL capacity BE 120

        CHAMBER Calibration:
            LET SIGIL reserve BE capacity - 85
            SAY: reserve
        CEASE CHAMBER

    CEASE WORK.

Intended result: 35 with bounded reserve accessibility.

Failure:
    WORK Assess WITH reserve AS INTEGER:

        DISCERN reserve IS LESS THAN 0:
            RAISE OMEN "insufficient_capacity"
        CEASE DISCERN

        BESTOW reserve

    CEASE WORK.

Intended result: return nonnegative reserve or raise OMEN.

Invocation:
    WORK MAIN:

        LET SIGIL reserve BE
            SUMMON Calibrate WITH 120, 85

        SAY: reserve

    CEASE WORK.

Intended result: 35 with Calibrate available.

All specimens are design examples.
None is qualified under the proposed canonical grammar.

## Next trials

ALTAR: network service and JSON manuscripts.
CHOIR and WEAVE: coordinated manuscripts.
INVISIBLE, SEALED and EPHEMERAL: governed manuscripts.

Existing source behavior must be reconciled before complex
canonical syntax is proposed.
