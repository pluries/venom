//go:build playwright

package web

import (
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ovh/venom"
)

// Real-browser test of spec 023 (SC-001): what web.report hands to the HTML report, taken from a real page.
// Run it as web_playwright_test.go says: go test -tags playwright ./executors/web/... -run TestPlaywright_report

func TestPlaywright_report(t *testing.T) {
	page := dataURL(`<title>Tasks</title><h1>Tasks</h1><button id="b">Add</button>`)
	missing := action(map[string]interface{}{"click": map[string]interface{}{"find": findCSS("#missing"), "syncTimeout": 1}})
	ctx := openBrowser(t, map[string]any{"report": []string{"snapshot", "screenshot", "trace"}})

	got, err := Executor{}.Run(ctx, navigateTo(page))
	require.NoError(t, err)
	res, ok := got.(*Result)
	require.True(t, ok)
	attached := res.Attachments()
	require.Len(t, attached, 2, "a step that passes has the tree and the picture, and no trace link")

	assert.Equal(t, "snapshot", attached[0].Name)
	assert.Contains(t, attached[0].Data, `heading "Tasks"`)
	assert.Contains(t, attached[0].Data, `button "Add"`)

	assert.Equal(t, "screenshot", attached[1].Name)
	assert.Equal(t, venom.AttachmentImage, attached[1].Kind)
	png, err := base64.StdEncoding.DecodeString(attached[1].Data)
	require.NoError(t, err)
	require.Greater(t, len(png), 8)
	assert.Equal(t, "\x89PNG\r\n\x1a\n", string(png[:8]))

	_, err = Executor{}.Run(ctx, missing)
	require.Error(t, err)
	failed := attachmentsOfError(t, err)
	require.Len(t, failed, 3, "a failed step has the tree, the picture and the trace link")
	assert.Equal(t, []string{"snapshot", "screenshot", "trace"}, []string{failed[0].Name, failed[1].Name, failed[2].Name})
	assert.Contains(t, failed[2].Data, "page.trace.zip")
	assert.FileExists(t, "page.trace.zip")
	assert.Contains(t, zipEntry(t, "page.trace.zip", "trace.trace"), "#missing")
}
