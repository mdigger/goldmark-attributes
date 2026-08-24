package attributes

import (
	"bytes"
	"testing"

	"github.com/yuin/goldmark"
)

// TestAttributeLineMustBeAlone verifies that a line is only consumed as a
// block attribute list when nothing but whitespace follows the closing
// brace. A line with trailing text is regular paragraph text; before the
// fix the trailing text was silently dropped.
func TestAttributeLineMustBeAlone(t *testing.T) {
	md := goldmark.New(Enable)
	cases := []struct {
		name   string
		source string
		want   string
	}{
		{
			name:   "attribute line alone attaches to the paragraph",
			source: "Paragraph.\n{.foo}\n",
			want:   "<p class=\"foo\">Paragraph.</p>\n",
		},
		{
			name:   "trailing text keeps the whole line as text",
			source: "Paragraph.\n{.foo} more text\n",
			want:   "<p>Paragraph.\n{.foo} more text</p>\n",
		},
		{
			name:   "standalone line with trailing text stays text",
			source: "{ .foo } some text\n",
			want:   "<p>{ .foo } some text</p>\n",
		},
	}
	for _, c := range cases {
		var buf bytes.Buffer
		if err := md.Convert([]byte(c.source), &buf); err != nil {
			t.Fatalf("%s: convert: %v", c.name, err)
		}
		if got := buf.String(); got != c.want {
			t.Errorf("%s:\n got  %q\n want %q", c.name, got, c.want)
		}
	}
}
