package web

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"github.com/ovh/venom"
)

// What web.report asks the executor to hand to the HTML report with each step (spec 023): the page's accessibility
// tree, a picture of it, and, for a failed step, a link to its trace.
const (
	reportSnapshot   = "snapshot"
	reportScreenshot = "screenshot"
	reportTrace      = "trace"
)

// captureMargin is the time a capture leaves a step before its own timeout, so that the engine reads the step's result and
// not the timeout (spec 028).
var captureMargin = 200 * time.Millisecond

type reportConfig struct {
	snapshot, screenshot, trace bool
}

// readReport reads web.report; a value that is none of the three is a setup error, so a typo is not a report that
// silently stays empty.
func readReport(ctx context.Context) (reportConfig, error) {
	var c reportConfig
	for _, v := range reportValues(venom.StringSliceVarFromCtx(ctx, "web.report")) {
		switch v {
		case reportSnapshot:
			c.snapshot = true
		case reportScreenshot:
			c.screenshot = true
		case reportTrace:
			c.trace = true
		default:
			return reportConfig{}, fmt.Errorf("invalid web.report value %q (must be snapshot, screenshot or trace)", v)
		}
	}
	return c, nil
}

// reportValues splits what web.report holds into its values. A list written in a suite reaches the executor as one
// string, `["snapshot","screenshot"]`, so brackets, quotes, commas and spaces all separate or surround a value.
func reportValues(raw []string) []string {
	var out []string
	for _, s := range raw {
		out = append(out, strings.FieldsFunc(s, func(r rune) bool { return strings.ContainsRune("[],\"' \t\r\n", r) })...)
	}
	return out
}

// attachedError is a step's error with the attachments the report shows for it; its text, and what it wraps, are the
// error's own.
type attachedError struct {
	err         error
	attachments []venom.Attachment
}

func (e attachedError) Error() string                   { return e.err.Error() }
func (e attachedError) Unwrap() error                   { return e.err }
func (e attachedError) Attachments() []venom.Attachment { return e.attachments }

// Attachments is what the engine reads from the result of a step.
func (r Result) Attachments() []venom.Attachment { return r.attachments }

// capture is one thing web.report asks for after a step.
type capture struct {
	name string
	take func(budget time.Duration) (venom.Attachment, error)
}

// capturePage takes the page's accessibility tree and its picture, as web.report asks, after a step that passed or
// failed. A capture that fails is left out with a warning: it never changes the step's result (FR-008). Before each
// capture it checks that the page can answer: a dialog that opened while the one before ran is the next step's to
// answer, and a second call would dismiss it (run refuses while a dialog is pending); a call a limit gave up on is
// still running, and the capture would wait for it. Each capture is limited to the time the step has left, less captureMargin,
// because the engine drops the result of a step that outlives its timeout: a capture that does not fit is left out (spec 028).
func (w *WebContext) capturePage(ctx context.Context) []venom.Attachment {
	var asked []capture
	if w.report.snapshot {
		asked = append(asked, capture{reportSnapshot, w.snapshot})
	}
	if w.report.screenshot {
		asked = append(asked, capture{reportScreenshot, w.screenshot})
	}
	var out []venom.Attachment
	for i, c := range asked {
		budget, ok := captureBudget(ctx)
		if !ok {
			venom.Warn(ctx, "web - the report skips %s: the step has no time left", capturesNamed(asked[i:]))
			break
		}
		if reason := w.cannotCapture(); reason != "" {
			venom.Warn(ctx, "web - the report skips %s while %s", capturesNamed(asked[i:]), reason)
			break
		}
		out = appendCapture(ctx, out, c, budget)
	}
	return out
}

// cannotCapture says why the page cannot be asked for a capture now, empty when it can.
func (w *WebContext) cannotCapture() string {
	if w.dialogPending() {
		return "a dialog waits for an answer"
	}
	if w.callStillRunning() {
		return "a call that timed out is still running"
	}
	return ""
}

// callStillRunning reports a call a limit gave up on that has not returned yet.
func (w *WebContext) callStillRunning() bool {
	if w.abandoned == nil {
		return false
	}
	select {
	case <-w.abandoned:
		return false
	default:
		return true
	}
}

// capturesNamed is "the snapshot and the screenshot".
func capturesNamed(cs []capture) string {
	names := make([]string, len(cs))
	for i, c := range cs {
		names[i] = "the " + c.name
	}
	return strings.Join(names, " and ")
}

// captureBudget is how long the next capture may take: zero for a step with no deadline, else the time left less captureMargin;
// ok is false when no time is left.
func captureBudget(ctx context.Context) (budget time.Duration, ok bool) {
	deadline, has := ctx.Deadline()
	if !has {
		return 0, true
	}
	left := time.Until(deadline) - captureMargin
	return left, left > 0
}

func appendCapture(ctx context.Context, out []venom.Attachment, c capture, budget time.Duration) []venom.Attachment {
	a, err := c.take(budget)
	if err != nil {
		venom.Warn(ctx, "web - the report could not take the %s, it is left out: %v", c.name, err)
		return out
	}
	return append(out, a)
}

func (w *WebContext) snapshot(budget time.Duration) (venom.Attachment, error) {
	limit := read("the snapshot")
	if budget > 0 && budget < limit.timeout {
		limit.timeout = budget
	}
	tree, err := run(w, limit, func() (string, error) { return w.page.AriaSnapshot() })
	return venom.Attachment{Name: reportSnapshot, Kind: venom.AttachmentText, MediaType: "text/plain", Data: tree}, err
}

func (w *WebContext) screenshot(budget time.Duration) (venom.Attachment, error) {
	limit := ownTimeout
	if budget > 0 {
		limit = callLimit{call: "the screenshot", timeout: budget}
	}
	png, err := run(w, limit, func() ([]byte, error) { return w.page.Screenshot() })
	return venom.Attachment{
		Name: reportScreenshot, Kind: venom.AttachmentImage, MediaType: "image/png", Data: base64.StdEncoding.EncodeToString(png),
	}, err
}

// traceLink names the trace of a failed step and the command that opens it; none for a step that passed, or when no
// trace was saved.
func (w *WebContext) traceLink(path string) []venom.Attachment {
	if !w.report.trace || path == "" {
		return nil
	}
	command := "go run github.com/mxschmitt/playwright-go/cmd/playwright@" + playwrightVersion + " show-trace " + path
	return []venom.Attachment{{Name: reportTrace, Kind: venom.AttachmentLink, MediaType: "text/plain", Data: path + "\n" + command}}
}
