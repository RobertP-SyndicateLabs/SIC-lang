# Presentation Standard

Status: Working design direction.

Keywords: uppercase canonical presentation.
Keyword recognition: case-insensitive candidate.
WORK names: PascalCase.
SIGIL names: camelCase.
Entry point: MAIN.
Indentation: four spaces.
Comments: //.
Passage opening: colon.
Passage closure: CEASE followed by passage kind.
Major undertaking conclusion: period.
Blank lines: conceptual grouping.
Binary operators: surrounding spaces.
Literal content: preserved.

Identifier case and Unicode normalization remain unresolved.

## Restrained chromatic doctrine

Comments: muted green.
Definitions and declarations: antique gold.
Actual diagnostics: muted crimson.
Ordinary executable content: neutral foreground.

Illustrative dark palette:

Background: #171916
Foreground: #E4E0D6
Comment: #83B98A
Definition: #D8B66C
Diagnostic: #E98282

Colors are configurable presentation categories.
Monochrome use must remain fully supported.
Color never carries semantic authority.

Formatter transformations must preserve semantics.
A formatter must not silently repair invalid source.
