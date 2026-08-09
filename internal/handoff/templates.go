package handoff

import (
	"bytes"
	_ "embed"
	"text/template"
)

//go:embed templates/task.md.tmpl
var taskMDSrc string

//go:embed templates/language.md
var languageMD string

//go:embed templates/requirements.md.tmpl
var requirementsMDSrc string

//go:embed templates/implement-handoff.md.tmpl
var implementHandoffMDSrc string

var (
	taskMDTemplate             = template.Must(template.New("task.md").Parse(taskMDSrc))
	requirementsMDTemplate     = template.Must(template.New("requirements.md").Parse(requirementsMDSrc))
	implementHandoffMDTemplate = template.Must(template.New("implement-handoff.md").Parse(implementHandoffMDSrc))
)

func InitialTaskMD(issueNumber int, title, body string) string {
	return renderTemplate(taskMDTemplate, struct {
		IssueNumber int
		Title       string
		Body        string
	}{issueNumber, title, body})
}

func InitialLanguageMD() string {
	return languageMD
}

func InitialRequirementsMD(issueNumber int, originalAsk string) string {
	return renderTemplate(requirementsMDTemplate, struct {
		IssueNumber     int
		OriginalAsk     string
		ApprovedHeading string
	}{issueNumber, originalAsk, approvedSectionHeading})
}

func InitialImplementHandoffMD(issueNumber int, workBranch string) string {
	return renderTemplate(implementHandoffMDTemplate, struct {
		IssueNumber int
		WorkBranch  string
	}{issueNumber, workBranch})
}

func renderTemplate(t *template.Template, data any) string {
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		panic(err)
	}
	return buf.String()
}
