# 0015. Question words per page language

Date: 2026-12-18. Status: accepted.

## Context

The question-heading check recognised a question by a trailing `?` or a leading English question word. A French page with "Comment ça marche" or an Arabic page with "كيف أختار درجة الطحن" was reported as having no question headings, and English words such as "was" or "is" mean nothing on a German or Spanish page.

## Decision

- The page language is the primary subtag of `<html lang>`: `fr-CA` reads as French. English, French, Spanish, German and Arabic each have a list of leading words and short phrases (`por qué`, `wie viel`) that open a question. Any other or missing language uses the English list, which was the behaviour before.
- Only the page language's list applies, so an English heading on a French page is not read with English words. Punctuation is language-independent: a trailing `?`, Arabic `؟` or full-width `？`, or a leading Spanish `¿`, marks a question in every language.
- Words are matched whole, lower-cased, after folding `’` to `'`, so "Commentaires" does not match "comment". Spanish words keep their accents: "qué" asks, "que" does not.
- Arabic `من` ("who", but also "from") is left out: it opens too many headings that are not questions.
- The summary names the list used when it is not English, for example "(French question words)".

## Consequences

- Scores of pages in these four languages can rise by up to 5 points; English pages and pages in other languages score as before.
- The lists are small and hand-written; a heading phrased as a question without a listed opening word or a question mark is still missed. Adding a language is a new entry in `internal/domain/question.go` and a table test.
