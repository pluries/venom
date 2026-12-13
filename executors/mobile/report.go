package mobile

import (
	"context"
	"encoding/base64"
	"net/http"
	"strings"
	"time"

	"github.com/ovh/venom"
)

// What mobile.report asks the executor to hand to the HTML report with each step (spec 025): the view hierarchy of the
// screen and a picture of the device. The words are the web executor's.
const (
	reportSnapshot   = "snapshot"
	reportScreenshot = "screenshot"
)

// captureMargin is the time a capture leaves a step before its own timeout, so that the engine reads the step's result
// and not the timeout.
var captureMargin = 200 * time.Millisecond

type reportConfig struct {
	snapshot, screenshot bool
}

// readReport reads mobile.report; a word that is neither of the two is a usage error, so a typo is not a report that
// silently stays empty.
func readReport(ctx context.Context) (reportConfig, error) {
	var c reportConfig
	for _, v := range reportValues(venom.StringSliceVarFromCtx(ctx, "mobile.report")) {
		switch v {
		case reportSnapshot:
			c.snapshot = true
		case reportScreenshot:
			c.screenshot = true
		default:
			return reportConfig{}, usagef("invalid mobile.report value %q (must be snapshot or screenshot)", v)
		}
	}
	return c, nil
}

// reportValues splits what mobile.report holds into its values. A list written in a suite reaches the executor as one
// string, `["snapshot","screenshot"]`, so brackets, quotes, commas and spaces all separate or surround a value. The
// web executor reads its list the same way.
func reportValues(raw []string) []string {
	var out []string
	for _, s := range raw {
		out = append(out, strings.FieldsFunc(s, func(r rune) bool { return strings.ContainsRune("[],\"' \t\r\n", r) })...)
	}
	return out
}

// Attachments is what the engine reads from the result of a step.
func (r Result) Attachments() []venom.Attachment { return r.attachments }

// capture is one thing mobile.report asks for after a step.
type capture struct {
	name, path, kind, mediaType string
	data                        func(raw []byte) (string, error)
}

var (
	snapshotCapture   = capture{reportSnapshot, "/source", venom.AttachmentText, "text/plain", sourceText}
	screenshotCapture = capture{reportScreenshot, "/screenshot", venom.AttachmentImage, "image/png", pictureBase64}
)

func sourceText(raw []byte) (string, error) {
	data, err := decodeSource(raw)
	return string(data), err
}

// pictureBase64 is the screenshot as the report keeps a picture: the PNG, in base64.
func pictureBase64(raw []byte) (string, error) {
	data, err := decodeScreenshot(raw)
	return base64.StdEncoding.EncodeToString(data), err
}

// capture takes what mobile.report asks for, in the order snapshot, screenshot, after a step that passed or failed. A
// capture that fails, or that does not fit in the time the step has left, is left out with a warning and never changes
// the step; the other is still taken. It runs on the session's context, as the failure files do, so closing the session
// stops it. The caller holds runMu.
func (s *session) capture(ctx context.Context) []venom.Attachment {
	var asked []capture
	if s.report.snapshot {
		asked = append(asked, snapshotCapture)
	}
	if s.report.screenshot {
		asked = append(asked, screenshotCapture)
	}
	var out []venom.Attachment
	for i, c := range asked {
		limit, ok := captureLimit(ctx)
		if !ok {
			venom.Warn(ctx, "mobile - the report skips %s: the step has no time left", namesOf(asked[i:]))
			break
		}
		a, err := s.take(c, limit)
		if err != nil {
			venom.Warn(ctx, "mobile - the report could not take the %s, it is left out: %v", c.name, err)
			continue
		}
		out = append(out, a)
	}
	return out
}

func (s *session) take(c capture, limit time.Duration) (venom.Attachment, error) {
	raw, err := s.c.do(s.base, http.MethodGet, "/session/"+s.id+c.path, nil, limit)
	if err != nil {
		return venom.Attachment{}, err
	}
	data, err := c.data(raw)
	if err != nil {
		return venom.Attachment{}, err
	}
	return venom.Attachment{Name: c.name, Kind: c.kind, MediaType: c.mediaType, Data: data}, nil
}

// captureLimit is how long the next capture may take: diagnosticsTimeout, or less when the step has a timeout of its own
// that is running out. The engine drops the result of a step that outlives its timeout, so a capture must end before
// it; ok is false when no time is left.
func captureLimit(ctx context.Context) (limit time.Duration, ok bool) {
	limit = diagnosticsTimeout
	if deadline, has := ctx.Deadline(); has {
		left := time.Until(deadline) - captureMargin
		if left <= 0 {
			return 0, false
		}
		limit = min(limit, left)
	}
	return limit, true
}

// namesOf is "the snapshot and the screenshot".
func namesOf(cs []capture) string {
	names := make([]string, len(cs))
	for i, c := range cs {
		names[i] = "the " + c.name
	}
	return strings.Join(names, " and ")
}
