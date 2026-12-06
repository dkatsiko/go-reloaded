package internal

import "testing"

// Για τα στάδια που παίρνουν ένα κείμενο
type TestCase struct {
	name     string
	input    string
	expected string
}

// Για το ApplyTag, που παίρνει λέξη και tag
type TagCase struct {
	name     string
	word     string
	tag      string
	expected string
}

// 1. Στάδιο tags: η συνάρτηση ApplyTag (internal/tags.go)
func TestApplyTag(t *testing.T) {
	cases := []TagCase{
		{name: "up", word: "go", tag: "(up)", expected: "GO"},
		{name: "low", word: "SHOUTING", tag: "(low)", expected: "shouting"},
		{name: "cap", word: "bridge", tag: "(cap)", expected: "Bridge"},
		{name: "cap mixed", word: "bRoOkLyN", tag: "(cap)", expected: "Brooklyn"},
		{name: "cap one letter", word: "x", tag: "(cap)", expected: "X"},
		{name: "hex", word: "1E", tag: "(hex)", expected: "30"},
		{name: "hex lowercase", word: "ff", tag: "(hex)", expected: "255"},
		{name: "bin", word: "10", tag: "(bin)", expected: "2"},
		{name: "bin long", word: "1010", tag: "(bin)", expected: "10"},
		{name: "invalid hex stays", word: "ZZ", tag: "(hex)", expected: "ZZ"},
		{name: "invalid bin stays", word: "102", tag: "(bin)", expected: "102"},
		{name: "unknown tag stays", word: "hello", tag: "(banana)", expected: "hello"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ApplyTag(tc.word, tc.tag)
			if got != tc.expected {
				t.Errorf("got %q, want %q", got, tc.expected)
			}
		})
	}
}

// 2. Στάδιο στίξης: η συνάρτηση FixPunctuation (internal/punctuation.go)
func TestFixPunctuation(t *testing.T) {
	cases := []TestCase{
		{name: "space before !", input: "GO !", expected: "GO!"},
		{name: "no space after", input: "hello,world", expected: "hello, world"},
		{name: "comma", input: "there ,and", expected: "there, and"},
		{name: "group dots", input: "thinking ... You", expected: "thinking... You"},
		{name: "mixed group", input: "Wait ... what ?!", expected: "Wait... what?!"},
		{name: "double !", input: "BAMM !!", expected: "BAMM!!"},
		{name: "colon semicolon", input: "note : this ; that", expected: "note: this; that"},
		{name: "end period", input: "The end .", expected: "The end."},
		{name: "start punctuation", input: "! hello", expected: "! hello"},
		{name: "no punctuation", input: "hello world", expected: "hello world"},
		{name: "empty", input: "", expected: ""},
		{name: "only spaces", input: "   ", expected: ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := FixPunctuation(tc.input)
			if got != tc.expected {
				t.Errorf("got %q, want %q", got, tc.expected)
			}
		})
	}
}

// 3. Στάδιο a/an: η συνάρτηση FixArticles (internal/articles.go)
func TestFixArticles(t *testing.T) {
	cases := []TestCase{
		{name: "vowel", input: "a elephant", expected: "an elephant"},
		{name: "capital A", input: "A Apple", expected: "An Apple"},
		{name: "consonant", input: "a dog", expected: "a dog"},
		{name: "amazing", input: "A amazing rock!", expected: "An amazing rock!"},
		{name: "silent h", input: "a hour", expected: "an hour"},
		{name: "silent h comma", input: "a hour, then", expected: "an hour, then"},
		{name: "sounded h", input: "a house", expected: "a house"},
		{name: "u normal", input: "a umbrella", expected: "an umbrella"},
		{name: "u you-sound", input: "a university", expected: "a university"},
		{name: "u capital", input: "a University", expected: "a University"},
		{name: "u word with comma", input: "a user, then", expected: "a user, then"},
		{name: "a at end", input: "I have a", expected: "I have a"},
		{name: "a alone", input: "a", expected: "a"},
		{name: "a before punctuation", input: "a !", expected: "a !"},
		{name: "an unchanged", input: "an apple", expected: "an apple"},
		{name: "quoted word", input: "a 'user'", expected: "a 'user'"},
		{name: "empty", input: "", expected: ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := FixArticles(tc.input)
			if got != tc.expected {
				t.Errorf("got %q, want %q", got, tc.expected)
			}
		})
	}
}

// 4. Στάδιο εισαγωγικών: η συνάρτηση FixQuotes (internal/quotes.go)
func TestFixQuotes(t *testing.T) {
	cases := []TestCase{
		{name: "one word", input: "' awesome '", expected: "'awesome'"},
		{name: "several words", input: "' hello world '", expected: "'hello world'"},
		{name: "unclosed quote", input: "' hello", expected: "'hello"},
		{name: "two pairs", input: "' x ' and ' y '", expected: "'x' and 'y'"},
		{name: "apostrophe only", input: "don't stop", expected: "don't stop"},
		{name: "apostrophe inside quotes", input: "I don't think ' awesome '", expected: "I don't think 'awesome'"},
		{name: "quote glued to letter", input: "rock 'n' roll", expected: "rock 'n' roll"},
		{name: "already glued", input: "'hello'", expected: "'hello'"},
		{name: "empty pair", input: "''", expected: "''"},
		{name: "empty", input: "", expected: ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := FixQuotes(tc.input)
			if got != tc.expected {
				t.Errorf("got %q, want %q", got, tc.expected)
			}
		})
	}
}

// 5. Ολόκληρο το πρόγραμμα: η ProcessLines περνά όλα τα στάδια μαζί
func TestProcessLines(t *testing.T) {
	cases := []TestCase{
		// παραδείγματα του PRD (ενότητα 5)
		{name: "hex", input: "1E (hex) files were added", expected: "30 files were added"},
		{name: "bin", input: "It has been 10 (bin) years", expected: "It has been 2 years"},
		{name: "up", input: "Ready, set, go (up) !", expected: "Ready, set, GO!"},
		{name: "low", input: "I should stop SHOUTING (low)", expected: "I should stop shouting"},
		{name: "cap", input: "Welcome to the Brooklyn bridge (cap)", expected: "Welcome to the Brooklyn Bridge"},
		{name: "up N", input: "This is so exciting (up, 2)", expected: "This is SO EXCITING"},
		{name: "punctuation", input: "I was sitting over there ,and then BAMM !!", expected: "I was sitting over there, and then BAMM!!"},
		{name: "punctuation groups", input: "I was thinking ... You were right", expected: "I was thinking... You were right"},
		{name: "quotes", input: "I am exactly how they describe me: ' awesome '", expected: "I am exactly how they describe me: 'awesome'"},
		{name: "a an", input: "There it was. A amazing rock!", expected: "There it was. An amazing rock!"},
		{name: "e2e 1", input: "Simply add 42 (hex) and 10 (bin) and you will see the result is 68.", expected: "Simply add 66 and 2 and you will see the result is 68."},
		{name: "e2e 2", input: "There is no greater agony than bearing a untold story inside you.", expected: "There is no greater agony than bearing an untold story inside you."},
		{name: "e2e 3", input: "Punctuation tests are ... kinda boring ,what do you think ?", expected: "Punctuation tests are... kinda boring, what do you think?"},
		{name: "e2e 4", input: "it (cap) was the best of times, it was the worst of times (up) , it was the age of wisdom, it was the age of foolishness (cap, 6) , it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, IT WAS THE (low, 3) winter of despair.", expected: "It was the best of times, it was the worst of TIMES, it was the age of wisdom, It Was The Age Of Foolishness, it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, it was the winter of despair."},

		// κενά και γραμμές
		{name: "empty text", input: "", expected: ""},
		{name: "only spaces", input: "   ", expected: ""},
		{name: "extra spaces", input: "hello    world", expected: "hello world"},
		{name: "trailing newline", input: "hello\n", expected: "hello\n"},
		{name: "blank line kept", input: "x\n\ny", expected: "x\n\ny"},
		{name: "two lines", input: "go (up) !\n1E (hex) files were added", expected: "GO!\n30 files were added"},
		{name: "tags per line", input: "hello (up)\nworld (cap)", expected: "HELLO\nWorld"},
		{name: "tag at start", input: "(up) hello", expected: "hello"},
		{name: "unclosed tag", input: "hello world (up, 2 weather (up,1)", expected: "hello world (up, 2 weather (up, 1)"},
		{name: "greek up", input: "καλημέρα (up)", expected: "ΚΑΛΗΜΈΡΑ"},
		{name: "greek cap", input: "άλφα (cap)", expected: "Άλφα"},
		{name: "bad number", input: "hello (up, abc) world", expected: "hello (up, abc) world"},

		// tags
		{name: "hex lowercase", input: "ff (hex)", expected: "255"},
		{name: "hex uppercase", input: "FF (hex)", expected: "255"},
		{name: "bin long", input: "1010 (bin)", expected: "10"},
		{name: "cap mixed", input: "bRoOkLyN (cap)", expected: "Brooklyn"},
		{name: "cap one letter", input: "x (cap)", expected: "X"},
		{name: "low N", input: "HELLO WORLD (low, 2)", expected: "hello world"},
		{name: "up N too many", input: "hi (up, 3)", expected: "HI"},
		{name: "up N one", input: "x y z (up, 1)", expected: "x y Z"},
		{name: "up N zero", input: "x y z (up, 0)", expected: "x y z"},
		{name: "two tags in a row", input: "go (up) (low)", expected: "go"},
		{name: "hex then up", input: "1E (hex) (up)", expected: "30"},
		{name: "tag after punctuation", input: "hello, (up) world", expected: "HELLO, world"},
		{name: "invalid hex stays", input: "ZZ (hex) ok", expected: "ZZ ok"},
		{name: "plain parentheses", input: "this is (hello) world", expected: "this is (hello) world"},

		// στίξη
		{name: "no space after", input: "hello,world", expected: "hello, world"},
		{name: "colon semicolon", input: "note : this ; that", expected: "note: this; that"},
		{name: "mixed group", input: "Wait ... what ?!", expected: "Wait... what?!"},
		{name: "space before period", input: "The end .", expected: "The end."},

		// a / an
		{name: "a vowel", input: "a elephant and a dog", expected: "an elephant and a dog"},
		{name: "A capital", input: "A Apple", expected: "An Apple"},
		{name: "a silent h", input: "a hour", expected: "an hour"},
		{name: "a sounded h", input: "a house", expected: "a house"},
		{name: "a u word capital", input: "a University", expected: "a University"},
		{name: "a at end", input: "I have a", expected: "I have a"},
		{name: "a before punctuation", input: "a !", expected: "a!"},
		{name: "an unchanged", input: "an apple", expected: "an apple"},
		{name: "a quoted word", input: "a 'user'", expected: "a 'user'"},
		{name: "dictionary 1", input: "a university and a umbrella", expected: "a university and an umbrella"},
		{name: "dictionary 2", input: "a hour and a house", expected: "an hour and a house"},
		{name: "dictionary 3", input: "I met a user, then left", expected: "I met a user, then left"},

		// εισαγωγικά
		{name: "quote several words", input: "' hello world '", expected: "'hello world'"},
		{name: "unclosed quote", input: "' hello", expected: "'hello"},
		{name: "two quote pairs", input: "' x ' and ' y '", expected: "'x' and 'y'"},
		{name: "apostrophe", input: "I don't think ' awesome '", expected: "I don't think 'awesome'"},
		{name: "apostrophe only", input: "don't stop", expected: "don't stop"},
		{name: "quote glued to letter", input: "rock 'n' roll", expected: "rock 'n' roll"},
		{name: "quote with comma", input: "He said ' hello , world '", expected: "He said 'hello, world'"},
		{name: "elton", input: "As Elton John said: ' I am the most well-known homosexual in the world '", expected: "As Elton John said: 'I am the most well-known homosexual in the world'"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ProcessLines(tc.input)
			if got != tc.expected {
				t.Errorf("got %q, want %q", got, tc.expected)
			}
		})
	}
}
