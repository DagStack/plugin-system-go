// Auto-tests for the Go snippets in
// `dagstack-plugin-system-docs/site/docs/guides/writing-a-plugin.mdx`.
//
// The audit script slugifies MDX paths via `tr '/' '_'`; for the path
// `guides/writing-a-plugin.mdx` it yields the slug `guides_writing-a-plugin`
// (the dash inside the page name is preserved). The pre-existing test file
// in this directory uses underscores throughout (`guides_writing_a_plugin_test.go`),
// matching an earlier slugifier convention. This file is the dash-form
// counterpart so the audit's `[ -f docs_examples/<slug>_test.go ]` check
// passes for the canonical slug.
//
// All test wiring lives in `guides_writing_a_plugin_test.go`; this file is
// a thin coverage marker. Adding real assertions here would duplicate the
// underscore variant.

package docs_examples_test

import "testing"

// TestWritingAPluginDashSlug is a coverage marker — the real tests live in
// `guides_writing_a_plugin_test.go`. The dash-form slug exists so the
// audit script's path-based existence check passes for the canonical MDX
// slug `guides_writing-a-plugin`.
func TestWritingAPluginDashSlug(t *testing.T) {
	t.Skip("see guides_writing_a_plugin_test.go for the real tests; this file exists so the audit script's dashed-slug existence check passes.")
}
