package domain

import (
	"strings"
	"unicode"
)

// Language is a language whose question words the headings check knows.
type Language string

// Languages with question-word tables. Any other page language falls back to English.
const (
	English Language = "en"
	French  Language = "fr"
	Spanish Language = "es"
	German  Language = "de"
	Arabic  Language = "ar"
)

var languageNames = map[Language]string{
	English: "English", French: "French", Spanish: "Spanish", German: "German", Arabic: "Arabic",
}

// questionStarts lists, per language, the words and phrases that open a question.
// Matching is on whole leading words, lower-cased, so "is" does not match "island".
// Accents are required where they tell a question from another word: Spanish "qué"
// asks, "que" does not.
var questionStarts = map[Language][]string{
	English: {
		"what", "how", "why", "when", "where", "who", "which",
		"can", "does", "do", "is", "are", "should", "will",
	},
	French: {
		"comment", "pourquoi", "quand", "où", "qui", "que", "quoi", "combien",
		"quel", "quelle", "quels", "quelles", "lequel", "laquelle", "lesquels", "lesquelles",
		"qu'est-ce", "est-ce", "peut-on", "faut-il", "dois-je", "puis-je",
	},
	Spanish: {
		"qué", "cómo", "por qué", "para qué", "cuándo", "dónde", "adónde", "quién", "quiénes",
		"cuál", "cuáles", "cuánto", "cuánta", "cuántos", "cuántas",
	},
	German: {
		"was", "wie", "warum", "wieso", "weshalb", "wozu", "wann", "wo", "woher", "wohin", "wer",
		"wen", "wem", "welche", "welcher", "welches", "wieviel", "wie viel",
		"kann", "können", "ist", "sind", "gibt", "muss", "müssen", "soll", "sollte",
	},
	Arabic: {
		"هل", "ما", "ماذا", "لماذا", "كيف", "متى", "أين", "كم", "أي", "أيّ", "لم",
	},
}

// QuestionLanguage picks the question-word table from an <html lang> value such as
// "fr-CA": the primary subtag decides, and an unknown or missing language is English.
func QuestionLanguage(htmlLang string) Language {
	primary, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(htmlLang)), "-")
	primary, _, _ = strings.Cut(primary, "_")
	if _, ok := questionStarts[Language(primary)]; ok {
		return Language(primary)
	}
	return English
}

// IsQuestion reports whether a heading reads as a question in the given language:
// it ends with a question mark (including the Arabic "؟"), opens with an inverted
// one ("¿"), or starts with one of the language's question words.
func IsQuestion(lang Language, text string) bool {
	text = strings.TrimSpace(text)
	if strings.HasPrefix(text, "¿") || strings.HasSuffix(text, "?") || strings.HasSuffix(text, "؟") || strings.HasSuffix(text, "？") {
		return true
	}
	words := headingWords(text)
	for _, start := range questionStarts[lang] {
		if startsWith(words, strings.Fields(start)) {
			return true
		}
	}
	return false
}

// headingWords lower-cases text, folds typographic apostrophes and splits it into
// words, dropping surrounding punctuation but keeping inner "'" and "-".
func headingWords(text string) []string {
	text = strings.ReplaceAll(strings.ToLower(text), "’", "'")
	var words []string
	for _, w := range strings.Fields(text) {
		w = strings.TrimFunc(w, func(r rune) bool { return unicode.IsPunct(r) })
		if w != "" {
			words = append(words, w)
		}
	}
	return words
}

func startsWith(words, prefix []string) bool {
	if len(prefix) == 0 || len(words) < len(prefix) {
		return false
	}
	for i, p := range prefix {
		if words[i] != p {
			return false
		}
	}
	return true
}

// langNote names a non-English question-word table in the check summary.
func langNote(lang Language) string {
	if lang == English {
		return ""
	}
	return " (" + languageNames[lang] + " question words)"
}
