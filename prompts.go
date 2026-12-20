package mlflow

import (
	"context"
	"fmt"
	"strings"
)

// Prompt tag keys (MLflow's own constants; see mlflow/prompt/constants.py).
const (
	promptIsPromptTag = "mlflow.prompt.is_prompt"
	promptTextTag     = "mlflow.prompt.text"
	promptTypeTag     = "_mlflow_prompt_type"
)

// promptSourcePlaceholder is the source value prompt versions use. The MLflow
// server requires a source on model-versions/create, but prompt content lives
// in tags, not artifacts, so it accepts only this placeholder (see
// _validate_prompt_source in mlflow/server/handlers.py).
const promptSourcePlaceholder = "dummy-source"

// PromptType is the type of a prompt.
type PromptType string

// The prompt types MLflow recognizes.
const (
	PromptTypeText PromptType = "text"
	PromptTypeChat PromptType = "chat"
)

// Prompts provides access to the MLflow prompt registry.
//
// A prompt is a registered model tagged mlflow.prompt.is_prompt whose model
// version carries the prompt text in the mlflow.prompt.text tag. This matches
// MLflow's own prompt model (the content lives in the tag, not a model
// artifact, so no artifact upload is required).
type Prompts struct {
	c *Client
}

// Prompt is prompt metadata (a registered model tagged mlflow.prompt.is_prompt).
type Prompt struct {
	Name        string
	Description string
	Tags        []Tag
}

// PromptVersion is a single prompt version.
type PromptVersion struct {
	Name     string
	Version  string
	Template string
	Tags     []Tag
}

// PromptVersionRef identifies a prompt version for trace linkage. The version
// is a string on the wire (MLflow models versions as strings).
type PromptVersionRef struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// RegisterPromptRequest describes a prompt registration.
type RegisterPromptRequest struct {
	Name        string
	Template    string     // the prompt text (text type) or JSON-encoded messages (chat type)
	Type        PromptType // text (default) or chat
	Description string
	Tags        []Tag
}

// Register creates a prompt, or a new version of an existing prompt. The
// registered model is tagged mlflow.prompt.is_prompt; the new version carries
// mlflow.prompt.is_prompt, _mlflow_prompt_type and mlflow.prompt.text tags.
func (s *Prompts) Register(ctx context.Context, req *RegisterPromptRequest) (*PromptVersion, error) {
	// Ensure the registered model exists and is tagged as a prompt.
	if _, err := s.c.Registry.CreateModel(ctx, CreateModelRequest{
		Name:        req.Name,
		Description: req.Description,
		Tags:        withTag(req.Tags, promptIsPromptTag, "true"),
	}); err != nil {
		if !IsResourceAlreadyExists(err) {
			return nil, err
		}
		// The model already exists: it must already be a prompt.
		m, err := s.c.Registry.Model(ctx, req.Name)
		if err != nil {
			return nil, fmt.Errorf("mlflow: check model %q: %w", req.Name, err)
		}
		if !modelIsPrompt(m) {
			return nil, fmt.Errorf("mlflow: model %q exists and is not a prompt", req.Name)
		}
	}

	promptType := req.Type
	if promptType == "" {
		promptType = PromptTypeText
	}

	mv, err := s.c.Registry.CreateModelVersion(ctx, &CreateModelVersionRequest{
		Name:        req.Name,
		Source:      promptSourcePlaceholder,
		Description: req.Description,
		Tags:        promptVersionTags(req.Tags, promptType, req.Template),
	})
	if err != nil {
		return nil, err
	}
	return &PromptVersion{
		Name:     mv.Name,
		Version:  mv.Version,
		Template: req.Template,
		Tags:     mv.Tags,
	}, nil
}

// Search lists prompt metadata (registered models tagged
// mlflow.prompt.is_prompt=true).
func (s *Prompts) Search(ctx context.Context) ([]Prompt, error) {
	resp, err := s.c.Registry.SearchModels(ctx, SearchModelsRequest{
		Filter: fmt.Sprintf("tag.%s = 'true'", promptIsPromptTag),
	})
	if err != nil {
		return nil, err
	}
	prompts := make([]Prompt, 0, len(resp.RegisteredModels))
	for _, m := range resp.RegisteredModels {
		prompts = append(prompts, Prompt{Name: m.Name, Description: m.Description, Tags: m.Tags})
	}
	return prompts, nil
}

// Load returns the prompt text for a reference. Accepted forms: "name",
// "name@alias", "prompts:/name@alias", and "prompts:/name/version".
func (s *Prompts) Load(ctx context.Context, ref string) (string, error) {
	name, alias, version := ParsePromptRef(ref)
	switch {
	case alias != "":
		mv, err := s.c.Registry.ModelByAlias(ctx, name, alias)
		if err != nil {
			return "", err
		}
		return mv.PromptText(), nil
	case version != "":
		mv, err := s.c.Registry.ModelVersion(ctx, name, version)
		if err != nil {
			return "", err
		}
		return mv.PromptText(), nil
	default:
		m, err := s.c.Registry.Model(ctx, name)
		if err != nil {
			return "", err
		}
		return m.PromptText(), nil
	}
}

// ParsePromptRef parses a prompt reference into name, alias and version. At
// most one of alias or version is set. It accepts "name", "name@alias",
// "prompts:/name@alias", "prompts:/name/version", and "name/version".
func ParsePromptRef(ref string) (name, alias, version string) {
	ref = strings.TrimPrefix(ref, "prompts:/")
	if i := strings.LastIndex(ref, "@"); i >= 0 {
		return ref[:i], ref[i+1:], ""
	}
	if i := strings.LastIndex(ref, "/"); i >= 0 {
		return ref[:i], "", ref[i+1:]
	}
	return ref, "", ""
}

func modelIsPrompt(m *RegisteredModel) bool {
	for _, t := range m.Tags {
		if t.Key == promptIsPromptTag && t.Value == "true" {
			return true
		}
	}
	return false
}

func promptVersionTags(tags []Tag, promptType PromptType, template string) []Tag {
	out := withTag(tags, promptIsPromptTag, "true")
	out = withTag(out, promptTypeTag, string(promptType))
	out = withTag(out, promptTextTag, template)
	return out
}

func withTag(tags []Tag, key, value string) []Tag {
	out := make([]Tag, 0, len(tags)+1)
	out = append(out, tags...)
	return append(out, Tag{Key: key, Value: value})
}
