package github

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
)

// what GitHub renders for a typical issue, as the API gives it
const githubBody = `<h2 dir="auto"><a id="user-content-steps" class="anchor" aria-label="Permalink: Steps" href="#steps"><svg class="octicon octicon-link" viewBox="0 0 16 16" width="16" height="16"><path d="M7.775"></path></svg></a>Steps</h2>
<ol dir="auto">
<li>Open <a href="/acme/widgets/issues/3" class="issue-link js-issue-link" data-hovercard-type="issue">#3</a></li>
<li>Save with <g-emoji class="g-emoji" alias="rocket">🚀</g-emoji></li>
</ol>
<ul class="contains-task-list">
<li class="task-list-item"><input type="checkbox" id="" disabled class="task-list-item-checkbox" checked> reproduced</li>
<li class="task-list-item"><input type="checkbox" id="" disabled class="task-list-item-checkbox"> fixed</li>
</ul>
<div class="highlight highlight-source-go notranslate position-relative overflow-auto" dir="auto"><pre><span class="pl-k">func</span> main() {}</pre><div class="zeroclipboard-container"><clipboard-copy aria-label="Copy" class="ClipboardButton" value="func main() {}"></clipboard-copy></div></div>
<table role="table"><thead><tr><th>Name</th><th>Value</th></tr></thead><tbody><tr><td>a</td><td>1</td></tr></tbody></table>
<details><summary>Logs</summary><p>boom</p></details>
<p dir="auto"><a target="_blank" rel="noopener noreferrer" href="https://github.com/user-attachments/assets/1"><img src="https://github.com/user-attachments/assets/1" alt="shot" style="max-width: 100%;"></a> and <img src="javascript:alert(1)" alt="bad" onerror="alert(1)"></p>`

func TestGitHubBodyIsKeptThroughTheSanitizer(t *testing.T) {
	stored := sanitize.RichTextPolicy().Sanitize(portableHTML(githubBody, "https://github.com"))

	for _, kept := range []string{
		"<h2>Steps</h2>", "<ol>", `<a href="https://github.com/acme/widgets/issues/3" rel="nofollow">#3</a>`,
		"🚀", "☑ reproduced", "☐ fixed", "<pre>", "func", "<table>", "<th>Name</th>", "<td>1</td>",
		"<p><strong>Logs</strong></p>", "<p>boom</p>",
		`<a href="https://github.com/user-attachments/assets/1" rel="nofollow">shot</a>`,
	} {
		assert.Contains(t, stored, kept)
	}
	for _, gone := range []string{
		"svg", "clipboard-copy", "zeroclipboard", "<input", "g-emoji", "<details", "<img", "javascript:", "onerror", "<script",
	} {
		assert.NotContains(t, stored, gone)
	}
}

func TestGitHubImagesLeftForCopyingSurviveTheSanitizer(t *testing.T) {
	images, kept := imagesOf(githubBody, "https://github.com")
	assert.Equal(t, 1, kept, "only the image GitHub holds is one to copy, and the unsafe one is not")

	stored := sanitize.RichTextPolicy().Sanitize(images)
	assert.Contains(t, stored, `<img src="https://github.com/user-attachments/assets/1" alt="shot"`)
}
