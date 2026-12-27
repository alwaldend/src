package translation

import (
	"os"
	"strings"
	"testing"
)

// TestTranslatorHistoryRecurring recovers names after a restart even when
// longer incidental phrases compete and the names are not speaker labels.
func TestTranslatorHistoryRecurring(t *testing.T) {
	o := fixture(t)
	replaceSource(t, "0037", "# Old\n\n這裡就是鹿家莊。\n\n他們明早要去鹿家莊找人。\n\n女孩抬頭望向猼訑。\n\n原來猼訑沒有走。\n\n雙手插兜。\n\n直接離開。")
	replacePinned(t, "0037/en.md", "# Old\n\nThis was Lu Family Village.\n\nThey would go to Lu Family Village to look for him in the morning.\n\nThe girl looked up at the Boyi.\n\nIt turned out the Boyi had stayed.\n\nHands in pockets.\n\nLeft at once.")
	replaceSource(t, "0038", "# New\n\n他來了。\n\n雙手插兜，直接離開。\n\n雙手插兜，直接離開！\n\n前往鹿家莊尋找猼訑。\n\n猼訑跑進鹿家莊。")
	o.Entry, o.Role = "0038", "translator"
	turn(t, o, "prepare")
	put(t, o.Work+"/0038/en.md", "# New\n\nHe came.")
	got := turn(t, o, "next")
	if !strings.Contains(got, "鹿家莊 (0037 #1) 這裡就是鹿家莊。 → This was Lu Family Village.") ||
		!strings.Contains(got, "猼訑 (0037 #3) 女孩抬頭望向猼訑。 → The girl looked up at the Boyi.") ||
		strings.Count(got, " → ") != 2 {
		t.Fatal(got)
	}
}

// TestTranslatorHistoryIncidental keeps repeated prose about one character
// and the shared prefix of a longer name out of the name suggestions.
func TestTranslatorHistoryIncidental(t *testing.T) {
	o := fixture(t)
	replaceSource(t, "0037", "# Old\n\n陸嶼忽然從腰間抽出一柄長劍。\n\n陸嶼從袋裡拿出一枚銅錢。\n\n李俊生正在外面等她的消息。\n\n李俊生點頭，轉身就走了。")
	replacePinned(t, "0037/en.md", "# Old\n\nLu Yu drew his sword.\n\nLu Yu took out a coin.\n\nLi Junsheng waited outside for news.\n\nLi Junsheng nodded and left.")
	replaceSource(t, "0038", "# New\n\n李俊取出一封信。\n\n李俊交出一張紙。")
	o.Entry, o.Role = "0038", "translator"
	turn(t, o, "prepare")
	if got := turn(t, o, "next"); strings.Contains(got, "Earlier usage") {
		t.Fatal(got)
	}
}

// TestTranslatorHistoryTogether prefers one attested paragraph covering
// both speakers, leaving room for another term. An omitted name cannot count.
func TestTranslatorHistoryTogether(t *testing.T) {
	o := fixture(t)
	replaceSource(t, "0037", "# Old\n\n韓樹庭：「好。」\n\n孫道長：「走。」\n\n韓樹庭跟著孫道長。\n\n孫道長看向韓樹庭。\n\n《焚魂清心訣》。\n\n孫道長和韓樹庭。")
	replacePinned(t, "0037/en.md", "# Old\n\n“Yes,” said Han Shuting.\n\n“Go,” said Master Sun.\n\nHe followed Master Sun.\n\nMaster Sun looked at Han Shuting.\n\nThe Soul-Clearing Art.\n\nMaster Sung and Han Shuting.")
	replaceSource(t, "0038", "# New\n\n韓樹庭：「又見面了。」\n\n孫道長：「讀過《焚魂清心訣》嗎？」")
	o.Entry, o.Role = "0038", "translator"
	turn(t, o, "prepare")
	got := turn(t, o, "next")
	if !strings.Contains(got, "(0037 #4) 孫道長看向韓樹庭。 → Master Sun looked at Han Shuting.") ||
		!strings.Contains(got, "焚魂清心訣 (0037 #5)") || strings.Count(got, " → ") != 2 {
		t.Fatal(got)
	}
}

// TestTranslatorHistoryTitles keeps titles longer than the ordinary phrase
// window intact and uses the matching work, not a shorter passage about a sequel.
func TestTranslatorHistoryTitles(t *testing.T) {
	o := fixture(t)
	replaceSource(t, "0037", "# Old\n\n《三相獸怨咒外傳》。\n\n《三相獸怨咒》，完成！\n\n他讀過《焚魂清心訣》。\n\n不緊不慢。")
	replaceSource(t, "0038", "# New\n\n不緊不慢，翻開《焚魂清心訣》。\n\n不緊不慢，拿起《三相獸怨咒》。")
	o.Entry, o.Accept = "0037", true
	turn(t, o, "prepare")
	put(t, o.Work+"/0037/en.md", "# Old\n\nThe sequel.\n\nThe Threefold Curse was complete!\n\nHe had read the Art of Burning the Soul.\n\nUnhurried.")
	turn(t, o, "validate")
	approve(t, o, o.Entry)
	o.Entry, o.Role, o.Accept = "0038", "translator", false
	turn(t, o, "prepare")
	got := turn(t, o, "next")
	if !strings.Contains(got, "三相獸怨咒 (0037 #2) 《三相獸怨咒》，完成！ → The Threefold Curse was complete!") ||
		!strings.Contains(got, "焚魂清心訣 (0037 #3)") || strings.Count(got, " → ") != 2 {
		t.Fatal(got)
	}
}

// TestTranslatorHistoryNames keeps the speaker's full name ahead of overlaps
// with neighboring verbs, and a short name found in longer aligned paragraphs.
func TestTranslatorHistoryNames(t *testing.T) {
	o := fixture(t)
	replaceSource(t, "0037", "# Old\n\n明玉婉看了看門。\n\n明玉婉指著門。\n\n李俊凝聲大喝：「起！」\n\n李俊做出了決斷，伸手拿起了劍。")
	replaceSource(t, "0038", "# New\n\n明玉婉看向窗戶。\n\n明玉婉看向他。\n\n明玉婉指向窗戶。\n\n明玉婉指向他。\n\n明玉婉：「走吧。」\n\n李俊搖頭。\n\n李俊起身。")
	o.Entry, o.Accept = "0037", true
	turn(t, o, "prepare")
	put(t, o.Work+"/0037/en.md", "# Old\n\nMing Yuwan eyed the door.\n\nMing Yuwan pointed at it.\n\n“Rise!” Li Jun bellowed.\n\nLi Jun made his choice and reached for the sword.")
	turn(t, o, "validate")
	approve(t, o, o.Entry)
	o.Entry, o.Role, o.Accept = "0038", "translator", false
	turn(t, o, "prepare")
	got := turn(t, o, "next")
	if !strings.Contains(got, "明玉婉 (0037 #") || !strings.Contains(got, "李俊 (0037 #3) 李俊凝聲大喝：「起！」 → “Rise!” Li Jun bellowed.") {
		t.Fatal(got)
	}
}

// TestTranslatorHistoryAttribution prefers a prior rendering of the name
// over a line whose translation omitted the speaker or names another person.
func TestTranslatorHistoryAttribution(t *testing.T) {
	o := fixture(t)
	replaceSource(t, "0037", "# Old\n\n葉兌：「富貴在天！」\n\n葉兌沉默了。\n\n女人開口道：「我男人河南的。」\n\n男人將她抱在懷裡，再次看向鎖江樓塔。")
	replaceSource(t, "0038", "# New\n\n葉兌說，走吧。\n\n葉兌起身。\n\n男人：「好。」")
	o.Entry, o.Accept = "0037", true
	turn(t, o, "prepare")
	put(t, o.Work+"/0037/en.md", "# Old\n\n“Trust Heaven!”\n\nYe Dui fell silent.\n\n“My man was from Henan,” said the woman.\n\nHe cradled her and looked again at the River-Locking Pagoda.")
	turn(t, o, "validate")
	approve(t, o, o.Entry)
	o.Entry, o.Role, o.Accept = "0038", "translator", false
	turn(t, o, "prepare")
	got := turn(t, o, "next")
	if !strings.Contains(got, "葉兌 (0037 #2) 葉兌沉默了。 → Ye Dui fell silent.") || strings.Count(got, " → ") != 1 {
		t.Fatal(got)
	}
}

// TestTranslatorHistoryDistinctive keeps conversational fragments from
// displacing complete names and idioms, even in otherwise short examples.
func TestTranslatorHistoryDistinctive(t *testing.T) {
	o := fixture(t)
	common := []string{"怎麼", "為什麼", "甚至可以", "給自己", "怎么", "为什么", "给自己"}
	all := append(common, "梁家姐妹", "畫蛇添足")
	replaceSource(t, "0037", "# Old\n\n"+strings.Join(all, "。\n\n")+"。")
	replaceSource(t, "0038", "# New\n\n"+strings.Repeat(strings.Join(common, "，")+"。\n\n", 3)+"梁家姐妹，畫蛇添足。")
	o.Entry, o.Accept = "0037", true
	turn(t, o, "prepare")
	put(t, o.Work+"/0037/en.md", "# Old\n\nHow?\n\nWhy?\n\nYou could even.\n\nFor yourself.\n\nHow?\n\nWhy?\n\nFor yourself.\n\nThe Liang sisters.\n\nGilding the lily.")
	turn(t, o, "validate")
	approve(t, o, o.Entry)
	o.Entry, o.Role, o.Accept = "0038", "translator", false
	turn(t, o, "prepare")
	got := turn(t, o, "next")
	if strings.Count(got, " → ") != 2 || !strings.Contains(got, "梁家姐妹 (0037 #8) 梁家姐妹。 → The Liang sisters.") ||
		!strings.Contains(got, "畫蛇添足 (0037 #9) 畫蛇添足。 → Gilding the lily.") {
		t.Fatal(got)
	}
}

// TestTranslatorHistoryFragments rejects clipped prose even when a nearby
// translated name is capitalized. Keep the whole idiom before the particle 地.
func TestTranslatorHistoryFragments(t *testing.T) {
	o := fixture(t)
	lines := []string{
		"情不自禁地咽了口水。", "小遠從床頭櫃拿水。", "邊咀嚼邊笑。", "這次結束後。",
		"還能繼續走。", "上一浪中，", "走到少年面前。", "潤生喜歡讀書。",
	}
	replaceSource(t, "0037", "# Old\n\n"+strings.Join(lines, "\n\n"))
	replaceSource(t, "0038", "# New\n\n情不自禁地咽了口茶。\n\n從床頭櫃拿書，邊咀嚼邊說。\n\n這次結束後，還能繼續跑。\n\n上一浪中，站在少年面前。\n\n潤生喜歡吃飯。")
	o.Entry, o.Accept = "0037", true
	turn(t, o, "prepare")
	put(t, o.Work+"/0037/en.md", "# Old\n\nHe swallowed involuntarily.\n\nLittle Yuan fetched water from the nightstand.\n\nHe laughed as he chewed.\n\nAfter this round.\n\nHe could keep going.\n\nIn the last wave,\n\nHe approached the boy.\n\nRunsheng loved reading.")
	turn(t, o, "validate")
	approve(t, o, o.Entry)
	o.Entry, o.Role, o.Accept = "0038", "translator", false
	turn(t, o, "prepare")
	got := turn(t, o, "next")
	if strings.Count(got, " → ") != 1 || !strings.Contains(got, "情不自禁 (0037 #1)") {
		t.Fatal(got)
	}
}

// TestTranslatorHistoryBudget keeps the two strongest precedents when a
// passage also contains more incidental matches.
func TestTranslatorHistoryBudget(t *testing.T) {
	o := fixture(t)
	replaceSource(t, "0037", "# Old\n\n廚房門口。\n\n梁家姐妹。\n\n畫蛇添足。\n\n轉身離開。")
	replaceSource(t, "0038", "# New\n\n廚房門口，梁家姐妹，畫蛇添足，轉身離開。\n\n梁家姐妹，畫蛇添足。")
	o.Entry, o.Accept = "0037", true
	turn(t, o, "prepare")
	put(t, o.Work+"/0037/en.md", "# Old\n\nAt the kitchen door.\n\nThe Liang sisters.\n\nGilding the lily.\n\nTurned and left.")
	turn(t, o, "validate")
	approve(t, o, o.Entry)
	o.Entry, o.Role, o.Accept = "0038", "translator", false
	turn(t, o, "prepare")
	got := turn(t, o, "next")
	if strings.Count(got, " → ") != 2 || !strings.Contains(got, " → The Liang sisters.") || !strings.Contains(got, " → Gilding the lily.") {
		t.Fatal(got)
	}
}

// TestTranslatorHistoryAdvance suppresses the same bilingual pair even when a
// different term matches, through a chapter boundary. Recovery starts afresh.
func TestTranslatorHistoryAdvance(t *testing.T) {
	o := fixture(t)
	replaceSource(t, "0037", "# Old\n\n梁家姐妹去了夢幻谷。\n\n青蓮寺。")
	replaceSource(t, "0038", "# New\n\n梁家姐妹。\n\n夢幻谷，青蓮寺。")
	replaceSource(t, "0065", "# Later\n\n梁家姐妹。")
	o.Entry, o.Accept = "0037", true
	turn(t, o, "prepare")
	put(t, o.Work+"/0037/en.md", "# Old\n\nThe Liang sisters went to Dream Valley.\n\nLotus Temple.")
	turn(t, o, "validate")
	approve(t, o, o.Entry)
	o.Accept = false
	for _, id := range []string{"0038", "0065"} {
		o.Entry = id
		turn(t, o, "prepare")
	}
	o.Entry, o.Role, o.Limit = "", "translator", 1
	first := turn(t, o, "next")
	if !strings.Contains(first, " → The Liang sisters went to Dream Valley.") {
		t.Fatal(first)
	}
	o.At, o.Chunk = cursor(t, first), strings.NewReader("# New\n\nThe Liang sisters.")
	second := turn(t, o, "advance")
	if strings.Contains(second, "Dream Valley") || !strings.Contains(second, " → Lotus Temple.") {
		t.Error(second)
	}
	o.At, o.Chunk = cursor(t, second), strings.NewReader("Dream Valley, Lotus Temple.")
	third := turn(t, o, "advance")
	if strings.Contains(third, "Earlier usage") || !strings.Contains(third, "Entry: 0065") {
		t.Error(third)
	}
	o.At, o.Chunk = "", nil
	for range 2 {
		resumed := turn(t, o, "next")
		if !strings.Contains(resumed, " → The Liang sisters went to Dream Valley.") || cursor(t, resumed) != cursor(t, third) {
			t.Fatal(resumed)
		}
	}
}

// TestTranslatorHistory checks the next range against current bilingual approvals.
func TestTranslatorHistory(t *testing.T) {
	o := fixture(t)
	replaceSource(t, "0037", "# Story\n\n夢幻谷失火。\n\n小遠跑了。\n\n小遠去了夢幻谷。")
	replaceSource(t, "0038", "# Journey\n\n小遠。\n\n他們去夢幻谷。")
	o.Entry, o.Limit = "0037", 1
	turn(t, o, "prepare")
	put(t, o.Work+"/0037/en.md", "# Story\n\nDream Valley burned.\n\nLittle Yuan ran.\n\nLittle Yuan went.")
	o.Accept = true
	turn(t, o, "validate")
	o.Entry, o.Accept = "0038", false
	turn(t, o, "prepare")
	o.Role = "translator"
	first := turn(t, o, "next")
	if strings.Contains(first, "Earlier usage") || !strings.Contains(first, "|小遠|Little Yuan|") {
		t.Fatal(first)
	}
	o.At, o.Chunk = cursor(t, first), strings.NewReader("# Journey\n\nLittle Yuan.")
	if got := turn(t, o, "advance"); strings.Contains(got, "Dream Valley") {
		t.Fatalf("used unapproved translation: %s", got)
	}
	o.At, o.Chunk = "", nil
	approve(t, o, "0037")
	got := turn(t, o, "next")
	if strings.Contains(got, "Little Yuan went.") {
		t.Fatal(got)
	}
	for _, want := range []string{"Earlier usage", "0037", "夢幻谷失火。", "Dream Valley burned.", "[2] 他們去夢幻谷。"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q from %s", want, got)
		}
	}
	put(t, o.Work+"/0037/en.md", "# Changed\n\nDream Valley burned.\n\nLittle Yuan ran.")
	if stale := turn(t, o, "next"); strings.Contains(stale, "Dream Valley") || cursor(t, stale) != cursor(t, got) {
		t.Fatalf("stale usage or changed cursor: %s", stale)
	}
}

// TestTranslatorHistoryPins checks both language pins, glossary precedence and
// the output budget without relying on the previous chapter's ending.
func TestTranslatorHistoryPins(t *testing.T) {
	o := fixture(t)
	names := []string{"小遠", "青蓮寺", "夢幻谷", "黃河村", "天安門", "張大夫", "北海城", "金山寺", "大王山"}
	replaceSource(t, "0037", "# Story\n\n"+strings.Join(names, "。\n\n")+"。")
	replaceSource(t, "0038", "# Journey\n\n第一天。\n\n"+strings.Join(names, "，")+"。")
	target := "# Story\n\nOld name.\n\nLotus Temple.\n\nDream Valley.\n\nYellow River Village.\n\nTiananmen.\n\nDoctor Zhang.\n\nNorth Sea City.\n\nGold Mountain Temple.\n\nKing Mountain."
	path := "bazel-bin/" + o.Book + "/0037/en.md"
	put(t, path, target)
	manifest := o.Book + "/files.json"
	put(t, manifest, strings.Replace(groupFile(t, manifest), `"integrity":{`, `"integrity":{"0037/en.md":"`+digest([]byte(target))+`",`, 1))
	o.Entry, o.Role = "0038", "translator"
	turn(t, o, "prepare")
	put(t, o.Work+"/0038/en.md", "# Journey\n\nDay one.")
	got := turn(t, o, "next")
	if !strings.Contains(got, "Lotus Temple.") || strings.Contains(got, "Old name.") ||
		!strings.Contains(got, "|小遠|Little Yuan|") || strings.Count(got, "0037") != 2 {
		t.Fatal(got)
	}
	put(t, path, target+" changed")
	if stale := turn(t, o, "next"); strings.Contains(stale, "Earlier usage") {
		t.Fatal(stale)
	}
	put(t, path, target)
	put(t, "bazel-bin/"+o.Book+"/0037/zh-Hant.md", "# Changed\n\n青蓮寺。")
	if stale := turn(t, o, "next"); strings.Contains(stale, "Earlier usage") {
		t.Fatal(stale)
	}
}

// TestTranslatorHistoryShortName keeps repeated two-character city names
// even when their renderings are single words at the start of a sentence.
func TestTranslatorHistoryShortName(t *testing.T) {
	o := fixture(t)
	replaceSource(t, "0037", "# Old\n\n廣州。\n\n台中。")
	replaceSource(t, "0038", "# New\n\n去廣州，去台中。\n\n廣州和台中很遠。")
	o.Entry, o.Accept = "0037", true
	turn(t, o, "prepare")
	put(t, o.Work+"/0037/en.md", "# Old\n\nGuangzhou.\n\nTaichung.")
	turn(t, o, "validate")
	approve(t, o, o.Entry)
	o.Entry, o.Role, o.Accept = "0038", "translator", false
	turn(t, o, "prepare")
	got := turn(t, o, "next")
	if !strings.Contains(got, "廣州。 → Guangzhou.") || !strings.Contains(got, "台中。 → Taichung.") {
		t.Fatal(got)
	}
	sample := o
	sample.Entry, sample.Role, sample.Limit = "0037", "", 1
	sample.Request = sampleToken(t, turn(t, sample, "sample"))
	sample.Findings = []string{"1=Check city name"}
	turn(t, sample, "sample")
	if got := turn(t, o, "next"); strings.Contains(got, "Earlier usage") {
		t.Fatalf("included a disputed precedent: %s", got)
	}
}

// TestPreviewContinuity starts an independent reader without advancing the translator.
func TestPreviewContinuity(t *testing.T) {
	o := fixture(t)
	o.Entry, o.Limit = "0037", 1
	turn(t, o, "prepare")
	put(t, o.Work+"/0037/en.md", "# Run\n\nLittle Yuan ran.\n\nHe had three books.")
	turn(t, o, "submit")
	o.Entry = "0038"
	turn(t, o, "prepare")
	put(t, o.Book+"/glossary.md", "Use past tense.\n\n| 小遠 | Little Yuan | name |\n| 小李 | Little Li | name |")
	put(t, o.Work+"/notes.md", "Old plot\n- [ ] Which river?\nDay 1\nDay 2\nDay 3\n")
	put(t, o.Work+"/arc.md", "He is on the bridge.")
	if strings.Contains(turn(t, o, "preview"), "Little Yuan") {
		t.Fatal("routine previews repeated opening context")
	}
	o.Continuity = true
	out := turn(t, o, "preview")
	for _, want := range []string{"Use past tense.", "小遠", "Which river?", "Day 3", "on the bridge", "Ending 0037", "He had three books."} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %s from %s", want, out)
		}
	}
	if strings.Contains(out, "Old plot") || strings.Contains(out, "Little Li") {
		t.Fatal(out)
	}
	if _, err := os.Stat(o.Work + "/0038/drafting.start"); !os.IsNotExist(err) {
		t.Fatal("reviewer started the drafting clock")
	}
}

// TestPreview checks that the reviewer can spot recurring new terms before a draft exists.
func TestPreview(t *testing.T) {
	o := fixture(t)
	replaceSource(t, "0037", "# Source\n\n小遠，夢幻谷。\n\n夢幻谷。\n\n夢幻谷。\n\n小遠。\n\n小遠。")
	o.Entry, o.Limit = "0037", 1
	run(t, o, "preview", "prepare", true)
	turn(t, o, "prepare")
	got := turn(t, o, "preview")
	if !strings.Contains(got, "0037") || !strings.Contains(got, "夢幻谷 (3 blocks, first 1)") || strings.Contains(got, "小遠 (") || strings.Count(got, "blocks, first") != 1 {
		t.Fatalf("unhelpful terminology preview: %s", got)
	}
	put(t, o.Work+"/0037/source.md", "# Changed\n\n變更。")
	run(t, o, "preview", "changed reference", true)
}

// TestPreviewGroup keeps repeated words in one paragraph out of the suggestions.
func TestPreviewGroup(t *testing.T) {
	o := fixture(t)
	replaceSource(t, "0038", "# Source\n\n廣州廣州廣州。")
	for _, id := range []string{"0037", "0038"} {
		o.Entry = id
		turn(t, o, "prepare")
	}
	o.Entry, o.Limit = "0037", 2
	got := turn(t, o, "preview")
	if !strings.Contains(got, "0037") || !strings.Contains(got, "0038") || strings.Contains(got, "廣州 (") {
		t.Fatalf("unexpected group preview: %s", got)
	}
}

// TestPreviewRecent filters common prose seen in an earlier frozen source.
func TestPreviewRecent(t *testing.T) {
	o := fixture(t)
	replaceSource(t, "0038", "# Source\n\n跑了，木王爺。\n\n跑了，木王爺！\n\n跑了，木王爺？")
	o.Limit = 1
	for _, id := range []string{"0037", "0038"} {
		o.Entry = id
		turn(t, o, "prepare")
	}
	got := turn(t, o, "preview")
	if !strings.Contains(got, "木王爺 (3") || strings.Contains(got, "跑了 (") {
		t.Fatalf("recent language repeated: %s", got)
	}
}

// TestPreviewAcrossEntries catches names used once per entry while omitting
// ordinary repeats within a single block and terms already under discussion.
func TestPreviewAcrossEntries(t *testing.T) {
	o := fixture(t)
	replaceSource(t, "0037", "# First\n\n小遠，夢幻谷，廣州廣州。\n\n《洛陽古墓博物館》。")
	replaceSource(t, "0038", "# Next\n\n夢幻谷，小遠。\n\n《洛陽古墓博物館》。")
	for _, id := range []string{"0037", "0038"} {
		o.Entry = id
		turn(t, o, "prepare")
	}
	o.Entry, o.Limit, o.Role = "0037", 2, "translator"
	got := turn(t, o, "preview")
	if !strings.Contains(got, "夢幻谷 (2 entries, first 0037 #1)") ||
		!strings.Contains(got, "洛陽古墓博物館 (2 entries, first 0037 #2)") ||
		strings.Contains(got, "小遠 (") || strings.Contains(got, "廣州 (") {
		t.Fatal(got)
	}
	put(t, o.Work+"/provisional/0037.md", "| 夢幻谷 | Dream Valley | place |\n| 鈴鐺 | Little Bell | name |")
	for _, got := range []string{turn(t, o, "preview"), turn(t, o, "next")} {
		if !strings.Contains(got, "Provisional") || !strings.Contains(got, "Dream Valley") ||
			strings.Contains(got, "Little Bell") || strings.Contains(got, "夢幻谷 (") {
			t.Fatal(got)
		}
	}
}

// TestProvisionalScope binds local advice to the first unpublished entry.
// Advice may change without creating a finding or invalidating a review.
func TestProvisionalScope(t *testing.T) {
	o := fixture(t)
	replacePinned(t, "0037/en.md", "# Run\n\nLittle Yuan ran.\n\nHe had three books.")
	o.Entry, o.Role = "0038", "translator"
	turn(t, o, "prepare")
	put(t, o.Work+"/provisional/0037.md", "| 跑了 | sprinted | stale |")
	put(t, o.Work+"/provisional/0038.md", "| 跑了 | dashed | provisional |")
	got := turn(t, o, "next")
	if strings.Contains(got, "sprinted") || !strings.Contains(got, "dashed") {
		t.Fatal(got)
	}
	put(t, o.Work+"/0038/en.md", "# Run\n\nLittle Yuan ran.\n\nHe had three books.")
	turn(t, o, "submit")
	if got := turn(t, o, "validate"); strings.Contains(got, "dashed") {
		t.Fatal(got)
	}
}

// TestGlossaryBeforeDraft exposes ambiguous mappings before either reader starts.
func TestGlossaryBeforeDraft(t *testing.T) {
	o := fixture(t)
	o.Entry, o.Role, o.Limit = "0037", "translator", 1
	turn(t, o, "prepare")
	for _, path := range []string{o.Work + "/provisional/0037.md", o.Book + "/glossary.md"} {
		put(t, path, "| 小遠, 阿遠 | Yuan | name |")
		for _, op := range []string{"next", "preview"} {
			run(t, o, op, "ambiguous mapping", true)
		}
		put(t, path, "")
	}
}

// TestPreviewWrappedBlock keeps paragraph numbers stable across Markdown line wraps.
func TestPreviewWrappedBlock(t *testing.T) {
	o := fixture(t)
	replaceSource(t, "0037", "# First\n\n小遠跑了，\n停下。\n\n《洛陽古墓博物館》。")
	replaceSource(t, "0038", "# Next\n\n《洛陽古墓博物館》。")
	for _, id := range []string{"0037", "0038"} {
		o.Entry = id
		turn(t, o, "prepare")
	}
	o.Entry, o.Limit = "0037", 2
	run(t, o, "preview", "洛陽古墓博物館 (2 entries, first 0037 #2)", false)
}

// TestProvisionalOverlap shows the full name even when an existing nickname
// or usage alias in the book glossary overlaps it.
func TestProvisionalOverlap(t *testing.T) {
	o := fixture(t)
	o.Entry, o.Role = "0037", "translator"
	replaceSource(t, o.Entry, "# First\n\n李小遠回來了。")
	put(t, o.Work+"/provisional/0037.md", "| 李小遠 | Li Xiaoyuan | full name |")
	turn(t, o, "prepare")
	got := turn(t, o, "next")
	if !strings.Contains(got, "Little Yuan") || !strings.Contains(got, "Li Xiaoyuan") {
		t.Fatal(got)
	}
}
