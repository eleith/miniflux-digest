package config

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"miniflux-digest/internal/themes"
	"miniflux-digest/internal/utils"

	"github.com/go-playground/validator/v10"
	"github.com/go-viper/mapstructure/v2"
	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
	"github.com/robfig/cron/v3"
)

// https://github.com/go-co-op/gocron/issues/826
func IsValidGocronSchedule(s string) bool {
	standardParser := cron.NewParser(cron.SecondOptional | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor)
	_, err := standardParser.Parse(s)
	if err == nil {
		return true
	}

	_, err = cron.ParseStandard(s)
	return err == nil
}

type ConfigMiniflux struct {
	Host     string `koanf:"host" validate:"required"`
	ApiToken string `koanf:"api_token" validate:"required"`
}

type ConfigDigestEmail struct {
	To          string `koanf:"to" validate:"omitempty,email"`
	From        string `koanf:"from" validate:"omitempty,email"`
	AttachFiles *bool  `koanf:"attach_files"`
}

type ConfigSmtp struct {
	Host     string `koanf:"host"`
	Port     int    `koanf:"port" validate:"omitempty,min=1,max=65535"`
	User     string `koanf:"user"`
	Password string `koanf:"password"`
	SSL      bool   `koanf:"ssl"`
}

type ConfigCategory struct {
	Title       string `koanf:"title" validate:"required"`
	Description string `koanf:"description"`
}

type ConfigFilters struct {
	Logic                 string   `koanf:"logic" validate:"omitempty,oneof=AND OR"`
	FeedTitles            []string `koanf:"feed_titles"`
	CategoryTitles        []string `koanf:"category_titles"`
	SiteURLs              []string `koanf:"site_urls"`
	FeedURLs              []string `koanf:"feed_urls"`
	EntryURLs             []string `koanf:"entry_urls"`
	FeedTitlePatterns     []string `koanf:"feed_title_patterns"`
	CategoryTitlePatterns []string `koanf:"category_title_patterns"`
	SiteURLPatterns       []string `koanf:"site_url_patterns"`
	FeedURLPatterns       []string `koanf:"feed_url_patterns"`
	EntryURLPatterns      []string `koanf:"entry_url_patterns"`
}

type ConfigDigest struct {
	Title        string            `koanf:"title" validate:"required"`
	Email        ConfigDigestEmail `koanf:"email"`
	Schedule     string            `koanf:"schedule" validate:"required,gocron"`
	Host         string            `koanf:"host" validate:"omitempty,url"`
	Compress     *bool             `koanf:"compress"`
	View         string            `koanf:"view" validate:"oneof=date category ai"`
	MarkAsRead   bool              `koanf:"mark_as_read"`
	RunOnStartup bool              `koanf:"run_on_startup"`
	SendIfEmpty  *bool             `koanf:"send_if_empty"`
	Filters      ConfigFilters     `koanf:"filters"`
	Categories   []ConfigCategory  `koanf:"categories" validate:"dive"`
}

const defaultAIModel = "gemini-3.5-flash-lite"

type ConfigAI struct {
	ApiKey        string `koanf:"api_key"`
	Model         string `koanf:"model"`
	ThinkingLevel string `koanf:"thinking_level" validate:"omitempty,oneof=minimal low medium high xhigh"`
}

func (c ConfigAI) EffectiveModel() string {
	if c.Model == "" {
		return defaultAIModel
	}
	return c.Model
}

type ConfigUI struct {
	Theme string `koanf:"theme" validate:"omitempty,known_theme"`
}

type Config struct {
	Miniflux ConfigMiniflux `koanf:"miniflux"`
	Smtp     ConfigSmtp     `koanf:"smtp"`
	Digests  []ConfigDigest `koanf:"digests" validate:"min=1,dive"`
	AI       ConfigAI       `koanf:"ai"`
	UI       ConfigUI       `koanf:"ui"`
}

func (c *Config) Validate() error {
	model := strings.TrimPrefix(c.AI.EffectiveModel(), "models/")
	level := c.AI.ThinkingLevel
	switch {
	case model == defaultAIModel && level == "xhigh", model == "gemini-4-hydrogen" && level == "minimal":
		return fmt.Errorf("configuration validation failed: ai.thinking_level %s is not supported by %s", level, model)
	}

	validate := validator.New()
	if err := validate.RegisterValidation("gocron", func(fl validator.FieldLevel) bool {
		return IsValidGocronSchedule(fl.Field().String())
	}); err != nil {
		return fmt.Errorf("failed to register gocron validator: %w", err)
	}

	themeIDs, err := themes.IDs()
	if err != nil {
		return fmt.Errorf("load digest themes: %w", err)
	}
	if err := validate.RegisterValidation("known_theme", func(fl validator.FieldLevel) bool {
		return slices.Contains(themeIDs, fl.Field().String())
	}); err != nil {
		return fmt.Errorf("failed to register UI theme validator: %w", err)
	}

	validate.RegisterStructValidation(func(sl validator.StructLevel) {
		cfg := sl.Current().Interface().(Config)
		slugs := make(map[string]string)

		for _, digest := range cfg.Digests {
			if digest.View == "ai" && cfg.AI.ApiKey == "" {
				sl.ReportError(cfg.AI.ApiKey, "AI.ApiKey", "ApiKey", "required_if", "Digest.View is 'ai'")
			}

			// Email Validation dependencies
			if digest.Email.To != "" {
				if cfg.Smtp.Host == "" {
					sl.ReportError(cfg.Smtp.Host, "Smtp.Host", "Host", "required_if_email", fmt.Sprintf("SMTP Host is required because digest '%s' has email configured", digest.Title))
				}
				if digest.Host == "" {
					sl.ReportError(digest.Host, "Digests.Host", "Host", "required_if_email", fmt.Sprintf("Digest Host is required because digest '%s' has email configured (needed for links)", digest.Title))
				}
			}

			slug := utils.Slugify(digest.Title)
			if slug == "" {
				sl.ReportError(digest.Title, "Digests.Title", "Title", "invalid_slug", fmt.Sprintf("Digest title '%s' results in an empty slug", digest.Title))
			}

			if originalTitle, exists := slugs[slug]; exists {
				sl.ReportError(digest.Title, "Digests.Title", "Title", "unique_slug", fmt.Sprintf("Digest title '%s' conflicts with '%s' (both slugify to '%s')", digest.Title, originalTitle, slug))
			} else {
				slugs[slug] = digest.Title
			}

			// Validate regex patterns
			validatePatterns := func(patterns []string, fieldName string) {
				for _, p := range patterns {
					if _, err := regexp.Compile(p); err != nil {
						sl.ReportError(digest.Filters, fieldName, fieldName, "regex", fmt.Sprintf("Invalid regex '%s': %v", p, err))
					}
				}
			}

			validatePatterns(digest.Filters.FeedTitlePatterns, "Filters.FeedTitlePatterns")
			validatePatterns(digest.Filters.CategoryTitlePatterns, "Filters.CategoryTitlePatterns")
			validatePatterns(digest.Filters.SiteURLPatterns, "Filters.SiteURLPatterns")
			validatePatterns(digest.Filters.FeedURLPatterns, "Filters.FeedURLPatterns")
			validatePatterns(digest.Filters.EntryURLPatterns, "Filters.EntryURLPatterns")
		}
	}, Config{})

	err = validate.Struct(c)
	if err == nil {
		return nil
	}

	var validationErrors validator.ValidationErrors
	if errors.As(err, &validationErrors) {
		return fmt.Errorf("configuration validation failed: %v", validationErrors)
	}

	return err
}

func Load(path string) (*Config, error) {
	k := koanf.New(".")
	parser := interpolatingParser{Parser: yaml.Parser()}

	if err := k.Load(file.Provider(path), parser); err != nil {
		return nil, err
	}

	cfg := &Config{}
	var md mapstructure.Metadata

	if err := k.UnmarshalWithConf("", &cfg, koanf.UnmarshalConf{
		DecoderConfig: &mapstructure.DecoderConfig{
			DecodeHook:  decodeConfigScalar,
			ErrorUnused: false,
			TagName:     "koanf",
			ZeroFields:  true,
			Result:      &cfg,
			Metadata:    &md,
		},
	}); err != nil {
		return nil, err
	}

	// Check for unused keys, but allow top-level keys (often used for YAML anchors)
	var unusedErrors []string
	for _, key := range md.Unused {
		// key with "." or "[", it implies unused nested keys (possibly typos)
		// top level keys are allowed to support YAML anchors/aliases.
		if strings.Contains(key, ".") || strings.Contains(key, "[") {
			unusedErrors = append(unusedErrors, key)
		}
	}

	if len(unusedErrors) > 0 {
		return nil, fmt.Errorf("configuration has invalid keys: %s", strings.Join(unusedErrors, ", "))
	}

	// Apply defaults
	if cfg.Smtp.Port == 0 {
		cfg.Smtp.Port = 587
	}
	if cfg.UI.Theme == "" {
		cfg.UI.Theme = themes.DefaultID
	}

	for i := range cfg.Digests {
		if cfg.Digests[i].Compress == nil {
			def := true
			cfg.Digests[i].Compress = &def
		}
		if cfg.Digests[i].SendIfEmpty == nil {
			def := true
			cfg.Digests[i].SendIfEmpty = &def
		}
		if cfg.Digests[i].View == "" {
			cfg.Digests[i].View = "date"
		}
		if cfg.Digests[i].Email.AttachFiles == nil {
			def := true
			cfg.Digests[i].Email.AttachFiles = &def
		}

		cfg.Digests[i].Filters.Logic = strings.ToUpper(cfg.Digests[i].Filters.Logic)
		if cfg.Digests[i].Filters.Logic == "" {
			cfg.Digests[i].Filters.Logic = "OR"
		}
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}
