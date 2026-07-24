package researchctl

import (
	"fmt"

	"github.com/dop251/goja"
	"github.com/go-go-golems/go-go-goja/modules"
	ts "github.com/go-go-golems/go-go-goja/pkg/tsgen/spec"
	"github.com/go-go-golems/researchctl/pkg/experimentplan"
	"github.com/go-go-golems/researchctl/pkg/research/spec"
	"github.com/go-go-golems/researchctl/pkg/research/validate"
)

const ModuleName = "researchctl"

type module struct{}

var _ modules.NativeModule = (*module)(nil)
var _ modules.TypeScriptDeclarer = (*module)(nil)

func (module) Name() string { return ModuleName }
func (module) Doc() string  { return "researchctl project graph builder and validation API" }

func (module) TypeScriptModule() *ts.Module {
	return &ts.Module{
		Name: ModuleName,
		RawDTS: []string{
			"export interface ResearchProjectSpec { schemaVersion: 2; kind: \"ResearchProject\"; id: string; name: string; [key: string]: unknown; }",
			"export type ValidationResult = { issues: Array<{ severity: string; code: string; path: string; entityId?: string; message: string }> };",
			"export interface ProjectBuilder { readonly spec: ResearchProjectSpec; describe(text: string): this; goal(title: string, build?: (g: any) => any): this; question(text: string, build?: (q: any) => any): this; hypothesis(claim: string, build?: (h: any) => any): this; workPackage(title: string, build?: (w: any) => any): this; experiment(title: string, build?: (e: any) => any): this; source(title: string, build?: (s: any) => any): this; evidence(summary: string, build?: (e: any) => any): this; decision(title: string, build?: (d: any) => any): this; report(title: string, build?: (r: any) => any): this; reviewRule(name: string, build?: (r: any) => any): this; view(title: string, build?: (v: any) => any): this; toSpec(): ResearchProjectSpec; validate(): ValidationResult; }",
			"export interface ExperimentPlan { schemaVersion: \"researchctl-experiment-plan/v1\"; id: string; experimentId: string; cases: any[]; ordering: { strategy: \"declared\" | \"randomized\" | \"blocked\"; seed?: number }; execution: { maxConcurrent: number; failFast: boolean } }",
			"export interface ExperimentCaseBuilder { specification(value: any): this; factors(value: Record<string, unknown>): this; replicates(value: number): this; }",
			"export interface ExperimentPlanBuilder { readonly spec: ExperimentPlan; experiment(id: string): this; case(id: string, build: (value: ExperimentCaseBuilder) => any): this; ordering(value: { strategy: \"declared\" | \"randomized\" | \"blocked\"; seed?: number }): this; execution(value: { maxConcurrent?: number; failFast?: boolean }): this; toSpec(): ExperimentPlan; validate(): { issues: Array<{ code: string; path: string; message: string }> }; }",
		},
		Functions: []ts.Function{
			{Name: "project", Params: []ts.Param{{Name: "id", Type: ts.String()}, {Name: "name", Type: ts.String()}}, Returns: ts.Named("ProjectBuilder")},
			{Name: "fromSpec", Params: []ts.Param{{Name: "spec", Type: ts.Any()}}, Returns: ts.Named("ProjectBuilder")},
			{Name: "validate", Params: []ts.Param{{Name: "spec", Type: ts.Any()}}, Returns: ts.Named("ValidationResult")},
			{Name: "experimentPlan", Params: []ts.Param{{Name: "id", Type: ts.String()}, {Name: "build", Type: ts.Any()}}, Returns: ts.Named("ExperimentPlanBuilder")},
			{Name: "fromExperimentPlan", Params: []ts.Param{{Name: "spec", Type: ts.Any()}}, Returns: ts.Named("ExperimentPlanBuilder")},
			{Name: "validateExperimentPlan", Params: []ts.Param{{Name: "spec", Type: ts.Any()}}, Returns: ts.Any()},
		},
	}
}

func (module) Loader(vm *goja.Runtime, moduleObj *goja.Object) {
	rt := &moduleRuntime{vm: vm}
	exports := moduleObj.Get("exports").(*goja.Object)
	rt.mustSet(exports, "project", rt.project)
	rt.mustSet(exports, "fromSpec", rt.fromSpec)
	rt.mustSet(exports, "validate", rt.validate)
	rt.mustSet(exports, "experimentPlan", rt.experimentPlan)
	rt.mustSet(exports, "fromExperimentPlan", rt.fromExperimentPlan)
	rt.mustSet(exports, "validateExperimentPlan", rt.validateExperimentPlan)
}

func init() { modules.Register(&module{}) }

type moduleRuntime struct{ vm *goja.Runtime }

func (m *moduleRuntime) mustSet(o *goja.Object, key string, value any) {
	if err := o.Set(key, value); err != nil {
		panic(m.vm.NewGoError(fmt.Errorf("researchctl: set export %s: %w", key, err)))
	}
}

func (m *moduleRuntime) project(id, name string) *goja.Object {
	p := &spec.ResearchProjectSpec{SchemaVersion: spec.SupportedSchemaVersion, Kind: spec.KindResearchProject, ID: spec.ID(id), Name: name}
	return m.projectBuilder(p)
}

func (m *moduleRuntime) fromSpec(v goja.Value) (*goja.Object, error) {
	var p spec.ResearchProjectSpec
	if err := m.vm.ExportTo(v, &p); err != nil {
		return nil, err
	}
	return m.projectBuilder(&p), nil
}

func (m *moduleRuntime) validate(v goja.Value) (validate.Result, error) {
	p, err := m.valueToSpec(v)
	if err != nil {
		return validate.Result{}, err
	}
	return validate.ValidateProject(p), nil
}

func (m *moduleRuntime) validateExperimentPlan(v goja.Value) (map[string]any, error) {
	plan, err := m.valueToExperimentPlan(v)
	if err != nil {
		return nil, err
	}
	return map[string]any{"issues": experimentplan.SortedIssues(experimentplan.Validate(*plan))}, nil
}

func (m *moduleRuntime) valueToSpec(v goja.Value) (*spec.ResearchProjectSpec, error) {
	if obj := v.ToObject(m.vm); obj != nil {
		if fn, ok := goja.AssertFunction(obj.Get("toSpec")); ok {
			out, err := fn(v)
			if err != nil {
				return nil, err
			}
			v = out
		}
	}
	var p spec.ResearchProjectSpec
	if err := m.vm.ExportTo(v, &p); err != nil {
		return nil, err
	}
	return &p, nil
}
