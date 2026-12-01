// Package plugin 提供 Bass 项目级 GolangCI-Lint 插件。
package plugin

import (
	"github.com/cooooing/bass-lint-plugin/internal/bassdep"
	"github.com/cooooing/bass-lint-plugin/internal/bassenum"
	"github.com/cooooing/bass-lint-plugin/internal/bassschema"
	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"
)

func init() {
	register.Plugin("bassarch", newPlugin(bassdep.ArchitectureAnalyzer))
	register.Plugin("basscontract", newPlugin(bassdep.ContractAnalyzer))
	register.Plugin("bassruntime", newPlugin(bassdep.RuntimeAnalyzer))
	register.Plugin("bassmodel", newPlugin(bassenum.Analyzer, bassschema.Analyzer))
}

// lintPlugin 将一组相关 analyzer 注册为可独立启停的 golangci linter。
type lintPlugin struct {
	analyzers []*analysis.Analyzer
}

func newPlugin(analyzers ...*analysis.Analyzer) func(any) (register.LinterPlugin, error) {
	return func(any) (register.LinterPlugin, error) {
		return lintPlugin{analyzers: analyzers}, nil
	}
}

func (p lintPlugin) GetLoadMode() string { return register.LoadModeSyntax }

func (p lintPlugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return p.analyzers, nil
}
