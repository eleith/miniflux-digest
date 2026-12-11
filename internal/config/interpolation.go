package config

import (
	"errors"
	"fmt"
	"maps"
	"reflect"
	"strconv"
	"strings"

	"github.com/compose-spec/compose-go/v2/interpolation"
	"github.com/compose-spec/compose-go/v2/template"
	koanfmaps "github.com/knadh/koanf/maps"
	"github.com/knadh/koanf/v2"
)

type interpolatingParser struct {
	koanf.Parser
}

var configInterpolationSections = []string{"miniflux", "smtp", "ai", "ui", "digests"}

func (p interpolatingParser) Unmarshal(data []byte) (map[string]any, error) {
	parsed, err := p.Parser.Unmarshal(data)
	if err != nil {
		return nil, err
	}

	// Like the decoder, prefer exact section names over case-insensitive matches.
	sections := make(map[string]any)
	for _, section := range configInterpolationSections {
		if value, ok := parsed[section]; ok {
			sections[section] = value
			continue
		}
		for name, value := range parsed {
			if strings.EqualFold(name, section) {
				sections[name] = value
			}
		}
	}

	koanfmaps.IntfaceKeysToStrings(sections)
	expanded, err := interpolation.Interpolate(sections, interpolation.Options{
		Substitute: substituteConfigValue,
	})
	if err != nil {
		return nil, err
	}

	maps.Copy(parsed, expanded)
	return parsed, nil
}

func substituteConfigValue(value string, lookup template.Mapping) (string, error) {
	expanded, err := template.Substitute(value, lookup)
	if err == nil {
		return expanded, nil
	}

	// Compose errors can contain the original scalar or an expanded error message.
	var required *template.MissingRequiredError
	if errors.As(err, &required) {
		return "", fmt.Errorf("required environment variable %q is unset or empty", required.Variable)
	}
	return "", errors.New("invalid environment interpolation (use $$ for a literal dollar sign)")
}

func decodeConfigScalar(_, target reflect.Kind, value any) (any, error) {
	text, ok := value.(string)
	if !ok {
		return value, nil
	}

	switch target {
	case reflect.Int:
		number, err := strconv.Atoi(text)
		if err != nil {
			return nil, errors.New("expected a decimal integer")
		}
		return number, nil
	case reflect.Bool:
		switch strings.ToLower(text) {
		case "true":
			return true, nil
		case "false":
			return false, nil
		default:
			return nil, errors.New("expected true or false")
		}
	default:
		return value, nil
	}
}
