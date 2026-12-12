package venom

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Tests of spec 023: a step result carries attachments (a text, a picture, a link) that an executor hands to the engine
// from its result or from its error, and that the HTML report shows in a tab of its own.

// attResult is an executor result that hands attachments to the engine.
type attResult struct {
	Code int `json:"code"`
	atts []Attachment
}

func (r attResult) Attachments() []Attachment { return r.atts }

// attError is an executor error that hands attachments to the engine; its text is its inner error's.
type attError struct {
	err  error
	atts []Attachment
}

func (e attError) Error() string             { return e.err.Error() }
func (e attError) Unwrap() error             { return e.err }
func (e attError) Attachments() []Attachment { return e.atts }

var (
	attTree = Attachment{Name: "snapshot", Kind: AttachmentText, MediaType: "text/plain", Data: `- heading "Tasks" [level=1]`}
	attShot = Attachment{Name: "screenshot", Kind: AttachmentImage, MediaType: "image/png", Data: "iVBORw0KGgo="}
	attLink = Attachment{Name: "trace", Kind: AttachmentLink, MediaType: "text/plain", Data: "/tmp/page.trace.zip"}
)

func runAttStep(t *testing.T, fake *stepFakeExecutor, retry int) *TestStepResult {
	t.Helper()
	v, _ := stepNewVenom(t, 0)
	e := newExecutorRunner(fake, "fake", "builtin", retry, nil, 0, 0, nil)
	ts := &TestStepResult{}
	v.RunTestStep(context.Background(), e, stepBareCase(), ts, 1, 0, TestStep{"assertions": []interface{}{"attresult.code ShouldEqual 0"}})
	return ts
}

// US1-AS1: the attachments of an executor's result land on the step result.
func TestAttachments_US1AS1_FromTheResult(t *testing.T) {
	fake := &stepFakeExecutor{name: "fake", log: &stepEventLog{}, results: []interface{}{attResult{atts: []Attachment{attTree, attShot}}}}
	ts := runAttStep(t, fake, 0)
	assert.Equal(t, []Attachment{attTree, attShot}, ts.Attachments)
	assert.Empty(t, ts.Errors)
}

// US1-AS2: a failing step has no result, so its attachments come from its error, and its error text is unchanged.
func TestAttachments_US1AS2_FromTheError(t *testing.T) {
	plain := runAttStep(t, &stepFakeExecutor{name: "fake", log: &stepEventLog{}, runErrs: []error{errors.New("boom")}}, 0)
	fake := &stepFakeExecutor{name: "fake", log: &stepEventLog{}, runErrs: []error{attError{err: errors.New("boom"), atts: []Attachment{attTree, attLink}}}}
	ts := runAttStep(t, fake, 0)
	assert.Equal(t, []Attachment{attTree, attLink}, ts.Attachments)
	require.NotEmpty(t, ts.Errors)
	assert.Equal(t, stepErrorValues(plain.Errors), stepErrorValues(ts.Errors), "the error text is the same with or without attachments")
}

// A retried step keeps the attachments of its last attempt only.
func TestAttachments_RetryKeepsTheLastAttempt(t *testing.T) {
	fake := &stepFakeExecutor{name: "fake", log: &stepEventLog{}, results: []interface{}{
		attResult{Code: 1, atts: []Attachment{attTree}},
		attResult{Code: 0, atts: []Attachment{attShot}},
	}}
	ts := runAttStep(t, fake, 1)
	assert.Equal(t, []Attachment{attShot}, ts.Attachments)
}

// US1-AS3 and US4-AS3: a step without attachments has no attachments key in its JSON, so the report is what it was.
func TestAttachments_US4AS3_NoKeyWhenEmpty(t *testing.T) {
	ts := runAttStep(t, &stepFakeExecutor{name: "fake", log: &stepEventLog{}}, 0)
	assert.Empty(t, ts.Attachments)
	out, err := json.Marshal(ts)
	require.NoError(t, err)
	assert.NotContains(t, string(out), "attachments")

	with, err := json.Marshal(&TestStepResult{Attachments: []Attachment{attTree}})
	require.NoError(t, err)
	assert.Contains(t, string(with), `"attachments":[{"name":"snapshot","kind":"text","mediaType":"text/plain","data":`)
}

// US4-AS1: the attachments of the steps of a custom executor reach the outer step.
func TestAttachments_US4AS1_MergedFromACustomExecutor(t *testing.T) {
	outer := &TestStepResult{}
	mergeUserExecutorResults(outer, []TestStepResult{{Attachments: []Attachment{attTree}}, {Attachments: []Attachment{attShot}}})
	assert.Equal(t, []Attachment{attTree, attShot}, outer.Attachments)

	attempt := &TestStepResult{Attachments: []Attachment{attLink}}
	mergeUserExecutorAttempt(outer, attempt)
	assert.Equal(t, []Attachment{attTree, attShot, attLink}, outer.Attachments)
}

// US1-AS4: the reports hide a declared secret in a text attachment; a picture and a link are left as they are.
func TestAttachments_US1AS4_SecretsAreHiddenInText(t *testing.T) {
	v := New()
	suite := TestSuite{
		Name:    "suite",
		Secrets: []string{"password"},
		Vars:    H{"password": "my_secret"},
		TestCases: []TestCase{{
			TestCaseInput: TestCaseInput{Name: "tc", Vars: H{"password": "my_secret"}},
			TestStepResults: []TestStepResult{{Attachments: []Attachment{
				{Name: "snapshot", Kind: AttachmentText, MediaType: "text/plain", Data: `- textbox "Password": my_secret`},
				attShot, attLink,
			}}},
		}},
	}
	cleaned := v.CleanUpSecrets(suite)
	got := cleaned.TestCases[0].TestStepResults[0].Attachments
	require.Len(t, got, 3)
	assert.NotContains(t, got[0].Data, "my_secret")
	assert.Contains(t, got[0].Data, "__hidden__")
	assert.Equal(t, attShot, got[1])
	assert.Equal(t, attLink, got[2])
}

// FR-007: the report has a tab for the attachments of a step, shown only for a step that has some, and it shows a
// text as text, a picture as a picture and a link as text. No attachment is ever rendered as HTML.
func TestAttachments_FR007_TheReportShowsThem(t *testing.T) {
	assert.Contains(t, templateHTML, "step.attachments && step.attachments.length", "the tab exists only for a step that has attachments")
	assert.Contains(t, templateHTML, `activeTab === 'attachments'`)
	assert.Contains(t, templateHTML, `x-text="a.data"`, "a text and a link are shown as text")
	assert.Contains(t, templateHTML, `'data:' + a.mediaType + ';base64,' + a.data`, "a picture is a data URL")
	assert.NotContains(t, templateHTML, "x-html")
}

func TestAttachments_FR007_TheRenderedReportCarriesThem(t *testing.T) {
	tests := &Tests{TestSuites: []TestSuite{{Name: "s", TestCases: []TestCase{{
		TestCaseInput:   TestCaseInput{Name: "tc"},
		TestStepResults: []TestStepResult{{Name: "step", Attachments: []Attachment{attTree}}},
	}}}}}
	out, err := outputHTML(tests)
	require.NoError(t, err)
	assert.Contains(t, string(out), `"attachments"`)
	assert.Contains(t, string(out), `"snapshot"`)
}

// US4-AS3: the JSON of a step result without attachments is what it was before the feature, key for key.
func TestAttachments_US4AS3_TheJSONOfAStepIsWhatItWas(t *testing.T) {
	out, err := json.Marshal(TestStepResult{Name: "step", Status: StatusPass, Number: 1, Systemout: "out"})
	require.NoError(t, err)
	assert.JSONEq(t, `{"name":"step","errors":null,"skipped":null,"status":"PASS","raw":null,"interpolated":null,"number":1,
"rangedIndex":0,"rangedEnable":false,"inputVars":null,"computedVars":null,"computedInfos":null,
"assertionsApplied":{"ok":false,"assertions":null},
"retries":0,"systemout":"out","systemerr":"","duration":0,"start":"0001-01-01T00:00:00Z","end":"0001-01-01T00:00:00Z"}`, string(out))
}
