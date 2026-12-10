package richtext

import "testing"

func TestExtractFirstImageURL(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{
			name:    "empty content",
			content: "   ",
			want:    "",
		},
		{
			name:    "markdown image",
			content: "Intro\n![poster](https://img.example.com/poster.jpg \"Poster\")\nMore text",
			want:    "https://img.example.com/poster.jpg",
		},
		{
			name:    "markdown angle bracket image",
			content: "![poster](<https://img.example.com/poster-2.png>)",
			want:    "https://img.example.com/poster-2.png",
		},
		{
			name:    "bbcode image",
			content: "[img]https://cdn.example.com/cover.webp[/img]\n[img]https://cdn.example.com/screen.jpg[/img]",
			want:    "https://cdn.example.com/cover.webp",
		},
		{
			name:    "bbcode image with dimensions",
			content: "[IMG=400x600] /api/public/cover.jpg [/IMG]",
			want:    "/api/public/cover.jpg",
		},
		{
			name:    "html img tag",
			content: `<p><img alt="cover" src="https://img.example.com/html.jpg" /></p>`,
			want:    "https://img.example.com/html.jpg",
		},
		{
			name:    "picks earliest valid image across syntaxes",
			content: "[img]javascript:alert(1)[/img]\n[img]//evil.example/a.jpg[/img]\n![first](https://img.example.com/first.jpg)\n[img]https://img.example.com/second.jpg[/img]",
			want:    "https://img.example.com/first.jpg",
		},
		{
			name:    "rejects unsafe schemes",
			content: "![bad](data:image/png;base64,AAAA) <img src=\"javascript:evil()\">",
			want:    "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ExtractFirstImageURL(tt.content); got != tt.want {
				t.Fatalf("ExtractFirstImageURL() = %q, want %q", got, tt.want)
			}
		})
	}
}
