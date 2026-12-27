package kingpin

import (
	"os"
	"regexp"
	"strings"
)

var (
	envVarValuesSeparator = "\r?\n"
	envVarValuesTrimmer   = regexp.MustCompile(envVarValuesSeparator + "$")
	envVarValuesSplitter  = regexp.MustCompile(envVarValuesSeparator)
)

type envarMixin struct {
	envar          string
	envarSeparator string
	noEnvar        bool
}

func (e *envarMixin) HasEnvarValue() bool {
	return e.GetEnvarValue() != ""
}

func (e *envarMixin) GetEnvarValue() string {
	if e.noEnvar || e.envar == "" {
		return ""
	}
	return os.Getenv(e.envar)
}

func (e *envarMixin) GetSplitEnvarValue() []string {
	envarValue := e.GetEnvarValue()
	if envarValue == "" {
		return []string{}
	}

	// As with newlines, allow one trailing separator as a terminator.
	if sep := e.envarSeparator; sep != "" {
		values := strings.Split(envarValue, sep)
		if last := len(values) - 1; values[last] == "" {
			return values[:last]
		}
		return values
	}

	trimmed := envVarValuesTrimmer.ReplaceAllString(envarValue, "")

	return envVarValuesSplitter.Split(trimmed, -1)
}
