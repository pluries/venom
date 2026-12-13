package mobile

import (
	"context"
	"encoding/base64"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ovh/venom"
)

// Spec 025: what the mobile executor hands to the engine for the HTML report, as the web executor does since spec 023.

const (
	sourceCall     = "/session/{id}/source"
	screenshotCall = "/session/{id}/screenshot"
)

var (
	snapshotAttachment = venom.Attachment{Name: "snapshot", Kind: venom.AttachmentText, MediaType: "text/plain", Data: diagXML}
	pictureAttachment  = venom.Attachment{
		Name: "screenshot", Kind: venom.AttachmentImage, MediaType: "image/png",
		Data: base64.StdEncoding.EncodeToString([]byte(diagPNG)),
	}
)

// reportCase opens a case, in a fresh working directory, whose server serves both resources, with a failing action
// "boom" and a passing one "fine". report is the value of mobile.report; nil leaves the setting out.
func reportCase(t *testing.T, report any) (context.Context, *fakeServer) {
	t.Helper()
	t.Chdir(t.TempDir())
	shorten(t, &diagnosticsTimeout, 100*time.Millisecond)
	f := newFakeServer(t)
	f.on(screenshotRoute, reply(http.StatusOK, `"`+base64.StdEncoding.EncodeToString([]byte(diagPNG))+`"`))
	f.on(sourceRoute, reply(http.StatusOK, `"`+diagXML+`"`))
	f.on(executeRoute, fail(http.StatusInternalServerError, "unknown error", "device gone wrong"))
	withAction(t, "boom", callAction(http.MethodPost, "/execute/sync"))
	withAction(t, "fine", func(context.Context, *session, Executor, *Result) error { return nil })
	vars := f.baseVars()
	if report != nil {
		vars["report"] = report
	}
	return openCase(t, vars), f
}

func attachmentNames(r Result) []string {
	names := []string{}
	for _, a := range r.Attachments() {
		names = append(names, a.Name)
	}
	return names
}

// US1-AS1: with snapshot, a step that passed carries the view hierarchy as a text attachment, and nothing else.
func TestReport_US1AS1_SnapshotOfAPassingStep(t *testing.T) {
	ctx, f := reportCase(t, []string{"snapshot"})

	result := runStep(ctx, t, "fine")

	assert.Equal(t, []venom.Attachment{snapshotAttachment}, result.Attachments())
	assert.Equal(t, 1, f.count(http.MethodGet, sourceCall))
	assert.Zero(t, f.count(http.MethodGet, screenshotCall), "the picture was not asked for")
}

// US1-AS2: a step that failed on the device carries the attachment too, and its failure is the one it has without the
// setting.
func TestReport_US1AS2_SnapshotOfAFailedStep(t *testing.T) {
	ctx, _ := reportCase(t, []string{"snapshot"})
	result := runStep(ctx, t, "boom")

	assert.Equal(t, boomFailure, result.Err)
	assert.Equal(t, []venom.Attachment{snapshotAttachment}, result.Attachments())

	plain, _ := reportCase(t, nil)
	assert.Equal(t, runStep(plain, t, "boom").Err, result.Err, "the setting changes no failure")
}

// US1-AS3: without mobile.report no step has an attachment and the executor asks for nothing more than before: a
// passing step asks for no view hierarchy and no picture, a failing one for the pair of its failure files, once.
func TestReport_US1AS3_OffByDefault(t *testing.T) {
	ctx, f := reportCase(t, nil)

	passed := runStep(ctx, t, "fine")
	assert.Empty(t, passed.Attachments())
	assert.Zero(t, f.count(http.MethodGet, sourceCall))
	assert.Zero(t, f.count(http.MethodGet, screenshotCall))

	failed := runStep(ctx, t, "boom")
	assert.Empty(t, failed.Attachments())
	assert.Equal(t, 1, f.count(http.MethodGet, sourceCall), "the failure files, as before")
	assert.Equal(t, 1, f.count(http.MethodGet, screenshotCall), "the failure files, as before")
}

// reportSuite is one passing step, in a suite that declares a secret the screen shows.
const reportSuite = `name: Report secret
secrets: [password]
vars:
  password: my_secret
testcases:
- name: US1-AS4 hidden
  steps:
  - type: mobile
    action: back
`

// US1-AS4: a declared secret that the view hierarchy shows is hidden in the text attachment of the report. The executor
// hands the text over as the device gave it; the engine hides the secret when it writes the report (spec 023).
func TestReport_US1AS4_SecretHiddenInTheReport(t *testing.T) {
	f := newFakeServer(t)
	f.on("POST /session/{id}/back", reply(http.StatusOK, `null`))
	f.on(sourceRoute, reply(http.StatusOK, `"<hierarchy><node text='my_secret'/></hierarchy>"`))
	dir := t.TempDir()
	file := filepath.Join(dir, "suite.yml")
	require.NoError(t, os.WriteFile(file, []byte(reportSuite), 0o600))

	v := venom.New()
	v.RegisterExecutorBuiltin(Name, New())
	v.OutputDir = dir
	vars := f.baseVars()
	vars["report"] = []string{"snapshot"}
	v.AddVariables(map[string]any{"mobile": vars})
	require.NoError(t, v.Parse(context.Background(), []string{file}))
	require.NoError(t, v.Process(context.Background(), []string{file}))

	suite := v.Tests.TestSuites[0]
	handed := suite.TestCases[0].TestStepResults[0].Attachments
	require.Len(t, handed, 1)
	assert.Contains(t, handed[0].Data, "my_secret", "the executor hands the text over as it is")

	shown := v.CleanUpSecrets(suite).TestCases[0].TestStepResults[0].Attachments
	require.Len(t, shown, 1)
	assert.NotContains(t, shown[0].Data, "my_secret")
	assert.Contains(t, shown[0].Data, "hierarchy")
}

// US2-AS1: with screenshot, a step carries a picture, image/png, the bytes the server returned in base64.
func TestReport_US2AS1_ScreenshotOfAStep(t *testing.T) {
	ctx, f := reportCase(t, []string{"screenshot"})

	result := runStep(ctx, t, "fine")

	assert.Equal(t, []venom.Attachment{pictureAttachment}, result.Attachments())
	assert.Zero(t, f.count(http.MethodGet, sourceCall), "the view hierarchy was not asked for")
}

// US2-AS2: a capture the server cannot answer is left out with a warning; the other is still taken and the step is
// as it was.
func TestReport_US2AS2_ACaptureThatFailsIsLeftOut(t *testing.T) {
	broken := map[string]struct {
		route   string
		handler handler
		left    venom.Attachment
		kept    venom.Attachment
		limit   int // a lower cap on the size of a picture, 0 for the executor's own
	}{
		"the server answers with an error":       {sourceRoute, fail(http.StatusInternalServerError, "unknown error", "no hierarchy"), snapshotAttachment, pictureAttachment, 0},
		"the session is gone":                    {sourceRoute, fail(http.StatusNotFound, "invalid session id", "gone"), snapshotAttachment, pictureAttachment, 0},
		"the hierarchy is empty":                 {sourceRoute, reply(http.StatusOK, `""`), snapshotAttachment, pictureAttachment, 0},
		"the picture is empty":                   {screenshotRoute, reply(http.StatusOK, `""`), pictureAttachment, snapshotAttachment, 0},
		"the picture is not base64":              {screenshotRoute, reply(http.StatusOK, `"%%%"`), pictureAttachment, snapshotAttachment, 0},
		"the picture is larger than the allowed": {screenshotRoute, reply(http.StatusOK, `"`+base64.StdEncoding.EncodeToString([]byte("0123456789"))+`"`), pictureAttachment, snapshotAttachment, 4},
	}
	for name, c := range broken {
		t.Run(name, func(t *testing.T) {
			logs := captureLogs(t)
			if c.limit > 0 {
				shorten(t, &maxScreenshotBytes, c.limit)
			}
			ctx, f := reportCase(t, []string{"snapshot", "screenshot"})
			f.on(c.route, c.handler)

			result := runStep(ctx, t, "fine")

			assert.Empty(t, result.Err, "the step is as it was")
			assert.Equal(t, []venom.Attachment{c.kept}, result.Attachments())
			assert.Contains(t, logs.text(), "the report could not take the "+c.left.Name)
		})
	}
}

// US3-AS1: a word that is not one of the two is refused when the case opens, before any request.
func TestReport_US3AS1_UnknownValueIsRefusedAtSetup(t *testing.T) {
	f := newFakeServer(t)
	vars := f.baseVars()
	vars["report"] = []string{"snapshot", "foo"}

	_, err := Executor{}.Setup(testCtx(vars), nil)

	require.EqualError(t, err, `invalid mobile.report value "foo" (must be snapshot or screenshot)`)
	assert.Zero(t, f.total(), "no request reached the server")
}

// US3-AS2: the list written four ways gives the same two attachments, in the order snapshot, screenshot.
func TestReport_US3AS2_TheListIsReadWhateverItsSpelling(t *testing.T) {
	spellings := map[string]any{
		"a list":                  []string{"screenshot", "snapshot"},
		"one string with a list":  `["screenshot","snapshot"]`,
		"a comma separated list":  "screenshot,snapshot",
		"a space separated list":  "screenshot snapshot",
		"brackets without quotes": "[screenshot, snapshot]",
	}
	for name, spelling := range spellings {
		t.Run(name, func(t *testing.T) {
			ctx, _ := reportCase(t, spelling)

			result := runStep(ctx, t, "fine")

			assert.Equal(t, []string{"snapshot", "screenshot"}, attachmentNames(result))
		})
	}
}

// US2-AS2: a capture never uses the time of the step's own timeout. The engine discards the result of a step that
// outlives its timeout, so a slow server, asked for the hierarchy after a passing action, must not turn the step into a
// timeout: the captures that do not fit in the time left are left out with a warning.
func TestReport_US2AS2_ACaptureNeverOutlivesTheStepsTimeout(t *testing.T) {
	logs := captureLogs(t)
	ctx, f := reportCase(t, []string{"snapshot", "screenshot"})
	shorten(t, &diagnosticsTimeout, 5*time.Second)
	shorten(t, &captureMargin, 100*time.Millisecond)
	f.on(sourceRoute, f.hang())
	const stepTimeout = 800 * time.Millisecond
	stepCtx, cancel := context.WithTimeout(ctx, stepTimeout)
	defer cancel()

	start := time.Now()
	out, err := Executor{}.Run(stepCtx, venom.TestStep{"action": "fine"})
	elapsed := time.Since(start)

	require.NoError(t, err)
	assert.Less(t, elapsed, stepTimeout, "the step ends before its timeout, so the engine reads its result")
	result, ok := out.(Result)
	require.True(t, ok)
	assert.Empty(t, result.Err)
	assert.NotContains(t, attachmentNames(result), "snapshot", "the hierarchy did not answer in the time left")
	assert.Contains(t, logs.text(), "the report could not take the snapshot")
	assert.Contains(t, logs.text(), "the report skips the screenshot")
}
