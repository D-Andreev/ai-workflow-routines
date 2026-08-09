// Package bootstrap holds the file templates wfr init writes on a new repo
package bootstrap

import _ "embed"

//go:embed templates/PROJECT.md
var ProjectMD string

//go:embed templates/gotchas.md
var GotchasMD string

//go:embed templates/state-readme.md
var StateBranchReadme string
