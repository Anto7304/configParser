package main

import (
	"bufio"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"text/template"
)

type configEntry struct {
	Key   string
	Value string
}

//ingestion pipeline to transform unstructured text into validated map of configuration values

func parseConfig(content string) (map[string]string, error) {

	config := make(map[string]string)

	//to compile once the regexp.MustCompile
	re := regexp.MustCompile(`^\s*([\w.-]+)\s*=\s*(?:'([^']*)'|"([^"]*)"|([^#\s]*))?(?:\s*#.*)?$`)

	scanner := bufio.NewScanner(strings.NewReader(content))
	lineNo := 0

	for scanner.Scan() {
		lineNo++
		line := scanner.Text()

		trimmedLine := strings.TrimSpace(line)

		if trimmedLine == "" || strings.HasPrefix(trimmedLine, "#") {
			continue
		}

		matches := re.FindStringSubmatch(trimmedLine)

		if matches == nil {
			return nil, fmt.Errorf("line %d: %q is invalid", lineNo, line)
		}

		key := matches[1]
		var value string

		switch {
		case matches[2] != "":
			value = matches[2]
		case matches[3] != "":
			value = matches[3]
		default:
			value = matches[4]
		}

		config[key] = value

	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan config: %w", err)

	}

	return config, nil

}

//rendering config- orchestrate sorting and template execution to generate a stable ,huuman readable

func renderConfig(config map[string]string) (string, error) {

	entries := make([]configEntry, 0, len(config))

	for key, value := range config {
		entries = append(entries, configEntry{
			Key:   key,
			Value: value,
		})

	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Key < entries[j].Key
	})

	const tmplSource = `Parsed Config Summary 
	{{range . -}}
	- {{.Key}}={{printf "%q" .Value}}
	{{end}}`

	tmpl, err := template.New("config-summary").Parse(tmplSource)

	if err != nil {
		return "", fmt.Errorf("parse config template: %w", err)
	}

	var output strings.Builder
	if err := tmpl.Execute(&output, entries); err != nil {
		return "", fmt.Errorf("render config template: %w", err)
	}

	return output.String(), nil

}

func main() {
	fmt.Println("Configuration pipeline")
	fmt.Println()

	//raw configuration- simulating raw.env

	const rawConfig = `
	# System Setting
	VERSION=1.25
	ENVIRONMENT = "production"

	#Network Configuration
	HOST=0.0.0.0
	PORT=8080
	TIMEOUT=30s # Inline comment

	# Credentials
	API_KEY = 'sec_rt_8822'
	DB_PASS = "p@ss word"


	`
	//PARSING PHASE USING BUFIO.SCANNER

	fmt.Println("Parsing--")
	config, err := parseConfig(rawConfig)
	if err != nil {
		fmt.Printf("fatal: parse error: %v\n", err)
		return
	}

	fmt.Printf(" Parsed %d entries successfully.\n", len(config))
	println()

	//rendering phase utilizing text/template and slice sorting
	fmt.Println(" Stable rendering")
	summary, err := renderConfig(config)

	if err != nil {
		fmt.Printf("Fatal: render error: %v\n", err)
		return
	}

	fmt.Println(summary)

}
