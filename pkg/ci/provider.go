package ci

import (
	"fmt"
	"io/fs"
	"os"
	"sync"

	"github.com/ContainerHive/ContainerHive/pkg/templating"
)

// Provider represents a CI provider with its template files.
type Provider struct {
	Name       string
	TemplateFS fs.FS
	Entrypoint string
	// DefaultImageName is the ContainerHive CLI image used when --image-name is
	// not set. Falls back to DockerHubImageName.
	DefaultImageName string
	// DefaultOptions are template option defaults specific to this provider.
	// They apply when the option is not set in the project's template_options.
	DefaultOptions map[string]string
}

const (
	// DockerHubImageName is the ContainerHive CLI image on Docker Hub.
	DockerHubImageName = "containerhive/containerhive"
	// GitLabImageName is the ContainerHive CLI image on the GitLab container registry.
	GitLabImageName = "registry.gitlab.com/containerhive/containerhive"
	// GHCRImageName is the ContainerHive CLI image on the GitHub Container Registry.
	GHCRImageName = "ghcr.io/containerhive/containerhive"
)

// ResolveDefaultImageName returns the default ContainerHive CLI image for the
// given provider.
func ResolveDefaultImageName(providerName string) string {
	p, err := GetProvider(providerName)
	if err != nil || p.DefaultImageName == "" {
		return DockerHubImageName
	}
	return p.DefaultImageName
}

var (
	providers   = make(map[string]*Provider)
	providersMu sync.RWMutex
)

// RegisterProvider registers a CI provider.
func RegisterProvider(p *Provider) {
	providersMu.Lock()
	defer providersMu.Unlock()
	providers[p.Name] = p
}

// GetProvider returns a registered provider by name.
func GetProvider(name string) (*Provider, error) {
	providersMu.RLock()
	defer providersMu.RUnlock()

	p, ok := providers[name]
	if !ok {
		return nil, fmt.Errorf("unknown CI provider: %q", name)
	}
	return p, nil
}

// Generate renders CI configuration for the given provider and context.
// If customTemplateDir is non-empty, templates are loaded from that directory
// instead of the provider's embedded templates.
func Generate(providerName string, ctx *CIContext, customTemplateDir string) ([]byte, error) {
	provider, err := GetProvider(providerName)
	if err != nil {
		return nil, err
	}

	templateFS := provider.TemplateFS
	if customTemplateDir != "" {
		templateFS = os.DirFS(customTemplateDir)
	}

	options := make(map[string]string, len(provider.DefaultOptions)+len(ctx.TemplateOptions))
	for k, v := range provider.DefaultOptions {
		options[k] = v
	}
	for k, v := range ctx.TemplateOptions {
		options[k] = v
	}

	if providerName == "gitlab" {
		if err := validateGitLabReportImages(ctx, options); err != nil {
			return nil, err
		}
	}

	return templating.RenderWithOptions(templateFS, provider.Entrypoint, ctx, options)
}

// validateGitLabReportImages rejects images named like the report or pages
// stage. The GitLab report job has no needs, so it only receives artifacts
// from jobs in earlier stages, and an image of that name would put its jobs
// in a stage that does not finish before the report starts.
func validateGitLabReportImages(ctx *CIContext, options map[string]string) error {
	if options["ci_report"] != "true" {
		return nil
	}
	for _, img := range ctx.Images {
		if img.Name == "report" || img.Name == "pages" {
			return fmt.Errorf("image name %q is reserved for the GitLab report stage; rename the image or set template_options.ci_report to false", img.Name)
		}
	}
	return nil
}
