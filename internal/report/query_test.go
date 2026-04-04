package report

import (
	"strings"
	"testing"
	"github.com/mojek/aw-cli/internal/api"
)

func TestBuildQueryBasic(t *testing.T) {
	q := BuildQuery("pop-os", nil)
	if !strings.Contains(q, `find_bucket("aw-watcher-window_pop-os")`) { t.Error("missing window bucket") }
	if !strings.Contains(q, `find_bucket("aw-watcher-afk_pop-os")`) { t.Error("missing afk bucket") }
	if !strings.Contains(q, "filter_period_intersect") { t.Error("missing afk filter") }
	if !strings.Contains(q, "cat_events") { t.Error("missing cat_events") }
	if !strings.Contains(q, "RETURN") { t.Error("missing RETURN") }
}

func TestBuildQueryWithCategories(t *testing.T) {
	cats := []api.CategoryClass{{Name: []string{"Work", "Coding"}, Rule: api.CategoryRule{Type: "regex", Regex: "vscode|terminal"}}}
	q := BuildQuery("pop-os", cats)
	if !strings.Contains(q, "categorize") { t.Error("missing categorize call") }
	if !strings.Contains(q, "Work") { t.Error("missing category name in query") }
}

func TestBuildQueryCategoryFilter(t *testing.T) {
	q := BuildQueryFiltered("pop-os", nil, "Work > Programming")
	if !strings.Contains(q, `filter_keyvals`) { t.Error("missing category filter") }
	if !strings.Contains(q, `$category`) { t.Error("missing $category key in filter") }
}
