package sanitize

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRichTextPolicyStripsScript(t *testing.T) {
	p := RichTextPolicy()
	tests := map[string]string{
		`<p>ok</p><script>alert(1)</script>`:                       `<p>ok</p>`,
		`<img src="x" onerror="alert(1)">`:                         `<img src="x">`,
		`<a href="javascript:alert(1)">x</a>`:                      `x`,
		`<p class="fixed inset-0">x</p>`:                           `<p>x</p>`,
		`<span style="position: fixed">x</span>`:                   `<span>x</span>`,
		`<span style="color: url(javascript:x)">x</span>`:          `<span>x</span>`,
		`<iframe src="https://example.com"></iframe>ok`:            `ok`,
		`<span data-mention="everyone">x</span>`:                   `<span>x</span>`,
		`<li role="button" aria-checked="yes" tabindex="3">x</li>`: `<li>x</li>`,
		`<img src="data:text/html;base64,PHNjcmlwdD4=">ok`:         `ok`,
		`<pre data-language="go onload=x">x</pre>`:                 `<pre>x</pre>`,
	}

	for input, want := range tests {
		assert.Equal(t, want, p.Sanitize(input), input)
	}
}

func TestRichTextPolicyKeepsEditorFormatting(t *testing.T) {
	p := RichTextPolicy()
	tests := []string{
		`<p class="ql-align-center">x</p>`,
		`<p class="ql-indent-2 ql-align-right">x</p>`,
		`<pre class="ql-syntax">x</pre>`,
		`<pre data-language="c++">x</pre>`,
		`<h1>x</h1><hr><h6>x</h6>`,
		`<a href="/projects/1" rel="nofollow">x</a>`,
		`<ol><li class="ql-indent-1">x</li></ol>`,
		`<h2>x</h2><blockquote>x</blockquote>`,
		`<p style="text-align: center">x</p><h2 style="text-align: justify">x</h2>`,
		`<p style="padding-inline-start: 80px; text-align: right">x</p>`,
		`<ul><li style="text-align: center; padding-inline-start: 40px" value="1">x</li></ul>`,
		`<p><strong>b</strong><em>i</em><u>u</u><s>s</s><sub>1</sub><sup>2</sup></p>`,
		`<span style="color: rgb(230, 0, 0)">x</span>`,
		`<strong style="background-color: rgb(255, 255, 0)">x</strong>`,
		`<img src="data:image/png;base64,iVBORw0KGgo=">`,
		`<p><span style="white-space: pre-wrap">a  b</span><code style="white-space: pre-wrap">c</code></p>`,
		`<p dir="rtl"><b><strong style="white-space: pre-wrap">x</strong></b></p>`,
		`<ul><li value="1">one<ul><li value="1">nested</li></ul></li></ul>`,
		`<ul><li role="checkbox" tabindex="-1" aria-checked="true" value="1">done</li><li role="checkbox" tabindex="-1" aria-checked="false" value="2">todo</li></ul>`,
		`<pre>line 1<br>  line 2</pre>`,
		`<p><span data-mention="0f8fad5b-d9cb-469f-a165-70867728950e">@Sam</span></p>`,
		`<img src="/api/projects/0f8fad5b-d9cb-469f-a165-70867728950e/images/7c9e6679-7425-40de-944b-e07fc1f90ae7" alt="Login screen">`,
		`<span style="color: rgb(220, 38, 38); background-color: rgba(250, 204, 21, 0.4); white-space: pre-wrap">x</span>`,
		`<u><span style="background-color: rgba(34, 197, 94, 0.3); white-space: pre-wrap">x</span></u>`,
		`<table><tbody><tr><th><p>a</p></th></tr><tr><td colspan="2" rowspan="2"><p><br></p></td></tr></tbody></table>`,
	}

	for _, input := range tests {
		assert.Equal(t, input, p.Sanitize(input), input)
	}
}

// the work item editor marks its output with classes and attributes that only matter while editing
func TestRichTextPolicyCleansWorkItemEditorOutput(t *testing.T) {
	p := RichTextPolicy()

	got := p.Sanitize(`<pre spellcheck="false"><span class="line-through" style="white-space: pre-wrap;">x</span></pre>` +
		`<span style="white-space: nowrap">y</span>`)

	assert.Equal(t, `<pre><span style="white-space: pre-wrap">x</span></pre><span>y</span>`, got)
}

func TestRichTextPolicyRejectsOtherBlockStyles(t *testing.T) {
	p := RichTextPolicy()
	tests := map[string]string{
		`<p style="text-align: expression(alert(1))">x</p>`:        `<p>x</p>`,
		`<p style="padding-inline-start: 999px">x</p>`:             `<p>x</p>`,
		`<p style="padding-inline-start: 80px; float: left">x</p>`: `<p style="padding-inline-start: 80px">x</p>`,
		`<span style="text-align: center">x</span>`:                `<span>x</span>`,
	}

	for input, want := range tests {
		assert.Equal(t, want, p.Sanitize(input), input)
	}
}
