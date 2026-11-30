package feed

import (
	"testing"
)

func TestNormalizeFeedURL(t *testing.T) {
	cases := map[string]string{
		"https://github.com/puppet680/cms-config/blob/main/full_status.json": "https://raw.githubusercontent.com/puppet680/cms-config/main/full_status.json",
		"https://github.com/looomix/box/raw/main/20260610.json":              "https://raw.githubusercontent.com/looomix/box/main/20260610.json",
		"https://raw.githubusercontent.com/a/b/main/x.json":                  "https://raw.githubusercontent.com/a/b/main/x.json",
		"https://github.com/a/b/tree/main":                                   "https://github.com/a/b/tree/main",
	}
	for in, want := range cases {
		if got := normalizeFeedURL(in); got != want {
			t.Errorf("normalizeFeedURL(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseCommaList(t *testing.T) {
	body := "# comment\n测试站,https://example.com/api.php/provide/vod\n另一站|https://other.com/api.php/provide/vod\n"
	got := Parse([]byte(body))
	if len(got) != 2 {
		t.Fatalf("Parse comma list = %d sources, want 2: %+v", len(got), got)
	}
	if got[0].Name != "测试站" || got[0].API != "https://example.com/api.php/provide/vod" {
		t.Fatalf("first source = %+v", got[0])
	}
}

func TestParseStringBooleanDisabled(t *testing.T) {
	body := `[{"name":"one","url":"https://a.com/api.php/provide/vod","isEnabled":"false"},{"name":"two","url":"https://b.com/api.php/provide/vod","enabled":1}]`
	got := Parse([]byte(body))
	if len(got) != 1 || got[0].Name != "two" {
		t.Fatalf("string boolean parse = %+v, want only 'two'", got)
	}
}

func TestGroupFor(t *testing.T) {
	cases := map[string]string{
		"麻豆 - NSFW": "成人",
		"AIvin":     "成人",
		"动漫花园":      "动漫",
		"体育直播":      "体育",
		"普通影视":      "综合",
	}
	for name, want := range cases {
		if got := GroupFor(name); got != want {
			t.Errorf("GroupFor(%q) = %q, want %q", name, got, want)
		}
	}
}
