package ci

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/ContainerHive/ContainerHive/internal/buildkit"
	"github.com/ContainerHive/ContainerHive/pkg/model"
	"github.com/ContainerHive/ContainerHive/pkg/platform"
)

func TestBuildCIContext_NoDeps(t *testing.T) {
	project := &model.ContainerHiveProject{
		Config: model.HiveProjectConfig{
			Platforms: []string{"linux/amd64", "linux/arm64"},
		},
		ImagesByName: map[string][]*model.Image{
			"app": {{
				Name:      "app",
				Tags:      map[string]*model.Tag{"latest": {Name: "latest"}},
				DependsOn: nil,
			}},
		},
	}

	ctx, err := BuildCIContext(project, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(ctx.Images) != 1 {
		t.Fatalf("expected 1 image, got %d", len(ctx.Images))
	}
	if ctx.Images[0].Name != "app" {
		t.Errorf("expected image name 'app', got %q", ctx.Images[0].Name)
	}
	if ctx.Images[0].Depth != 0 {
		t.Errorf("expected depth 0, got %d", ctx.Images[0].Depth)
	}
	if !reflect.DeepEqual(ctx.Images[0].Platforms, []string{"amd64", "arm64"}) {
		t.Errorf("unexpected platforms: %v", ctx.Images[0].Platforms)
	}
	if len(ctx.Images[0].Dependencies) != 0 {
		t.Errorf("expected no dependencies, got %v", ctx.Images[0].Dependencies)
	}
}

func TestBuildCIContext_WithDeps(t *testing.T) {
	project := &model.ContainerHiveProject{
		Config: model.HiveProjectConfig{
			Platforms: []string{"linux/amd64"},
		},
		ImagesByName: map[string][]*model.Image{
			"base": {{
				Name: "base",
				Tags: map[string]*model.Tag{"latest": {Name: "latest"}},
			}},
			"app": {{
				Name:      "app",
				Tags:      map[string]*model.Tag{"v1": {Name: "v1"}},
				DependsOn: []string{"base"},
			}},
		},
	}

	ctx, err := BuildCIContext(project, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(ctx.Images) != 2 {
		t.Fatalf("expected 2 images, got %d", len(ctx.Images))
	}

	// base should come first (depth 0)
	if ctx.Images[0].Name != "base" || ctx.Images[0].Depth != 0 {
		t.Errorf("expected base at depth 0, got %q at depth %d", ctx.Images[0].Name, ctx.Images[0].Depth)
	}

	// app should be second (depth 1)
	if ctx.Images[1].Name != "app" || ctx.Images[1].Depth != 1 {
		t.Errorf("expected app at depth 1, got %q at depth %d", ctx.Images[1].Name, ctx.Images[1].Depth)
	}
	if !reflect.DeepEqual(ctx.Images[1].Dependencies, []string{"base"}) {
		t.Errorf("expected dependencies [base], got %v", ctx.Images[1].Dependencies)
	}
}

func TestBuildCIContext_ImagePlatformOverride(t *testing.T) {
	project := &model.ContainerHiveProject{
		Config: model.HiveProjectConfig{
			Platforms: []string{"linux/amd64", "linux/arm64"},
		},
		ImagesByName: map[string][]*model.Image{
			"special": {{
				Name:      "special",
				Tags:      map[string]*model.Tag{"latest": {Name: "latest"}},
				Platforms: []string{"linux/amd64"},
			}},
		},
	}

	ctx, err := BuildCIContext(project, false)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(ctx.Images[0].Platforms, []string{"amd64"}) {
		t.Errorf("expected [amd64], got %v", ctx.Images[0].Platforms)
	}
}

// TestBuildCIContext_RejectsReportStageImageNames covers images named like the
// report or pages stage: the report job has no needs, so it would not wait for
// their jobs or receive their artifacts.
func TestBuildCIContext_RejectsReportStageImageNames(t *testing.T) {
	for _, name := range []string{"report", "pages"} {
		t.Run(name, func(t *testing.T) {
			project := &model.ContainerHiveProject{
				Config: model.HiveProjectConfig{Platforms: []string{"linux/amd64"}},
				ImagesByName: map[string][]*model.Image{
					name: {{Name: name, Tags: map[string]*model.Tag{"v1": {Name: "v1"}}}},
				},
			}
			_, err := BuildCIContext(project, false)
			if err == nil || !strings.Contains(err.Error(), "reserved") {
				t.Fatalf("expected a reserved name error, got %v", err)
			}
		})
	}
}

func TestBuildCIContext_StagesSkipFixedStageNames(t *testing.T) {
	project := &model.ContainerHiveProject{
		Config: model.HiveProjectConfig{Platforms: []string{"linux/amd64"}},
		ImagesByName: map[string][]*model.Image{
			"lint": {{Name: "lint", Tags: map[string]*model.Tag{"v1": {Name: "v1"}}}},
			"app":  {{Name: "app", Tags: map[string]*model.Tag{"v1": {Name: "v1"}}}},
		},
	}
	ctx, err := BuildCIContext(project, false)
	if err != nil {
		t.Fatal(err)
	}
	if expected := []string{"app"}; !reflect.DeepEqual(ctx.Stages, expected) {
		t.Errorf("expected stages %v, got %v", expected, ctx.Stages)
	}
}

// TestBuildCIContext_StagesKeepDisabledFixedStageNames covers an image named
// like a fixed stage whose job is switched off: nothing else defines that
// stage, so the image stage must stay.
func TestBuildCIContext_StagesKeepDisabledFixedStageNames(t *testing.T) {
	tests := []struct {
		name    string
		options map[string]string
		names   []string
		want    []string
	}{
		{name: "lint and report on", names: []string{"app", "lint"}, want: []string{"app"}},
		{name: "lint off", options: map[string]string{"ci_lint": "false"}, names: []string{"app", "lint"}, want: []string{"app", "lint"}},
		{name: "report off", options: map[string]string{"ci_report": "false"}, names: []string{"app", "lint", "report", "pages"}, want: []string{"app", "pages", "report"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tag := map[string]*model.Tag{"v1": {Name: "v1"}}
			project := &model.ContainerHiveProject{
				Config:       model.HiveProjectConfig{Platforms: []string{"linux/amd64"}, TemplateOptions: tt.options},
				ImagesByName: map[string][]*model.Image{},
			}
			for _, name := range tt.names {
				project.ImagesByName[name] = []*model.Image{{Name: name, Tags: tag}}
			}
			ctx, err := BuildCIContext(project, false)
			if err != nil {
				t.Fatal(err)
			}
			got := slices.Clone(ctx.Stages)
			slices.Sort(got)
			if !slices.Equal(got, tt.want) {
				t.Errorf("stages = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBuildCIContext_Stages(t *testing.T) {
	project := &model.ContainerHiveProject{
		Config: model.HiveProjectConfig{
			Platforms: []string{"linux/amd64"},
		},
		ImagesByName: map[string][]*model.Image{
			"alpha": {{Name: "alpha", Tags: map[string]*model.Tag{"v1": {Name: "v1"}}}},
			"beta":  {{Name: "beta", Tags: map[string]*model.Tag{"v1": {Name: "v1"}}, DependsOn: []string{"alpha"}}},
		},
	}

	ctx, err := BuildCIContext(project, false)
	if err != nil {
		t.Fatal(err)
	}
	expected := []string{"alpha", "beta"}
	if !reflect.DeepEqual(ctx.Stages, expected) {
		t.Errorf("expected stages %v, got %v", expected, ctx.Stages)
	}
}

func TestResolvePlatforms(t *testing.T) {
	t.Run("strips linux prefix", func(t *testing.T) {
		img := &model.Image{Platforms: []string{"linux/amd64", "linux/arm64"}}
		result := resolvePlatforms([]*model.Image{img}, nil)
		if !reflect.DeepEqual(result, []string{"amd64", "arm64"}) {
			t.Errorf("expected [amd64 arm64], got %v", result)
		}
	})

	t.Run("falls back to project defaults", func(t *testing.T) {
		img := &model.Image{}
		result := resolvePlatforms([]*model.Image{img}, []string{"linux/amd64"})
		if !reflect.DeepEqual(result, []string{"amd64"}) {
			t.Errorf("expected [amd64], got %v", result)
		}
	})

	t.Run("platform without prefix", func(t *testing.T) {
		img := &model.Image{Platforms: []string{"amd64"}}
		result := resolvePlatforms([]*model.Image{img}, nil)
		if !reflect.DeepEqual(result, []string{"amd64"}) {
			t.Errorf("expected [amd64], got %v", result)
		}
	})

	t.Run("keeps full value when more than an arch remains", func(t *testing.T) {
		img := &model.Image{Platforms: []string{"linux/amd64", "linux/arm/v7", "windows/amd64"}}
		result := resolvePlatforms([]*model.Image{img}, nil)
		want := []string{"amd64", "linux/arm/v7", "windows/amd64"}
		if !reflect.DeepEqual(result, want) {
			t.Errorf("expected %v, got %v", want, result)
		}
		for i, p := range result {
			if got := platform.Normalize(p); got != img.Platforms[i] {
				t.Errorf("Normalize(%q) = %q, want %q", p, got, img.Platforms[i])
			}
		}
	})

	t.Run("includes variant-only platforms", func(t *testing.T) {
		img := &model.Image{
			Platforms: []string{"linux/amd64"},
			Variants: map[string]*model.ImageVariant{
				"riscv": {Name: "riscv", TagSuffix: "-riscv", Platforms: []string{"linux/riscv64"}},
			},
		}
		result := resolvePlatforms([]*model.Image{img}, nil)
		if !reflect.DeepEqual(result, []string{"amd64", "riscv64"}) {
			t.Errorf("expected [amd64 riscv64], got %v", result)
		}
	})

	t.Run("restricting variant does not drop base platforms", func(t *testing.T) {
		img := &model.Image{
			Variants: map[string]*model.ImageVariant{
				"aspire": {Name: "aspire", TagSuffix: "-aspire", Platforms: []string{"linux/amd64"}},
			},
		}
		result := resolvePlatforms([]*model.Image{img}, []string{"linux/amd64", "linux/arm64"})
		if !reflect.DeepEqual(result, []string{"amd64", "arm64"}) {
			t.Errorf("expected [amd64 arm64], got %v", result)
		}
	})

	t.Run("deduplicates across images with the same name", func(t *testing.T) {
		images := []*model.Image{
			{Platforms: []string{"linux/amd64"}},
			{Platforms: []string{"linux/amd64", "linux/arm64"}},
		}
		result := resolvePlatforms(images, nil)
		if !reflect.DeepEqual(result, []string{"amd64", "arm64"}) {
			t.Errorf("expected [amd64 arm64], got %v", result)
		}
	})
}

func TestCalculateDepths_Circular(t *testing.T) {
	imageNames := map[string]bool{"a": true, "b": true}
	deps := map[string][]string{
		"a": {"b"},
		"b": {"a"},
	}
	depths := calculateDepths(imageNames, deps)
	if depths["a"] != depths["b"] {
		t.Errorf("circular deps should have same depth, got a=%d b=%d", depths["a"], depths["b"])
	}
}

func TestBuildCIContext_DefaultTemplateOptions(t *testing.T) {
	project := &model.ContainerHiveProject{
		Config: model.HiveProjectConfig{
			Platforms: []string{"linux/amd64"},
		},
		ImagesByName: map[string][]*model.Image{
			"app": {{Name: "app", Tags: map[string]*model.Tag{"latest": {Name: "latest"}}}},
		},
	}

	ctx, err := BuildCIContext(project, false)
	if err != nil {
		t.Fatal(err)
	}

	if ctx.TemplateOptions["ci_cancel_outdated"] != "true" {
		t.Errorf("expected default ci_cancel_outdated 'true', got %q", ctx.TemplateOptions["ci_cancel_outdated"])
	}
	if ctx.TemplateOptions["ci_buildkit_image"] != buildkit.DefaultImage {
		t.Errorf("expected default ci_buildkit_image %q, got %q", buildkit.DefaultImage, ctx.TemplateOptions["ci_buildkit_image"])
	}
	if ctx.TemplateOptions["ci_buildkit_version"] != buildkit.DefaultTag {
		t.Errorf("expected default ci_buildkit_version %q, got %q", buildkit.DefaultTag, ctx.TemplateOptions["ci_buildkit_version"])
	}
	if v, ok := ctx.TemplateOptions["ci_dind_image"]; ok {
		t.Errorf("expected no provider-independent ci_dind_image default, got %q", v)
	}
	if ctx.TemplateOptions["ci_lint"] != "true" {
		t.Errorf("expected default ci_lint 'true', got %q", ctx.TemplateOptions["ci_lint"])
	}
	if ctx.TemplateOptions["ci_report"] != "true" {
		t.Errorf("expected default ci_report 'true', got %q", ctx.TemplateOptions["ci_report"])
	}
	if ctx.TemplateOptions["ci_sbom_generate_cpes"] != "true" {
		t.Errorf("expected default ci_sbom_generate_cpes 'true', got %q", ctx.TemplateOptions["ci_sbom_generate_cpes"])
	}
	if ctx.TemplateOptions["ci_build_shards"] != "1" {
		t.Errorf("expected default ci_build_shards '1', got %q", ctx.TemplateOptions["ci_build_shards"])
	}
	if ctx.TemplateOptions["ci_test_shards"] != "1" {
		t.Errorf("expected default ci_test_shards '1', got %q", ctx.TemplateOptions["ci_test_shards"])
	}
}

func TestBuildCIContext_ShardOptionOverride(t *testing.T) {
	project := &model.ContainerHiveProject{
		Config: model.HiveProjectConfig{
			Platforms: []string{"linux/amd64"},
			TemplateOptions: map[string]string{
				"ci_build_shards": "5",
			},
		},
		ImagesByName: map[string][]*model.Image{
			"app": {{Name: "app", Tags: map[string]*model.Tag{"latest": {Name: "latest"}}}},
		},
	}

	ctx, err := BuildCIContext(project, false)
	if err != nil {
		t.Fatal(err)
	}
	if ctx.TemplateOptions["ci_build_shards"] != "5" {
		t.Errorf("expected ci_build_shards '5', got %q", ctx.TemplateOptions["ci_build_shards"])
	}
	if ctx.TemplateOptions["ci_test_shards"] != "1" {
		t.Errorf("expected ci_test_shards default '1' unaffected, got %q", ctx.TemplateOptions["ci_test_shards"])
	}
}

func TestBuildCIContext_InvalidShardOptionErrors(t *testing.T) {
	tests := []struct {
		name  string
		value string
	}{
		{"non-numeric", "not-a-number"},
		{"zero", "0"},
		{"negative", "-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			project := &model.ContainerHiveProject{
				Config: model.HiveProjectConfig{
					Platforms:       []string{"linux/amd64"},
					TemplateOptions: map[string]string{"ci_build_shards": tt.value},
				},
				ImagesByName: map[string][]*model.Image{
					"app": {{Name: "app", Tags: map[string]*model.Tag{"latest": {Name: "latest"}}}},
				},
			}

			if _, err := BuildCIContext(project, false); err == nil {
				t.Errorf("expected an error for ci_build_shards=%q, got nil", tt.value)
			}
		})
	}
}

func TestBuildCIContext_UserOverridesTemplateOptions(t *testing.T) {
	project := &model.ContainerHiveProject{
		Config: model.HiveProjectConfig{
			Platforms: []string{"linux/amd64"},
			TemplateOptions: map[string]string{
				"ci_buildkit_image": "registry.io/buildkit",
				"ci_report":         "false",
				"custom_var":        "custom_value",
			},
		},
		ImagesByName: map[string][]*model.Image{
			"app": {{Name: "app", Tags: map[string]*model.Tag{"latest": {Name: "latest"}}}},
		},
	}

	ctx, err := BuildCIContext(project, false)
	if err != nil {
		t.Fatal(err)
	}

	if ctx.TemplateOptions["ci_buildkit_image"] != "registry.io/buildkit" {
		t.Errorf("expected user override 'registry.io/buildkit', got %q", ctx.TemplateOptions["ci_buildkit_image"])
	}
	if ctx.TemplateOptions["ci_buildkit_version"] != buildkit.Version {
		t.Errorf("expected exact version %q for a custom image, got %q", buildkit.Version, ctx.TemplateOptions["ci_buildkit_version"])
	}
	if ctx.TemplateOptions["custom_var"] != "custom_value" {
		t.Errorf("expected custom_var 'custom_value', got %q", ctx.TemplateOptions["custom_var"])
	}
	if ctx.TemplateOptions["ci_report"] != "false" {
		t.Errorf("expected user override ci_report 'false', got %q", ctx.TemplateOptions["ci_report"])
	}
}

func TestBuildCIContext_VariantTags(t *testing.T) {
	project := &model.ContainerHiveProject{
		Config: model.HiveProjectConfig{
			Platforms: []string{"linux/amd64"},
		},
		ImagesByName: map[string][]*model.Image{
			"app": {{
				Name: "app",
				Tags: map[string]*model.Tag{
					"1.0": {Name: "1.0"},
					"2.0": {Name: "2.0"},
				},
				Variants: map[string]*model.ImageVariant{
					"node": {Name: "node", TagSuffix: "-node"},
				},
			}},
		},
	}

	ctx, err := BuildCIContext(project, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(ctx.Images) != 1 {
		t.Fatalf("expected 1 image, got %d", len(ctx.Images))
	}

	expected := []string{"1.0", "1.0-node", "2.0", "2.0-node"}
	if !reflect.DeepEqual(ctx.Images[0].Tags, expected) {
		t.Errorf("expected tags %v, got %v", expected, ctx.Images[0].Tags)
	}
}

func TestBuildCIContext_VariantTagsDeduplicated(t *testing.T) {
	project := &model.ContainerHiveProject{
		Config: model.HiveProjectConfig{
			Platforms: []string{"linux/amd64"},
		},
		ImagesByName: map[string][]*model.Image{
			"app": {
				{
					Name: "app",
					Tags: map[string]*model.Tag{"1.0": {Name: "1.0"}},
					Variants: map[string]*model.ImageVariant{
						"node": {Name: "node", TagSuffix: "-node"},
					},
				},
				{
					Name: "app",
					Tags: map[string]*model.Tag{"1.0": {Name: "1.0"}},
					Variants: map[string]*model.ImageVariant{
						"slim": {Name: "slim", TagSuffix: "-slim"},
					},
				},
			},
		},
	}

	ctx, err := BuildCIContext(project, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(ctx.Images) != 1 {
		t.Fatalf("expected 1 image, got %d", len(ctx.Images))
	}

	expected := []string{"1.0", "1.0-node", "1.0-slim"}
	if !reflect.DeepEqual(ctx.Images[0].Tags, expected) {
		t.Errorf("expected tags %v, got %v", expected, ctx.Images[0].Tags)
	}
}

func TestBuildCIContext_ShardCountCapping(t *testing.T) {
	tests := []struct {
		name             string
		requestedBuild   string
		requestedTest    string
		tags             map[string]*model.Tag
		variants         map[string]*model.ImageVariant
		wantBuildShards  int
		wantTestShards   int
		wantShardUnits   int
	}{
		{
			name:           "capped at unit count",
			requestedBuild: "6",
			requestedTest:  "6",
			tags:           map[string]*model.Tag{"a": {Name: "a"}, "b": {Name: "b"}},
			variants:       map[string]*model.ImageVariant{"node": {Name: "node", TagSuffix: "-node"}},
			// 2 tags × (1+1 variant) = 4 units
			wantBuildShards: 4,
			wantTestShards:  4,
			wantShardUnits:  4,
		},
		{
			name:           "requested below units unchanged",
			requestedBuild: "2",
			requestedTest:  "3",
			tags:           map[string]*model.Tag{"a": {Name: "a"}, "b": {Name: "b"}, "c": {Name: "c"}},
			variants:       map[string]*model.ImageVariant{"node": {Name: "node", TagSuffix: "-node"}},
			// 3 tags × (1+1) = 6 units
			wantBuildShards: 2,
			wantTestShards:  3,
			wantShardUnits:  6,
		},
		{
			name:           "single unit always floor 1",
			requestedBuild: "4",
			requestedTest:  "4",
			tags:           map[string]*model.Tag{"1.0": {Name: "1.0"}},
			// 1 tag × 1 = 1 unit
			wantBuildShards: 1,
			wantTestShards:  1,
			wantShardUnits:  1,
		},
		{
			name:           "defaults produce 1",
			requestedBuild: "1",
			requestedTest:  "1",
			tags:           map[string]*model.Tag{"1.0": {Name: "1.0"}},
			wantBuildShards: 1,
			wantTestShards:  1,
			wantShardUnits:  1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			project := &model.ContainerHiveProject{
				Config: model.HiveProjectConfig{
					Platforms: []string{"linux/amd64"},
					TemplateOptions: map[string]string{
						"ci_build_shards": tt.requestedBuild,
						"ci_test_shards":  tt.requestedTest,
					},
				},
				ImagesByName: map[string][]*model.Image{
					"app": {{
						Name:     "app",
						Tags:     tt.tags,
						Variants: tt.variants,
					}},
				},
			}

			ctx, err := BuildCIContext(project, false)
			if err != nil {
				t.Fatal(err)
			}
			if len(ctx.Images) != 1 {
				t.Fatalf("expected 1 image, got %d", len(ctx.Images))
			}

			img := ctx.Images[0]
			if img.ShardUnits != tt.wantShardUnits {
				t.Errorf("ShardUnits: got %d, want %d", img.ShardUnits, tt.wantShardUnits)
			}
			if img.BuildShards != tt.wantBuildShards {
				t.Errorf("BuildShards: got %d, want %d", img.BuildShards, tt.wantBuildShards)
			}
			if img.TestShards != tt.wantTestShards {
				t.Errorf("TestShards: got %d, want %d", img.TestShards, tt.wantTestShards)
			}
		})
	}
}

func TestBuildCIContext_Aliases(t *testing.T) {
	project := &model.ContainerHiveProject{
		Config: model.HiveProjectConfig{
			Platforms: []string{"linux/amd64"},
		},
		ImagesByName: map[string][]*model.Image{
			"app": {{
				Name: "app",
				Tags: map[string]*model.Tag{
					"1.2.3":     {Name: "1.2.3"},
					"1.2.4":     {Name: "1.2.4"},
					"2.0.0-rc1": {Name: "2.0.0-rc1", IsPrerelease: true},
				},
				Variants: map[string]*model.ImageVariant{
					"alpine": {Name: "alpine", TagSuffix: "-alpine"},
				},
				LatestAlias: &model.LatestAliasConfig{Tag: "latest"},
			}},
		},
	}

	ctx, err := BuildCIContext(project, false)
	if err != nil {
		t.Fatal(err)
	}

	expected := map[string]string{
		"1.2":           "1.2.4",
		"1":             "1.2.4",
		"1.2-alpine":    "1.2.4-alpine",
		"1-alpine":      "1.2.4-alpine",
		"latest":        "1.2.4",
		"latest-alpine": "1.2.4-alpine",
	}
	if !reflect.DeepEqual(ctx.Images[0].Aliases, expected) {
		t.Errorf("expected aliases %v, got %v", expected, ctx.Images[0].Aliases)
	}
}

func TestBuildCIContext_NoAliases(t *testing.T) {
	project := &model.ContainerHiveProject{
		Config: model.HiveProjectConfig{Platforms: []string{"linux/amd64"}},
		ImagesByName: map[string][]*model.Image{
			"app": {{Name: "app", Tags: map[string]*model.Tag{"edge": {Name: "edge"}}}},
		},
	}

	ctx, err := BuildCIContext(project, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(ctx.Images[0].Aliases) != 0 {
		t.Errorf("expected no aliases, got %v", ctx.Images[0].Aliases)
	}
}

func TestBuildCIContext_ReadmePath(t *testing.T) {
	tests := []struct {
		name   string
		images []*model.Image
		want   string
	}{
		{name: "no readme", images: []*model.Image{{Name: "app", Tags: map[string]*model.Tag{"edge": {Name: "edge"}}}}, want: ""},
		{name: "readme", images: []*model.Image{{Name: "app", ReadmePath: "images/app/README.md", Tags: map[string]*model.Tag{"edge": {Name: "edge"}}}}, want: "images/app/README.md"},
		{name: "first non-empty wins", images: []*model.Image{
			{Name: "app", Tags: map[string]*model.Tag{"1": {Name: "1"}}},
			{Name: "app", ReadmePath: "images/app/2/README.md", Tags: map[string]*model.Tag{"2": {Name: "2"}}},
		}, want: "images/app/2/README.md"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			project := &model.ContainerHiveProject{
				Config:       model.HiveProjectConfig{Platforms: []string{"linux/amd64"}},
				ImagesByName: map[string][]*model.Image{"app": tt.images},
			}

			ctx, err := BuildCIContext(project, false)
			if err != nil {
				t.Fatal(err)
			}
			if got := ctx.Images[0].ReadmePath; got != tt.want {
				t.Errorf("ReadmePath = %q, want %q", got, tt.want)
			}
		})
	}
}
