package translation

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// English cues are deliberately narrow. Report a possible change for review,
// never rewrite prose or infer a speaker from a pronoun.
var (
	// negation recognizes explicit English negatives, including contractions.
	negation = regexp.MustCompile("\\b(no|not|never|nothing|neither|nor|nobody|none|without|cannot)\\b|n['’]t\\b")
	// negativeSource selects direct negatives with a subject, not questions like 有沒有.
	negativeSource = regexp.MustCompile("(?:^|[我他她你您們们「『：，。！？])(?:沒有|没有|並非|并非|從未|从未|不要|不能|不是|不會|不会|不曾|不敢|不想|不懂|不肯|不去|沒[見去說能想]|別[去說])")
	// speechStart avoids treating quoted terms and mid-speech paragraphs as speakers.
	speechStart = regexp.MustCompile(`(?:^|[：:])[「『“"]`)
	// quoted identifies complete speech so speaker names must occur outside it.
	quoted = regexp.MustCompile(`“[^”]*”|"[^"]*"`)
	// directSpeech restricts alternation to simple named turns with one complete quote.
	directSpeech = regexp.MustCompile(`^(\p{Han}+?)(?:[說说問问答]道?|道)?[：:](?:「[^「」]+」|『[^『』]+』|“[^“”]+”)$`)
	// surname selects an explicit single-character surname before punctuation.
	surname = regexp.MustCompile(`姓(\p{Han})[，。？！、」』”]`)
	// spokenName selects a name at the end of a translated quotation.
	spokenName = regexp.MustCompile(`\b([A-Z][a-z]+)[.?!,][”"]`)
	// quoteOnly excludes attribution, narration and multiple or broken quotations.
	quoteOnly = regexp.MustCompile(`^(?:“[^“”"]+”|"[^“”"]+")$`)
	// affirmative selects short, explicit positive assertions.
	affirmative = regexp.MustCompile("(?:^|[「『：，。！？])[他她我你](?:會|能|要|有|想|願意|喜欢|喜歡)[^？?，。！]{0,12}[。！]")
	// speakerTag selects explicit attributions next to a Chinese quotation.
	speakerTag = regexp.MustCompile("^(?:說|说|問|问|喊|答|道|叫|笑|回|低聲|搖頭|點頭|嘆|罵|[：:])")
	// pronoun marks a missing name as a possible stylistic substitution.
	pronoun = regexp.MustCompile("(?i)\\b(he|she|him|her|his|they|them|their)\\b")
	// quantities matches quantities with numeric classifiers to avoid e.g. 一下.
	quantities = regexp.MustCompile("([零一二兩两三四五六七八九十百千]+)(?:小時|小时|分鐘|分钟|[本歲岁斤年天張张枚塊块米里層层元卷次])")
	// decimal extracts numeric literals for every language pair.
	decimal = regexp.MustCompile("[0-9]+")
	// wordToken splits English ordinals and cardinal words at punctuation.
	wordToken = regexp.MustCompile("[a-z]+")
)

// englishNumbers indexes common English cardinal and ordinal forms.
var englishNumbers = func() map[string]int {
	result := map[string]int{"hundred": 100, "thousand": 1000, "twice": 2, "both": 2, "couple": 2}
	for _, words := range []string{"zero one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen twenty", "zeroth first second third fourth fifth sixth seventh eighth ninth tenth eleventh twelfth thirteenth fourteenth fifteenth sixteenth seventeenth eighteenth nineteenth twentieth"} {
		for i, word := range strings.Fields(words) {
			result[word] = i
		}
	}
	for i, word := range strings.Fields("thirty forty fifty sixty seventy eighty ninety") {
		result[word] = 30 + 10*i
	}
	return result
}()

// writtenCounts counts small English quantities, joining tens with units.
func writtenCounts(src, dst string, available map[string]int) {
	dst = strings.ToLower(dst)
	words := wordToken.FindAllString(dst, -1)
	for i := 0; i < len(words); i++ {
		n, ok := englishNumbers[words[i]]
		if !ok {
			continue
		}
		if i+1 < len(words) {
			next := englishNumbers[words[i+1]]
			if n >= 20 && n < 100 && n%10 == 0 && next > 0 && next < 10 {
				n += next
				i++
			} else if n > 0 && n < 10 && (next == 100 || next == 1000) {
				n *= next
				i++
			}
		}
		available[strconv.Itoa(n)]++
	}
	if strings.Contains(src, "第二天") && strings.Contains(dst, "next day") {
		available["2"]++
	}
	if strings.Contains(src, "0點") && strings.Contains(dst, "midnight") {
		available["0"]++
	}
}

// cardinal reads a simple Chinese numeral with descending place values.
func cardinal(text string) int {
	total, digit := 0, 0
	for _, r := range text {
		switch r {
		case '兩', '两':
			digit = 2
		case '十', '百', '千':
			unit := map[rune]int{'十': 10, '百': 100, '千': 1000}[r]
			total += max(1, digit) * unit
			digit = 0
		default:
			digit = map[rune]int{'一': 1, '二': 2, '三': 3, '四': 4, '五': 5, '六': 6, '七': 7, '八': 8, '九': 9}[r]
		}
	}
	return total + digit
}

// quantityChange compares digits and common explicit Chinese quantities.
// Articles and idiomatic uses of one are too ambiguous for a missing-number alert.
func quantityChange(src, dst string, zhEn bool) bool {
	a, b := decimal.FindAllString(src, -1), decimal.FindAllString(dst, -1)
	if !zhEn {
		return strings.Join(a, ",") != strings.Join(b, ",")
	}
	for _, q := range quantities.FindAllStringSubmatch(src, -1) {
		if n := cardinal(q[1]); n != 1 {
			a = append(a, strconv.Itoa(n))
		}
	}
	if len(a) == 0 {
		return len(b) > 0
	}
	available := map[string]int{}
	for _, v := range b {
		available[v]++
	}
	writtenCounts(src, dst, available)
	for _, v := range a {
		if available[v] == 0 {
			return true
		}
		available[v]--
	}
	for _, v := range b {
		if available[v] > 0 {
			return true
		}
	}
	return false
}

// hasTerm accepts explicit glossary alternatives and regular English plurals.
func hasTerm(line, forms string) bool {
	line = " " + strings.ToLower(line) + " "
	for _, form := range strings.Split(forms, " / ") {
		word := strings.ToLower(strings.Trim(form, " _*"))
		if word == "" {
			continue
		}
		if verb, rest, ok := strings.Cut(word, " "); ok && len(verb) >= 3 && verb[0] >= 'a' && verb[0] <= 'z' {
			stem := strings.TrimSuffix(verb, "e")
			for _, inflected := range []string{verb + "s", stem + "ed", stem + "ing"} {
				if strings.Contains(line, " "+inflected+" "+rest) {
					return true
				}
			}
		}
		if strings.ContainsAny(word, " \t") || word[0] < 'a' || word[0] > 'z' {
			if strings.Contains(line, word) {
				return true
			}
			continue
		}
		for start := 0; start < len(line); {
			offset := strings.Index(line[start:], word)
			if offset < 0 {
				break
			}
			pos := start + offset
			start = pos + len(word)
			left, _ := utf8.DecodeLastRuneInString(line[:pos])
			if unicode.IsLetter(left) {
				continue
			}
			for _, suffix := range []string{"", "s", "es"} {
				if tail, ok := strings.CutPrefix(line[start:], suffix); ok {
					right, _ := utf8.DecodeRuneInString(tail)
					if !unicode.IsLetter(right) {
						return true
					}
				}
			}
		}
	}
	return false
}

// alternatingSpeakers leaves both opening turns for the normal speaker checks.
// A third voice or conflicting attribution disqualifies the entire exchange.
func alternatingSpeakers(src, dst []string, terms [][2]string) []string {
	names := make(map[string]string, len(terms))
	for _, term := range terms {
		if _, duplicate := names[term[0]]; duplicate {
			names[term[0]] = ""
		} else {
			names[term[0]] = term[1]
		}
	}
	routine := make([]string, len(src))
	var pair [2]string
	start := 0
	ambiguous := false
	for i, line := range src {
		match := directSpeech.FindStringSubmatch(line)
		if match == nil {
			start = i + 1
			ambiguous = false
			continue
		}
		if ambiguous {
			continue
		}
		name := match[1]
		forms := names[name]
		turn := i - start
		if turn < 2 {
			pair[turn] = name
		}
		// Different source spellings may refer to a single person.
		sameSpeaker := turn == 1 && hasTerm(names[pair[0]], forms)
		bare := quoteOnly.MatchString(dst[i])
		if bare {
			ambiguous = hasTerm(dst[i], forms) || strings.Count(line, name) != 1
		} else {
			ambiguous = !quoted.MatchString(dst[i]) || !hasTerm(quoted.ReplaceAllString(dst[i], " "), forms)
		}
		if ambiguous || forms == "" || pair[turn%2] != name || sameSpeaker {
			clear(routine[start:i])
			ambiguous = true
			continue
		}
		if turn >= 2 && bare {
			routine[i] = name
		}
	}
	return routine
}

// distinctLabels treats a name with a preceding modifier or trailing action
// as a possible repeat. A single extra character can be part of a name.
func distinctLabels(a, b string) bool {
	if len(a) > len(b) {
		a, b = b, a
	}
	tail, found := strings.CutPrefix(b, a)
	if !found {
		_, tail, found = strings.Cut(b, "的"+a)
	}
	return !found || utf8.RuneCountInString(tail) == 1 && !speakerTag.MatchString(tail)
}

// dialogueClue returns a narrow prompt for distinctions that can disappear
// even when each translated line reads naturally in isolation.
func dialogueClue(src, dst []string, i int) string {
	if i > 0 && strings.Contains(src[i], "姓") && strings.Contains(src[i-1], "姓") {
		a, b := surname.FindStringSubmatch(src[i-1]), surname.FindStringSubmatch(src[i])
		if a != nil && b != nil && a[1] != b[1] {
			x, y := spokenName.FindStringSubmatch(dst[i-1]), spokenName.FindStringSubmatch(dst[i])
			if x != nil && y != nil && x[1] == y[1] {
				return fmt.Sprintf("check surname spelling %s / %s → %s", a[1], b[1], x[1])
			}
		}
	}
	if i < 2 || !quoteOnly.MatchString(dst[i]) {
		return ""
	}
	var names [3]string
	for j, line := range src[i-2 : i+1] {
		turn := directSpeech.FindStringSubmatch(line)
		if turn == nil {
			return ""
		}
		names[j] = turn[1]
	}
	if !distinctLabels(names[0], names[1]) || !distinctLabels(names[1], names[2]) || !distinctLabels(names[0], names[2]) {
		return ""
	}
	return fmt.Sprintf("multiple speakers %s → %s → %s", names[0], names[1], names[2])
}

// checkMeaning flags explicit changes in polarity, speech, quantities and names.
// Optional stylistic hints can be shown without becoming outstanding findings.
func (w *workflow) checkMeaning(src, dst string, terms [][2]string, block int, english bool, routine string, warn func(string)) {
	zhEn := english && strings.EqualFold(strings.Split(w.From, "-")[0], "zh")
	if quantityChange(src, dst, zhEn) {
		warn("number changed or spelled out")
	}
	if zhEn {
		if speechStart.MatchString(src) && !strings.ContainsAny(dst, "“\"") {
			if len([]rune(src)) > 6 && !strings.Contains(src, "「……」") && !strings.Contains(src, "！」「") && !strings.HasSuffix(src, "……」") {
				warn("dialogue boundary changed")
			} else if w.Hints && !w.Batch {
				fmt.Fprintf(w.out, "Hint block %d: short quote rendered as narration\n", block)
			}
		}
		negative := negation.MatchString(strings.ToLower(dst))
		if negativeSource.MatchString(src) && !negative && !negativeIdiom(src, strings.ToLower(dst)) || affirmative.MatchString(src) && negative && !strings.ContainsAny(src, "不別沒没無非未") {
			warn("check negation")
		}
	}
	for _, term := range terms {
		if !strings.Contains(src, term[0]) {
			continue
		}
		text := src
		if zhEn {
			// Mask only the misleading occurrence, retaining genuine uses nearby.
			switch term[0] {
			case "正道":
				text = strings.NewReplacer("糾正道", " ", "纠正道", " ").Replace(text)
			case "鼎":
				text = strings.ReplaceAll(text, "鼎鼎大名", " ")
			}
			if !strings.Contains(text, term[0]) {
				continue
			}
		}
		if zhEn && attributesSpeech(text, term[0]) {
			attribution := quoted.ReplaceAllString(dst, " ")
			if term[0] == routine {
				if w.Hints && !w.Batch {
					fmt.Fprintf(w.out, "Hint block %d: alternating speaker %s → %s\n", block, term[0], term[1])
				}
			} else if !hasTerm(attribution, term[1]) {
				warn("check speaker " + term[0] + " → " + term[1])
			}
			continue
		}
		if hasTerm(dst, term[1]) {
			continue
		}
		if english && pronoun.MatchString(dst) && strings.Contains(term[1], " ") && strings.ContainsAny(term[1], "ABCDEFGHIJKLMNOPQRSTUVWXYZ") {
			if w.Hints && !w.Batch {
				fmt.Fprintf(w.out, "Hint block %d: possible pronoun for %s → %s\n", block, term[0], term[1])
			}
			continue
		}
		warn("check " + term[0] + " → " + term[1])
	}
}

// attributesSpeech looks for a speaker outside quoted dialogue. A name in
// “Zhu Yang came back?” followed by another quotation is not an attribution.
func attributesSpeech(text, name string) bool {
	for offset := 0; name != ""; {
		before, after, found := strings.Cut(text[offset:], name)
		if !found {
			return false
		}
		offset += len(before) + len(name)
		before = text[:offset-len(name)]
		if strings.LastIndexAny(before, "「『“") <= strings.LastIndexAny(before, "」』”") &&
			speakerTag.MatchString(after) && strings.ContainsAny(after, "「『“") {
			return true
		}
	}
	return false
}

// negativeIdiom discounts a single matched construction, never a second negative.
func negativeIdiom(src, dst string) bool {
	if len(negativeSource.FindAllStringIndex(src, 2)) != 1 {
		return false
	}
	if strings.Contains(src, "沒想到") {
		return true
	}
	for _, pair := range [][2]string{
		{"沒有成功", "failed"},
		{"沒有不愉快", "far from being unhappy"},
		{"不敢置信", "in disbelief"},
		{"不去看了", "count me out"},
		{"沒有意外", "sure enough"},
		{"不敢對視", "afraid to meet"},
		{"沒有了", "free of"},
		{"不是", "instead of"},
		{"沒有不愉快", "far from being displeased"},
	} {
		if strings.Contains(src, pair[0]) && strings.Contains(dst, pair[1]) {
			return true
		}
	}
	return false
}

// findingKey distinguishes local corrections made against the same published pins.
func (w *workflow) findingKey(id string, draft, source []byte) string {
	return w.base(id) + digest(draft) + "\n" + digest(source) + "\n"
}

// report saves the latest checks separately from manual notes. On acceptance
// it summarizes only an exact repeat of the pending report for this revision.
func (w *workflow) report(id, kind string, draft, source []byte, issues []string) error {
	key := w.findingKey(id, draft, source)
	record := key + strings.Join(issues, "\n")
	acknowledged := w.matches(id, kind+".accepted", record)
	if w.Accept && len(issues) > 0 && w.matches(id, kind+".pending", record) {
		fmt.Fprintf(w.out, "Unchanged %s findings: %d\n", kind, len(issues))
	} else if !acknowledged || w.Next {
		for _, issue := range issues {
			fmt.Fprintln(w.out, issue)
		}
	}
	if w.Accept {
		if err := save(w.local(id, kind+".accepted"), []byte(record)); err != nil {
			return fmt.Errorf("save accepted findings: %w", err)
		}
	}
	if w.Accept || acknowledged {
		record = key
	}
	if err := save(w.local(id, kind+".pending"), []byte(record)); err != nil {
		return fmt.Errorf("save pending findings: %w", err)
	}
	return nil
}

// pending counts outstanding diagnostics for the current draft. Stale reports
// never count as a successful review of edited text.
func (w *workflow) pending(id string) (int, bool) {
	draft, err := os.ReadFile(w.local(id, w.To+".md"))
	if err != nil {
		return 0, false
	}
	source, err := w.stagedSource(id)
	if err != nil {
		return 0, true
	}
	key := w.findingKey(id, draft, source)
	count := 0
	unchecked := false
	for _, kind := range []string{"entry", "batch"} {
		report, err := os.ReadFile(w.local(id, kind+".pending"))
		issues, valid := strings.CutPrefix(string(report), key)
		if err != nil || !valid {
			if kind == "entry" {
				unchecked = true
			}
			continue
		}
		if issues != "" {
			count += strings.Count(issues, "\n") + 1
		}
	}
	return count, unchecked
}
