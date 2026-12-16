package uaparser

import (
	"log"
	"os"
	"testing"

	"go.yaml.in/yaml/v3"
)

var testParser *Parser

func init() {
	var err error

	uaRegexes, err := os.ReadFile("../uap-core/regexes.yaml")
	if err != nil {
		log.Fatal(err)
	}

	var def RegexDefinitions

	if err := yaml.Unmarshal(uaRegexes, &def); err != nil {
		log.Fatal(err)
	}

	testParser, err = New(WithRegexDefinitions(def))
	if err != nil {
		log.Fatal(err)
	}
}

func TestOSParsing(t *testing.T) {
	var YAMLTestCases struct {
		Cases []struct {
			Input    string `yaml:"user_agent_string"`
			Expected Os     `yaml:",inline"`
		} `yaml:"test_cases"`
	}

	for _, filepath := range []string{"../uap-core/test_resources/additional_os_tests.yaml", "../uap-core/tests/test_os.yaml"} {
		unmarshalResourceTestFile(filepath, &YAMLTestCases)

		for _, c := range YAMLTestCases.Cases {
			actual := testParser.ParseOs(c.Input)
			if got, want := *actual, c.Expected; got != want {
				t.Fatalf("got %#v\n want %#v\n", got, want)
			}
		}
	}
}

func TestReadsInternalYAML(t *testing.T) {
	t.Parallel()

	_, err := New()
	if err != nil {
		t.Fatal(err)
	}
}

func TestUAParsing(t *testing.T) {
	t.Parallel()

	var YAMLTestCases struct {
		Cases []struct {
			Input    string    `yaml:"user_agent_string"`
			Expected UserAgent `yaml:",inline"`
		} `yaml:"test_cases"`
	}

	for _, filepath := range []string{"../uap-core/test_resources/pgts_browser_list.yaml", "../uap-core/test_resources/firefox_user_agent_strings.yaml", "../uap-core/tests/test_ua.yaml"} {
		unmarshalResourceTestFile(filepath, &YAMLTestCases)

		for _, c := range YAMLTestCases.Cases {
			actual := testParser.ParseUserAgent(c.Input)
			if got, want := *actual, c.Expected; got != want {
				t.Fatalf("got %#v\n want %#v\n", got, want)
			}
		}
	}
}

func TestDeviceParsing(t *testing.T) {
	t.Parallel()

	var YAMLTestCases struct {
		Cases []struct {
			Input    string `yaml:"user_agent_string"`
			Expected Device `yaml:",inline"`
		} `yaml:"test_cases"`
	}

	for _, filepath := range []string{"../uap-core/tests/test_device.yaml"} {
		unmarshalResourceTestFile(filepath, &YAMLTestCases)

		for _, c := range YAMLTestCases.Cases {
			actual := testParser.ParseDevice(c.Input)
			if got, want := *actual, c.Expected; got != want {
				t.Fatalf("got %#v\n want %#v\n", got, want)
			}
		}
	}
}

func TestGenericParseMethodConcurrency(t *testing.T) { // go test -race -run=Concurrency
	var YAMLTestCases struct {
		Cases []struct {
			Input    string `yaml:"user_agent_string"`
			Expected Os     `yaml:",inline"`
		} `yaml:"test_cases"`
	}

	for _, filepath := range []string{"../uap-core/tests/test_os.yaml"} {
		unmarshalResourceTestFile(filepath, &YAMLTestCases)

		for _, c := range YAMLTestCases.Cases {
			actual := testParser.Parse(c.Input).Os
			if got, want := *actual, c.Expected; got != want {
				t.Fatalf("got %#v\n want %#v\n", got, want)
			}
		}
	}
}

func unmarshalResourceTestFile(filepath string, v interface{}) {
	file, err := os.ReadFile(filepath)
	if nil != err {
		log.Fatal(err)
	}

	if err := yaml.Unmarshal(file, v); err != nil {
		log.Fatal(err)
	}
}

func TestNewWithZeroCacheSize(t *testing.T) {
	for _, size := range []int{0, -1} {
		p, err := New(WithCacheSize(size))
		if err != nil {
			t.Fatalf("New(WithCacheSize(%d)): %v", size, err)
		}
		c := p.Parse("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
		if c.UserAgent.Family != "Chrome" {
			t.Errorf("cache size %d: got family %q, want Chrome", size, c.UserAgent.Family)
		}
	}
}
