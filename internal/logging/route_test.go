package logging

import (
	"testing"
)

func routeLevels(routes []fileRoute) map[string]map[string]bool {
	out := map[string]map[string]bool{}
	for _, rt := range routes {
		out[rt.Prefix] = rt.Levels
	}
	return out
}

func TestParseRoutesDefaultApp(t *testing.T) {
	routes, err := parseRoutes("", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(routes) != 1 || routes[0].Prefix != "app" {
		t.Fatalf("got %+v, want single app route", routes)
	}
	for _, lv := range levelNames {
		if !routes[0].Levels[lv] {
			t.Errorf("app missing level %s", lv)
		}
	}
}

func TestParseRoutesSplitError(t *testing.T) {
	routes, err := parseRoutes("error", "")
	if err != nil {
		t.Fatal(err)
	}
	got := routeLevels(routes)
	if !got["error"]["error"] || len(got["error"]) != 1 {
		t.Fatalf("error route = %+v", got["error"])
	}
	if got["app"]["error"] {
		t.Fatal("error should not be in app")
	}
	for _, lv := range []string{"debug", "info", "warn"} {
		if !got["app"][lv] {
			t.Errorf("app missing %s", lv)
		}
	}
}

func TestParseRoutesSplitErrorMergeDebugInfo(t *testing.T) {
	routes, err := parseRoutes("error", "debug,info")
	if err != nil {
		t.Fatal(err)
	}
	got := routeLevels(routes)
	if got["warn"] != nil {
		t.Fatal("warn should not have its own file")
	}
	for _, levels := range got {
		if levels["warn"] {
			t.Fatal("warn should not be written to any file")
		}
	}
	if !got["error"]["error"] || !got["app"]["debug"] || !got["app"]["info"] {
		t.Fatalf("unexpected routes: %+v", got)
	}
}

func TestParseRoutesAutoPrefix(t *testing.T) {
	routes, err := parseRoutes("", "debug,info|warn,error")
	if err != nil {
		t.Fatal(err)
	}
	got := routeLevels(routes)
	if !got["app"]["debug"] || !got["app"]["info"] {
		t.Fatalf("app = %+v", got["app"])
	}
	if !got["app2"]["warn"] || !got["app2"]["error"] {
		t.Fatalf("app2 = %+v", got["app2"])
	}
}

func TestParseRoutesCustomPrefix(t *testing.T) {
	routes, err := parseRoutes("", "error:error,warn|app:debug,info")
	if err != nil {
		t.Fatal(err)
	}
	got := routeLevels(routes)
	if !got["error"]["error"] || !got["error"]["warn"] {
		t.Fatalf("error = %+v", got["error"])
	}
	if !got["app"]["debug"] || !got["app"]["info"] {
		t.Fatalf("app = %+v", got["app"])
	}
}

func TestParseRoutesErrors(t *testing.T) {
	cases := []struct {
		split, merge string
	}{
		{"error", "error"},
		{"", "app:debug|app:info"},
		{"", "trace"},
		{"fatal", ""},
		{"error,error", ""},
		{"", "debug|"},
		{"", "bad prefix:info"},
	}
	for _, c := range cases {
		if _, err := parseRoutes(c.split, c.merge); err == nil {
			t.Errorf("parseRoutes(%q, %q) want error", c.split, c.merge)
		}
	}
}
