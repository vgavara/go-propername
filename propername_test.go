package propername

import "testing"

func TestTrim(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"removes leading whitespace", "  john smith", "john smith"},
		{"removes trailing whitespace", "john smith  ", "john smith"},
		{"removes leading and trailing whitespace", "  john smith  ", "john smith"},
		{"collapses internal spaces", "john  smith", "john smith"},
		{"collapses leading, trailing and internal spaces", "  john  smith  ", "john smith"},
		{"returns empty string for whitespace-only input", "   ", ""},
		{"no-op on already clean input", "john smith", "john smith"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Trim(tt.input)
			if got != tt.expected {
				t.Errorf("Trim(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestToNameCase(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		trim     bool
		expected string
	}{
		// Edge cases
		{"empty string", "", false, ""},
		{"single character", "a", false, "A"},
		{"single all-lowercase word", "smith", false, "Smith"},
		{"single all-uppercase word", "SMITH", false, "Smith"},
		{"preserves leading whitespace without advancing word position", " van morrison", false, " Van Morrison"},
		{"trims and treats first word correctly when chained", "  van morrison", true, "Van Morrison"},
		{"preserves leading and trailing whitespace without trim", "  john smith  ", false, "  John Smith  "},
		{"trim then case: removes all extra whitespace", "  john  smith  ", true, "John Smith"},
		{"returns empty string for whitespace-only input after trim", "   ", true, ""},

		// Basic capitalization
		{"capitalizes first letter of each word", "john smith", false, "John Smith"},
		{"lowercases non-initial letters", "JOHN SMITH", false, "John Smith"},
		{"handles mixed-case input", "jOhN sMiTh", false, "John Smith"},
		{"preserves multiple spaces without trim", "john  smith", false, "John  Smith"},
		{"collapses multiple spaces when trim is applied", "john  smith", true, "John Smith"},

		// Particles — Dutch
		{`lowercases "van"`, "ludwig van beethoven", false, "Ludwig van Beethoven"},
		{`lowercases "de"`, "jan de vries", false, "Jan de Vries"},
		{`lowercases "van der"`, "peter van der berg", false, "Peter van der Berg"},
		{`lowercases "van den"`, "anna van den broek", false, "Anna van den Broek"},
		{`lowercases "ten"`, "henk ten holt", false, "Henk ten Holt"},
		{`lowercases "ter"`, "henk ter holt", false, "Henk ter Holt"},

		// Particles — German
		{`lowercases "von"`, "otto von bismarck", false, "Otto von Bismarck"},
		{`lowercases "zu"`, "kaspar zu rhein", false, "Kaspar zu Rhein"},

		// Particles — French / Italian / Spanish / Portuguese
		{`lowercases "de"`, "charles de gaulle", false, "Charles de Gaulle"},
		{`lowercases "di"`, "leonardo di caprio", false, "Leonardo di Caprio"},
		{`lowercases "del"`, "andrea del verrocchio", false, "Andrea del Verrocchio"},
		{`lowercases "da"`, "leonardo da vinci", false, "Leonardo da Vinci"},
		{`lowercases "le"`, "jean le blanc", false, "Jean le Blanc"},
		{`lowercases "la"`, "jean la blanc", false, "Jean la Blanc"},
		{`lowercases "dos"`, "pedro dos santos", false, "Pedro dos Santos"},
		{`lowercases "das"`, "maria das neves", false, "Maria das Neves"},

		// Particles — Welsh
		{`lowercases "ap"`, "gruffudd ap cynan", false, "Gruffudd ap Cynan"},
		{`lowercases "ab"`, "gruffudd ab owen", false, "Gruffudd ab Owen"},
		{`lowercases "ferch"`, "gwenllian ferch gruffudd", false, "Gwenllian ferch Gruffudd"},
		{`lowercases "verch"`, "gwenllian verch gruffudd", false, "Gwenllian verch Gruffudd"},

		// Particles — Arabic (romanized)
		{`lowercases "al"`, "husain al rashid", false, "Husain al Rashid"},
		{`lowercases "el"`, "husain el rashid", false, "Husain el Rashid"},
		{`lowercases "ibn"`, "ahmad ibn battuta", false, "Ahmad ibn Battuta"},
		{`lowercases "bin"`, "ahmad bin ali", false, "Ahmad bin Ali"},
		{`lowercases "bint"`, "fatima bint ali", false, "Fatima bint Ali"},
		{`lowercases "abu"`, "husain abu bakr", false, "Husain abu Bakr"},

		// Particle at start of string
		{"capitalizes a particle when it is the first word", "van morrison", false, "Van Morrison"},
		{"capitalizes a particle when it is the only word", "van", false, "Van"},

		// Mc / Mac prefix
		{`applies "mc" prefix`, "mcdonald", false, "McDonald"},
		{`applies "mac" prefix`, "macgregor", false, "MacGregor"},
		{`applies "mac" prefix in full name`, "angus macgregor", false, "Angus MacGregor"},
		{`applies "mc" prefix in full name`, "donald mcdonald", false, "Donald McDonald"},
		{`does not apply prefix to standalone "mac"`, "mac", false, "Mac"},
		{`does not apply prefix to standalone "mc"`, "mc", false, "Mc"},

		// Apostrophe variants
		{"handles standard apostrophe U+0027", "o'connor", false, "O'Connor"},
		{"handles right single quotation mark U+2019", "o\u2019connor", false, "O\u2019Connor"},
		{"handles modifier letter apostrophe U+02BC", "o\u02BCconnor", false, "O\u02BCConnor"},
		{"handles French d' elision", "maria d'este", false, "Maria d'Este"},
		{"handles French l' elision", "jean l'herbe", false, "Jean l'Herbe"},

		// Hyphenated names
		{"capitalizes each part of a hyphenated name", "goodfellow-smith", false, "Goodfellow-Smith"},
		{"applies Mac prefix within a hyphenated part", "goodfellow-mcdonald", false, "Goodfellow-McDonald"},
		{"applies particles within a hyphenated name", "jean-de-la-fontaine", false, "Jean-de-la-Fontaine"},
		{"handles all-uppercase hyphenated input", "GOODFELLOW-SMITH", false, "Goodfellow-Smith"},

		// Complex cases
		{"handles particle + hyphenated name", "marie-anne van der berg", false, "Marie-Anne van der Berg"},
		{"handles Mac prefix combined with apostrophe", "fiona macintyre-o'brien", false, "Fiona MacIntyre-O'Brien"},
		{"handles multiple particles in sequence", "jan van de vries", false, "Jan van de Vries"},
		{"handles all-uppercase full name with particle", "LUDWIG VAN BEETHOVEN", false, "Ludwig van Beethoven"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got string
			if tt.trim {
				got = ToNameCase(Trim(tt.input))
			} else {
				got = ToNameCase(tt.input)
			}
			if got != tt.expected {
				t.Errorf("got %q, want %q", got, tt.expected)
			}
		})
	}
}
