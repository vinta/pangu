package pangu_test

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/vinta/pangu/v4"
)

type spaceTextCase struct {
	input, want string
}

func testSpaceText(t *testing.T, cases []spaceTextCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			if got := pangu.SpaceText(tc.input); got != tc.want {
				t.Errorf("SpaceText(%q)\n got: %q\nwant: %q", tc.input, got, tc.want)
			}
		})
	}
}

// testSpaceTextFails ports vitest's it.fails: it passes while any case still fails, and fails once they all pass, so a fixed FIXME gets noticed.
func testSpaceTextFails(t *testing.T, cases []spaceTextCase) {
	t.Helper()
	for _, tc := range cases {
		if pangu.SpaceText(tc.input) != tc.want {
			return
		}
	}
	t.Error("every case passes now: switch to testSpaceText and drop the FIXME")
}

func TestSpaceText(t *testing.T) {
	testSpaceText(t, []spaceTextCase{
		{"聽說Hadoop工程師睡不著的時候都會MapReduce羊", "聽說 Hadoop 工程師睡不著的時候都會 MapReduce 羊"},
		{"遇到了一個問題，決定用 thread 來解決，嗯，在現有我兩個問了題", "遇到了一個問題，決定用 thread 來解決，嗯，在現有我兩個問了題"},
	})
}

// Formatter contract: a second pass never changes the output, so format-then-check always passes
func TestSpaceTextIdempotent(t *testing.T) {
	for _, text := range []string{"\"字+\"", "\"字|\"", "你好\"字+\"世界", "多行\"字+\"\n下行\"字|\"", "聽說Hadoop工程師睡不著的時候都會MapReduce羊"} {
		t.Run(text, func(t *testing.T) {
			once := pangu.SpaceText(text)
			if twice := pangu.SpaceText(once); twice != once {
				t.Errorf("SpaceText(%q)\n got: %q\nwant: %q", once, twice, once)
			}
			if !pangu.HasProperSpacing(once) {
				t.Errorf("HasProperSpacing(%q) = false, want true", once)
			}
		})
	}
}

// Synthetic regex-boundary cases, expected outputs from pangu.js: two matches of one lookaround rule share a character, which a port that captures the lookaround would skip
func TestSpaceTextSharedCharacter(t *testing.T) {
	testSpaceText(t, []spaceTextCase{
		{"中!中!中", "中! 中! 中"},
		{"中~中~a", "中~ 中~ a"},
		{"中.中.中", "中. 中. 中"},
		{"a|中|b", "a | 中 | b"},
		{"中+中+中", "中 + 中 + 中"},
		{"中·中·中", "中・中・中"},
		{"中a中b中", "中 a 中 b 中"},
		{"中:)中:)中", "中 :) 中 :) 中"},
		{"中:(中:(中)", "中 :( 中:(中)"},
		{"中:P中:Pa", "中 :P 中: Pa"},
	})
}

// Synthetic input. Comparing two sizes instead of setting a time limit keeps the result the same on a slow machine and with -race, which is about 20 times slower here.
// On an input 32 times as long, linear matching takes 30 to 130 times as long, since regexp moves to a slower engine on long input, and quadratic matching about 1,000 times
func TestSpaceTextLongRun(t *testing.T) {
	const size, growth, maxSlowdown = 1_000, 32, 300
	r := strings.Repeat
	for name, text := range map[string]func(n int) string{
		"closing parentheses after a URL":         func(n int) string { return "中https://a" + r(")", n) },
		"periods inside a URL":                    func(n int) string { return "中https://a" + r(".", n) + "a" },
		"punctuation and parentheses after a URL": func(n int) string { return "中https://a" + r(".)", n/2) },
		"URLs after a letter":                     func(n int) string { return "中" + r("ahttps://a", n/10) },
		"semicolons":                              func(n int) string { return "中" + r(";", n) },
		"periods":                                 func(n int) string { return "中" + r(".", n) },
		"spaces in an unclosed tag":               func(n int) string { return "中<a" + r(" ", n) },
		"unclosed tags":                           func(n int) string { return "中" + r("<a ", n/3) },
		"letters":                                 func(n int) string { return "中" + r("a", n) },
		"letters around a hyphen":                 func(n int) string { return "中 " + r("a", n/2) + "-" + r("a", n/2) + "_" },
		"compound words and pluses":               func(n int) string { return "中+" + r("a-b+", n/4) },
		"absolute file path":                      func(n int) string { return "中 " + r("/home", n/5) },
		"relative file path":                      func(n int) string { return "中 " + r("src/", n/4) },
		"spaces after a straight quote":           func(n int) string { return "中\"" + r(" ", n) },
		"spaces after a curly quote":              func(n int) string { return "中”" + r(" ", n) },
		"spaces inside straight quotes":           func(n int) string { return "中\"a" + r(" ", n) + "a\"" },
		"spaces inside curly quotes":              func(n int) string { return "中”a" + r(" ", n) + "a”" },
		"spaces after a bracket":                  func(n int) string { return "中a(" + r(" ", n) },
		"spaces inside brackets":                  func(n int) string { return "中(a" + r(" ", n) + "a)" },
	} {
		t.Run(name, func(t *testing.T) {
			elapsed := func(input string) time.Duration {
				startedAt := time.Now()
				pangu.SpaceText(input)
				return time.Since(startedAt)
			}
			shortText, longText := text(size), text(size*growth)
			short, long := time.Duration(math.MaxInt64), time.Duration(math.MaxInt64)
			for range 5 {
				short = min(short, elapsed(shortText))
			}
			// A busy machine can slow several long runs in a row, so only 10 slow ones fail
			for range 10 {
				long = min(long, elapsed(longText))
				if long <= maxSlowdown*short {
					return
				}
			}
			t.Errorf("SpaceText took %v on %d characters and %v on %d, want at most %d times as long", short, size, long, size*growth, maxSlowdown)
		})
	}
}

// Synthetic input, one line per placeholder. Each line also holds the content that restoring would copy into it
func TestSpaceTextPlaceholder(t *testing.T) {
	testSpaceText(t, []spaceTextCase{
		{"用`Hadoop`工程師\ue000BACKTICK_CONTENT_0\ue001", "用`Hadoop`工程師\ue000BACKTICK_CONTENT_0\ue001"},
		{"用<b class=\"a\">工程師\ue002HTML_TAG_PLACEHOLDER_0\ue003", "用<b class=\"a\">工程師\ue002HTML_TAG_PLACEHOLDER_0\ue003"},
		{"用<div>工程師\ue004HTML_TAG_MENTION_0\ue005", "用<div>工程師\ue004HTML_TAG_MENTION_0\ue005"},
		{"用'工程師'Hadoop\ue006SINGLE_QUOTE_CJK_PLACEHOLDER_0\ue007", "用'工程師'Hadoop\ue006SINGLE_QUOTE_CJK_PLACEHOLDER_0\ue007"},
		{"用GPT-5工程師\ue008COMPOUND_WORD_PLACEHOLDER_0\ue009", "用GPT-5工程師\ue008COMPOUND_WORD_PLACEHOLDER_0\ue009"},
		{"用https://a.b 工程師\ue00aHTTP_URL_PLACEHOLDER_0\ue00b", "用https://a.b 工程師\ue00aHTTP_URL_PLACEHOLDER_0\ue00b"},
	})
}

// Synthetic input, private use characters as an icon font has them, and an attribute value that holds a placeholder SpaceText made itself
func TestSpaceTextPrivateUse(t *testing.T) {
	testSpaceText(t, []spaceTextCase{
		{"\ue000聽說Hadoop工程師", "\ue000聽說 Hadoop 工程師"},
		{"\ue000A1\ue001聽說Hadoop工程師", "\ue000A1\ue001聽說 Hadoop 工程師"},
		{"<a title=\"用`Hadoop`的Spark工程師\">", "<a title=\"用`Hadoop`的Spark工程師\">"},
		{"<a title=\"用`Hadoop`的Spark工程師\">用`Hadoop`的Spark工程師</a>", "<a title=\"用`Hadoop`的Spark工程師\">用 `Hadoop` 的 Spark 工程師</a>"},
	})
}

// Synthetic regex-boundary cases, expected outputs from pangu.js: a scheme after a letter or digit does not start a URL, so its text still gets spacing
func TestSpaceTextURLBoundary(t *testing.T) {
	testSpaceText(t, []spaceTextCase{
		{"中xhttps://a.b;中文", "中 xhttps://a.b; 中文"},
		{"中_https://a.b;中文", "中_https://a.b;中文"},
		{"xhttps://a.b;中https://a.b;中", "xhttps://a.b; 中 https://a.b;中"},
	})
}

func TestHasProperSpacing(t *testing.T) {
	for text, want := range map[string]bool{
		"♫ 每條大街小巷，每個工程師的嘴裡，見面第一句話，就是不要在過年前 Deploy ♫": true,
		"♫每條大街小巷，每個工程師的嘴裡，見面第一句話，就是不要在過年前Deploy♫":    false,
	} {
		t.Run(text, func(t *testing.T) {
			if got := pangu.HasProperSpacing(text); got != want {
				t.Errorf("HasProperSpacing(%q) = %v, want %v", text, got, want)
			}
		})
	}
}

func BenchmarkSpaceText(b *testing.B) {
	text := "聽說Hadoop工程師睡不著的時候都會MapReduce羊，前面.後面(test)後面「Let's Party!」價格$100元，使用Python.py檔案#TIL"
	for b.Loop() {
		pangu.SpaceText(text)
	}
}
