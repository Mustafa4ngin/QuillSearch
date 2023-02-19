package tokenizer

import "strings"

// Stemmer implements a simplified Porter stemming algorithm for English.
// It handles the most common suffixes to reduce words to their stem form.
type Stemmer struct {
	exceptions map[string]string
}

func NewStemmer() *Stemmer {
	return &Stemmer{
		exceptions: map[string]string{
			"skis":   "ski",
			"skies":  "sky",
			"dying":  "die",
			"lying":  "lie",
			"tying":  "tie",
			"idly":   "idl",
			"gently": "gentl",
			"ugly":   "ugli",
			"early":  "earli",
			"only":   "onli",
			"singly": "singl",
		},
	}
}

// Stem returns the stemmed form of the given word.
func (s *Stemmer) Stem(word string) string {
	if len(word) <= 2 {
		return word
	}

	word = strings.ToLower(word)

	if exc, ok := s.exceptions[word]; ok {
		return exc
	}

	word = s.step1a(word)
	word = s.step1b(word)
	word = s.step1c(word)
	word = s.step2(word)
	word = s.step3(word)
	word = s.step4(word)
	word = s.step5(word)

	return word
}

func (s *Stemmer) step1a(w string) string {
	if strings.HasSuffix(w, "sses") {
		return w[:len(w)-2]
	}
	if strings.HasSuffix(w, "ies") {
		if len(w) > 4 {
			return w[:len(w)-2]
		}
		return w[:len(w)-1]
	}
	if strings.HasSuffix(w, "ss") || strings.HasSuffix(w, "us") {
		return w
	}
	if strings.HasSuffix(w, "s") && len(w) > 3 {
		preceding := w[:len(w)-1]
		if containsVowel(preceding[1:]) {
			return preceding
		}
	}
	return w
}

func (s *Stemmer) step1b(w string) string {
	if strings.HasSuffix(w, "eed") {
		stem := w[:len(w)-3]
		if measure(stem) > 0 {
			return w[:len(w)-1]
		}
		return w
	}

	changed := false
	if strings.HasSuffix(w, "ed") && containsVowel(w[:len(w)-2]) {
		w = w[:len(w)-2]
		changed = true
	} else if strings.HasSuffix(w, "ing") && containsVowel(w[:len(w)-3]) {
		w = w[:len(w)-3]
		changed = true
	}

	if changed {
		if strings.HasSuffix(w, "at") || strings.HasSuffix(w, "bl") || strings.HasSuffix(w, "iz") {
			w += "e"
		} else if isDoubleConsonant(w) && !endsIn(w, 'l') && !endsIn(w, 's') && !endsIn(w, 'z') {
			w = w[:len(w)-1]
		} else if measure(w) == 1 && cvc(w) {
			w += "e"
		}
	}

	return w
}

func (s *Stemmer) step1c(w string) string {
	if len(w) > 2 && (w[len(w)-1] == 'y' || w[len(w)-1] == 'Y') {
		stem := w[:len(w)-1]
		if containsVowel(stem) {
			return stem + "i"
		}
	}
	return w
}

func (s *Stemmer) step2(w string) string {
	suffixes := []struct {
		suffix      string
		replacement string
	}{
		{"ational", "ate"}, {"tional", "tion"}, {"enci", "ence"},
		{"anci", "ance"}, {"izer", "ize"}, {"abli", "able"},
		{"alli", "al"}, {"entli", "ent"}, {"eli", "e"},
		{"ousli", "ous"}, {"ization", "ize"}, {"ation", "ate"},
		{"ator", "ate"}, {"alism", "al"}, {"iveness", "ive"},
		{"fulness", "ful"}, {"ousness", "ous"}, {"aliti", "al"},
		{"iviti", "ive"}, {"biliti", "ble"},
	}

	for _, sf := range suffixes {
		if strings.HasSuffix(w, sf.suffix) {
			stem := w[:len(w)-len(sf.suffix)]
			if measure(stem) > 0 {
				return stem + sf.replacement
			}
			return w
		}
	}
	return w
}

func (s *Stemmer) step3(w string) string {
	suffixes := []struct {
		suffix      string
		replacement string
	}{
		{"icate", "ic"}, {"ative", ""}, {"alize", "al"},
		{"iciti", "ic"}, {"ical", "ic"}, {"ful", ""},
		{"ness", ""},
	}

	for _, sf := range suffixes {
		if strings.HasSuffix(w, sf.suffix) {
			stem := w[:len(w)-len(sf.suffix)]
			if measure(stem) > 0 {
				return stem + sf.replacement
			}
			return w
		}
	}
	return w
}

func (s *Stemmer) step4(w string) string {
	suffixes := []string{
		"al", "ance", "ence", "er", "ic", "able", "ible",
		"ant", "ement", "ment", "ent", "ion", "ou", "ism",
		"ate", "iti", "ous", "ive", "ize",
	}

	for _, sf := range suffixes {
		if strings.HasSuffix(w, sf) {
			stem := w[:len(w)-len(sf)]
			if measure(stem) > 1 {
				if sf == "ion" {
					if len(stem) > 0 && (stem[len(stem)-1] == 's' || stem[len(stem)-1] == 't') {
						return stem
					}
				} else {
					return stem
				}
			}
		}
	}
	return w
}

func (s *Stemmer) step5(w string) string {
	if len(w) == 0 {
		return w
	}

	if w[len(w)-1] == 'e' {
		stem := w[:len(w)-1]
		if measure(stem) > 1 {
			return stem
		}
		if measure(stem) == 1 && !cvc(stem) {
			return stem
		}
	}

	if w[len(w)-1] == 'l' && isDoubleConsonant(w) && measure(w[:len(w)-1]) > 1 {
		return w[:len(w)-1]
	}

	return w
}

func isVowel(c byte) bool {
	return c == 'a' || c == 'e' || c == 'i' || c == 'o' || c == 'u'
}

func isConsonant(word string, i int) bool {
	c := word[i]
	if isVowel(c) {
		return false
	}
	if c == 'y' {
		if i == 0 {
			return true
		}
		return !isConsonant(word, i-1)
	}
	return true
}

func containsVowel(s string) bool {
	for i := 0; i < len(s); i++ {
		if !isConsonant(s, i) {
			return true
		}
	}
	return false
}

func measure(word string) int {
	n := len(word)
	if n == 0 {
		return 0
	}

	i := 0
	for i < n && isConsonant(word, i) {
		i++
	}

	m := 0
	for i < n {
		for i < n && !isConsonant(word, i) {
			i++
		}
		if i >= n {
			break
		}
		for i < n && isConsonant(word, i) {
			i++
		}
		m++
	}
	return m
}

func isDoubleConsonant(word string) bool {
	n := len(word)
	if n < 2 {
		return false
	}
	return word[n-1] == word[n-2] && isConsonant(word, n-1)
}

func endsIn(word string, c byte) bool {
	return len(word) > 0 && word[len(word)-1] == c
}

func cvc(word string) bool {
	n := len(word)
	if n < 3 {
		return false
	}
	return isConsonant(word, n-1) && !isConsonant(word, n-2) && isConsonant(word, n-3) &&
		word[n-1] != 'w' && word[n-1] != 'x' && word[n-1] != 'y'
}