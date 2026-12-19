package domain

import "testing"

func TestQuestionLanguage(t *testing.T) {
	if got := QuestionLanguage(" de-AT "); got != German {
		t.Errorf("surrounding spaces: %s", got)
	}
	for in, want := range map[string]Language{
		"": English, "en-GB": English, "FR": French, "fr-CA": French, "es_MX": Spanish,
		"de-AT": German, "ar": Arabic, "ar-EG": Arabic, "ja": English, "french": English,
	} {
		if got := QuestionLanguage(in); got != want {
			t.Errorf("QuestionLanguage(%q) = %s, want %s", in, got, want)
		}
	}
}

func TestIsQuestion(t *testing.T) {
	cases := map[Language]map[string]bool{
		English: {
			"How it works": true, "Does it scale": true, "Who, us?": true, "Pricing": false,
			"Whom to call": false, "Island hopping": false, "Comment ça marche": false,
		},
		French: {
			"Comment ça marche": true, "Pourquoi un sitemap": true, "Qu’est-ce qu’un robots.txt": true,
			"Quelle taille choisir": true, "Où acheter": true, "Combien ça coûte": true,
			"Est-ce gratuit": true, "Tarifs et offres": false, "Questions fréquentes": false,
			"Commentaires": false, "How it works": false, "Faut-il un compte ?": true,
		},
		Spanish: {
			"¿Cómo funciona": true, "Cómo funciona": true, "Por qué importa": true, "Qué incluye": true,
			"Dónde comprar": true, "Cuánto cuesta": true, "Que no te falte": false,
			"Por la mañana": false, "Precios": false, "Preguntas frecuentes": false,
		},
		German: {
			"Wie funktioniert das": true, "Warum ein Sitemap": true, "Was kostet es": true,
			"Gibt es eine Testversion": true, "Wie viel Kaffee": true, "Preise": false,
			"Wiener Kaffee": false, "Waschen und pflegen": false, "Häufige Fragen": false,
		},
		Arabic: {
			"كيف أختار درجة الطحن": true, "هل القهوة مفيدة": true, "ما هو ملف robots.txt": true,
			"لماذا الخريطة مهمة": true, "متى أشرب القهوة": true, "الأسعار والخطط": false,
			"أسئلة شائعة": false, "ماء الشرب": false, "طريقة التحضير؟": true,
		},
	}
	for lang, texts := range cases {
		for text, want := range texts {
			if got := IsQuestion(lang, text); got != want {
				t.Errorf("IsQuestion(%s, %q) = %v, want %v", lang, text, got, want)
			}
		}
	}
}

func TestHeadingsCheckUsesPageLanguage(t *testing.T) {
	page := mustParse(t, `<html lang="ar"><body><h1>القهوة</h1><h2>كيف أختار درجة الطحن</h2></body></html>`)
	if page.Lang != "ar" {
		t.Fatalf("Lang = %q", page.Lang)
	}
	got := HeadingsCheck(page)
	if got.Status != StatusPass || got.Summary != "1 of 2 headings are questions (Arabic question words)" {
		t.Errorf("arabic page: %s %q", got.Status, got.Summary)
	}
	page.Lang = "en"
	if got := HeadingsCheck(page); got.Status != StatusWarn || got.Summary != "2 headings, none phrased as a question" {
		t.Errorf("same headings read as English: %s %q", got.Status, got.Summary)
	}
}
