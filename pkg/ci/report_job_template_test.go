package ci

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/ContainerHive/ContainerHive/pkg/model"
)

// gitlabMaxNeeds is the number of entries GitLab accepts in one job's needs.
const gitlabMaxNeeds = 50

func manyImagesProject(count int, options map[string]string) *model.ContainerHiveProject {
	images := make(map[string][]*model.Image, count)
	for i := range count {
		name := fmt.Sprintf("img%03d", i)
		images[name] = []*model.Image{{
			Name:       name,
			Identifier: name,
			Tags:       map[string]*model.Tag{"1": {Name: "1"}},
		}}
	}
	return &model.ContainerHiveProject{
		Config: model.HiveProjectConfig{
			Platforms:       []string{"linux/amd64", "linux/arm64"},
			TemplateOptions: options,
		},
		ImagesByName: images,
	}
}

func TestGitlabTemplate_ReportJobHasNoNeedsWithManyImages(t *testing.T) {
	tests := []struct {
		name    string
		options map[string]string
	}{
		{name: "defaults"},
		{name: "lint off", options: map[string]string{"ci_lint": "false"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, err := BuildCIContext(manyImagesProject(60, tt.options), false)
			if err != nil {
				t.Fatal(err)
			}
			ctx.ImageName = "registry.example.com/containerhive/ch"
			ctx.Version = "1.0.0"
			out, err := Generate("gitlab", ctx, "")
			if err != nil {
				t.Fatal(err)
			}

			var pipeline map[string]any
			if err := yaml.Unmarshal(out, &pipeline); err != nil {
				t.Fatalf("generated pipeline is not valid YAML: %v", err)
			}

			buildJobs := 0
			for name := range pipeline {
				if strings.HasPrefix(name, "build-") {
					buildJobs++
				}
			}
			if buildJobs != 120 {
				t.Fatalf("expected 120 build jobs, got %d", buildJobs)
			}

			report, ok := pipeline["report"].(map[string]any)
			if !ok {
				t.Fatal("pipeline has no report job")
			}
			if _, has := report["needs"]; has {
				t.Errorf("report job must not have needs, got %v", report["needs"])
			}
			if report["stage"] != "report" {
				t.Errorf("report job stage = %v, want report", report["stage"])
			}

			// Every stage except pages (which publishes the report) must run
			// before the report stage.
			var stages []string
			for _, s := range pipeline["stages"].([]any) {
				stages = append(stages, s.(string))
			}
			reportIdx := slices.Index(stages, "report")
			if reportIdx < 0 {
				t.Fatalf("stages %v do not contain report", stages)
			}
			for name, job := range pipeline {
				jobMap, ok := job.(map[string]any)
				if !ok || strings.HasPrefix(name, ".") || name == "report" || name == "pages" {
					continue
				}
				stage, hasStage := jobMap["stage"].(string)
				if !hasStage {
					continue
				}
				if idx := slices.Index(stages, stage); idx < 0 || idx >= reportIdx {
					t.Errorf("job %s in stage %q does not run before report (stages %v)", name, stage, stages)
				}
			}
			if after := stages[reportIdx+1:]; !slices.Equal(after, []string{"pages"}) {
				t.Errorf("only pages may follow the report stage, got %v", after)
			}

			for name, job := range pipeline {
				jobMap, ok := job.(map[string]any)
				if !ok {
					continue
				}
				needs, _ := jobMap["needs"].([]any)
				if len(needs) > gitlabMaxNeeds {
					t.Errorf("job %s has %d needs, GitLab allows %d", name, len(needs), gitlabMaxNeeds)
				}
			}
		})
	}
}
