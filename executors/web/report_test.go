package web

import (
	"context"
	"encoding/base64"
	"errors"
	"io"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sirupsen/logrus"
	logtest "github.com/sirupsen/logrus/hooks/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ovh/venom"
)

// Unit tests of spec 023, on the fake seam: what the web executor hands to the engine for the HTML report. Their
// real-browser counterpart is in report_playwright_test.go.

const (
	treeCall = "AriaSnapshot page1"
	shotCall = "Screenshot page1"
)

var (
	treeAttachment = venom.Attachment{Name: "snapshot", Kind: venom.AttachmentText, MediaType: "text/plain", Data: ariaTree}
	shotAttachment = venom.Attachment{
		Name: "screenshot", Kind: venom.AttachmentImage, MediaType: "image/png",
		Data: base64.StdEncoding.EncodeToString([]byte("synthetic-png")),
	}
)

// reportFake is a session on a new fake with web.report set to what.
func reportFake(t *testing.T, what ...string) (*fakePW, context.Context) {
	t.Helper()
	pw := withFake(t)
	return pw, openFakeWith(t, pw, map[string]any{"report": what})
}

// reportRun is webRun without its check of the step's timing: a step on the fake can end inside one tick of the clock,
// which on Windows is longer than the step.
func reportRun(ctx context.Context, t *testing.T, step venom.TestStep) (Result, error) {
	t.Helper()
	got, err := Executor{}.Run(ctx, step)
	if err != nil {
		assert.Nil(t, got)
		return Result{}, err
	}
	res, isPtr := got.(*Result)
	require.Truef(t, isPtr, "want a *Result, got %T", got)
	return *res, nil
}

// attachmentsOfError is what the engine reads from a failed step.
func attachmentsOfError(t *testing.T, err error) []venom.Attachment {
	t.Helper()
	var a venom.Attacher
	require.True(t, errors.As(err, &a), "the error of a failed step hands over attachments: %v", err)
	return a.Attachments()
}

// US4-AS2: an unknown value is a setup error that names it and lists the three; no browser is started.
func TestReport_US4AS2_UnknownValue(t *testing.T) {
	pw := withFake(t)
	_, err := setupFake(t, map[string]any{"report": []string{"snapshot", "foo"}})
	require.EqualError(t, err, `invalid web.report value "foo" (must be snapshot, screenshot or trace)`)
	assert.Empty(t, pw.seen())
}

// US1-AS1: with snapshot, a step ends with the page's accessibility tree attached.
func TestReport_US1AS1_Snapshot(t *testing.T) {
	pw, ctx := reportFake(t, "snapshot")
	res, err := reportRun(ctx, t, venom.TestStep{})
	require.NoError(t, err)
	assert.Equal(t, []venom.Attachment{treeAttachment}, res.Attachments())
	assert.Equal(t, append(pageTail(), treeCall), pw.seen())
}

// US1-AS2: a failed step hands its snapshot over with its error, and the error text is the same as without the setting.
func TestReport_US1AS2_SnapshotOfAFailedStep(t *testing.T) {
	plainPW := withFake(t)
	plainCtx := openFakeWith(t, plainPW, nil)
	failGoClick(plainPW)
	_, plainErr := reportRun(plainCtx, t, goClick())
	require.Error(t, plainErr)
	_, isAttacher := plainErr.(venom.Attacher) //nolint:errorlint // the point is the dynamic type of the error as returned
	assert.False(t, isAttacher, "without the setting the error carries nothing")

	pw, ctx := reportFake(t, "snapshot")
	failGoClick(pw)
	_, err := reportRun(ctx, t, goClick())
	require.Error(t, err)
	assert.Equal(t, plainErr.Error(), err.Error())
	assert.ErrorIs(t, err, errStepFailure)
	assert.Equal(t, []venom.Attachment{treeAttachment}, attachmentsOfError(t, err))
}

// US2-AS1: with screenshot, a step ends with a PNG attached as base64; the order is always snapshot, screenshot.
func TestReport_US2AS1_Screenshot(t *testing.T) {
	pw, ctx := reportFake(t, "screenshot", "snapshot")
	res, err := reportRun(ctx, t, venom.TestStep{})
	require.NoError(t, err)
	assert.Equal(t, []venom.Attachment{treeAttachment, shotAttachment}, res.Attachments())
	assert.Equal(t, append(pageTail(), treeCall, shotCall), pw.seen())
}

// US2-AS2: while a dialog waits, nothing is captured, the step's result is what it was, and a warning says so.
func TestReport_US2AS2_DialogWaiting(t *testing.T) {
	pw, ctx := reportFake(t, "snapshot", "screenshot")
	pw.openDialog("alert")
	var res Result
	var err error
	logged := stderrOf(t, func() { res, err = reportRun(ctx, t, venom.TestStep{}) })
	require.NoError(t, err)
	assert.Empty(t, res.Attachments())
	assert.NotContains(t, pw.seen(), treeCall)
	assert.NotContains(t, pw.seen(), shotCall)
	assert.Contains(t, logged, "web - the report skips the snapshot and the screenshot while a dialog waits for an answer")
}

// FR-008: a capture that fails never fails the step: the attachment is left out and a warning is logged.
func TestReport_FR008_ACaptureThatFails(t *testing.T) {
	pw, ctx := reportFake(t, "snapshot", "screenshot")
	pw.errs[treeCall] = errors.New("synthetic capture failure")
	var res Result
	var err error
	logged := stderrOf(t, func() { res, err = reportRun(ctx, t, venom.TestStep{}) })
	require.NoError(t, err)
	assert.Equal(t, []venom.Attachment{shotAttachment}, res.Attachments(), "the screenshot is still taken")
	assert.Contains(t, logged, "web - the report could not take the snapshot, it is left out: synthetic capture failure")
}

// US3-AS1: with trace, a failed step hands over a link that names the file and the command that opens it.
func TestReport_US3AS1_TraceLink(t *testing.T) {
	pw, ctx := reportFake(t, "trace")
	failGoClick(pw)
	_, err := reportRun(ctx, t, goClick())
	require.Error(t, err)
	got := attachmentsOfError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "trace", got[0].Name)
	assert.Equal(t, venom.AttachmentLink, got[0].Kind)
	assert.Equal(t, "text/plain", got[0].MediaType)
	assert.Equal(t, tracePath(t)+"\ngo run github.com/mxschmitt/playwright-go/cmd/playwright@"+playwrightVersion+" show-trace "+tracePath(t), got[0].Data)
}

// US3-AS2: trace turns the recording on, as web.trace does.
func TestReport_US3AS2_TraceRecordsWithoutWebTrace(t *testing.T) {
	pw := withFake(t)
	t.Chdir(t.TempDir())
	ctx, err := setupFake(t, map[string]any{"report": []string{"trace"}})
	require.NoError(t, err)
	assert.Contains(t, pw.seen(), traceStart)
	require.NotNil(t, getWebCtx(ctx).tracing)
	pw.reset()
	failGoClick(pw)
	_, err = reportRun(ctx, t, goClick())
	require.Error(t, err)
	assert.Contains(t, tracingCalls(pw.seen()), traceSave(t))
}

// US3-AS3: a step that passes has no trace link, and its chunk is discarded as before.
func TestReport_US3AS3_NoLinkForAPassingStep(t *testing.T) {
	pw, ctx := reportFake(t, "trace")
	pw.reset()
	res, err := reportRun(ctx, t, venom.TestStep{})
	require.NoError(t, err)
	assert.Empty(t, res.Attachments())
	assert.NotContains(t, tracingCalls(pw.seen()), traceSave(t))
	assert.Contains(t, tracingCalls(pw.seen()), traceDiscard)
}

// US1-AS3 and NFR-001: without web.report no capture call is made and nothing is attached.
func TestReport_US1AS3_OffByDefault(t *testing.T) {
	for name, vars := range map[string]map[string]any{"unset": nil, "empty": {"report": []string{}}} {
		t.Run(name, func(t *testing.T) {
			pw := withFake(t)
			ctx := openFakeWith(t, pw, vars)
			res, err := reportRun(ctx, t, venom.TestStep{})
			require.NoError(t, err)
			assert.Empty(t, res.Attachments())
			assert.NotContains(t, pw.seen(), treeCall)
			assert.NotContains(t, pw.seen(), shotCall)
			assert.Equal(t, pageTail(), pw.seen())
		})
	}
}

// FR-001: in a real suite the engine hands a list variable over as one string, `["snapshot","screenshot"]`; the reader
// accepts that, a comma or space separated string and a real list, and names an unknown value without its brackets.
func TestReport_FR001_TheFormsOfTheList(t *testing.T) {
	both := reportConfig{snapshot: true, screenshot: true}
	for name, value := range map[string]any{
		"the string of a yaml list":  `["snapshot","screenshot"]`,
		"a comma separated string":   "snapshot, screenshot",
		"a space separated string":   "snapshot screenshot",
		"a go list":                  []string{"snapshot", "screenshot"},
		"a list of one joined value": []string{"[snapshot", "screenshot]"},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := readReport(webVarsCtx(map[string]any{"report": value}))
			require.NoError(t, err)
			assert.Equal(t, both, got)
		})
	}
	t.Run("an unknown value is named without brackets or quotes", func(t *testing.T) {
		_, err := readReport(webVarsCtx(map[string]any{"report": `["snapshot","foo"]`}))
		require.EqualError(t, err, `invalid web.report value "foo" (must be snapshot, screenshot or trace)`)
	})
}

// FR-008: a dialog the page opens while the snapshot is taken is left for the next step. The screenshot is not taken, and
// the dialog is not dismissed by it: two calls in a row would, since a call refuses while a dialog is pending.
func TestReport_FR008_ADialogOpensDuringTheSnapshot(t *testing.T) {
	pw, ctx := reportFake(t, "snapshot", "screenshot")
	opened := newFlag()
	var once sync.Once // the next step takes its own snapshot, which must not open a second dialog
	pw.hooks[treeCall] = func() { once.Do(pw.blockOnDialog("confirm", 1, opened)) }
	var res Result
	var err error
	logged := stderrOf(t, func() { res, err = reportRun(ctx, t, venom.TestStep{}) })
	require.NoError(t, err)
	assert.Empty(t, res.Attachments())
	assert.NotContains(t, pw.seen(), shotCall, "no capture is sent to a page that shows a dialog")
	assert.NotContains(t, pw.seen(), "Dismiss confirm1", "the report never answers a dialog")
	assert.True(t, getWebCtx(ctx).dialogPending(), "the dialog waits for the next step")
	assert.Contains(t, logged, "web - the report skips the screenshot while a dialog waits for an answer")

	_, err = reportRun(ctx, t, action(map[string]interface{}{"confirmPopup": true}))
	require.NoError(t, err, "the next step answers the dialog the step left")
}

// FR-008: while a call a limit gave up on is still running, the report takes nothing: the next call would wait for it,
// then be sent to a page that does not answer, and the step would last minutes longer.
func TestReport_FR008_NoCaptureWhileACallIsStillRunning(t *testing.T) {
	pw, ctx := reportFake(t, "snapshot", "screenshot")
	w := getWebCtx(ctx)
	w.abandoned = make(chan struct{})
	w.closeOnce.Do(func() { close(w.closing) }) // so that a call that does wait for it ends at once, not after a minute
	var got []venom.Attachment
	logged := stderrOf(t, func() { got = w.capturePage(ctx) })
	assert.Empty(t, got)
	assert.Empty(t, pw.seen())
	assert.Contains(t, logged, "web - the report skips the snapshot and the screenshot while a call that timed out is still running")
}

// Spec 028: a capture never uses the time of the step's own timeout. The engine drops the result of a step that outlives it, so a
// slow page asked for the tree after a passing step must not turn it into a timeout.

type capturedLogs struct{ hook *logtest.Hook }

// captureLogs collects what the executor logs for the length of the test, at every level.
func captureLogs(t *testing.T) *capturedLogs {
	t.Helper()
	v := venom.New()
	v.Verbose = 2
	v.OutputDir = t.TempDir()
	require.NoError(t, v.InitLogger())
	hook := logtest.NewGlobal()
	t.Cleanup(func() {
		if closer, ok := v.LogOutput.(io.Closer); ok {
			_ = closer.Close()
		}
		std := logrus.StandardLogger()
		std.ReplaceHooks(make(logrus.LevelHooks))
		std.SetOutput(os.Stderr)
		std.SetLevel(logrus.InfoLevel)
		std.SetFormatter(&logrus.TextFormatter{})
		venom.InitTestLogger(t)
	})
	return &capturedLogs{hook: hook}
}

func (c *capturedLogs) text() string {
	var b strings.Builder
	for _, e := range c.hook.AllEntries() {
		b.WriteString(e.Message)
		b.WriteString("\n")
	}
	return b.String()
}

// shortenMargin sets captureMargin for the length of the test.
func shortenMargin(t *testing.T, d time.Duration) {
	t.Helper()
	old := captureMargin
	captureMargin = d
	t.Cleanup(func() { captureMargin = old })
}

// US1-AS1, NFR-001: with a deadline of 800 ms and a tree that would take 2 s, the step returns before its deadline with its own
// result; the tree is left out with a warning, and the picture is skipped because the tree's limit ended close to the deadline, so no time is
// left for it.
func TestReport_US1AS1_ACaptureNeverOutlivesTheStepsDeadline(t *testing.T) {
	pw, ctx := reportFake(t, "snapshot", "screenshot")
	logs := captureLogs(t) // after reportFake, which initialises the logger
	shortenMargin(t, 100*time.Millisecond)
	pw.hooks[treeCall] = func() {
		select {
		case <-time.After(2 * time.Second):
		case <-pw.closed:
		}
	}
	const deadline = 800 * time.Millisecond
	stepCtx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()

	start := time.Now()
	res, err := reportRun(stepCtx, t, venom.TestStep{})
	elapsed := time.Since(start)

	require.NoError(t, err)
	assert.Less(t, elapsed, deadline, "the step ends before its deadline, so the engine reads its result")
	assert.Empty(t, res.Attachments())
	assert.Contains(t, logs.text(), "the report could not take the snapshot")
	assert.Contains(t, logs.text(), "the report skips the screenshot")
}

// US1-AS2: a step with no deadline takes both captures as before, with no warning.
func TestReport_US1AS2_NoDeadlineTakesBothCapturesAsBefore(t *testing.T) {
	pw, ctx := reportFake(t, "snapshot", "screenshot")
	logs := captureLogs(t)

	res, err := reportRun(ctx, t, venom.TestStep{})

	require.NoError(t, err)
	assert.Equal(t, []venom.Attachment{treeAttachment, shotAttachment}, res.Attachments())
	assert.Equal(t, append(pageTail(), treeCall, shotCall), pw.seen())
	assert.NotContains(t, logs.text(), "the report")
}

// US1-AS3: a step that has no time left when its action ends asks the page for no capture; its result is unchanged.
func TestReport_US1AS3_NoTimeLeftAsksNoCapture(t *testing.T) {
	pw, ctx := reportFake(t, "snapshot", "screenshot")
	logs := captureLogs(t)
	shortenMargin(t, 200*time.Millisecond)
	stepCtx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancel()

	res, err := reportRun(stepCtx, t, venom.TestStep{})

	require.NoError(t, err)
	assert.Empty(t, res.Attachments())
	assert.Equal(t, pageTail(), pw.seen(), "no request reached the page for a capture")
	assert.Contains(t, logs.text(), "the report skips the snapshot and the screenshot")
}
