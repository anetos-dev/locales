module anetos.dev/locales

go 1.26.0

require (
	anetos.dev/anetos v0.9.1
	go.yaml.in/yaml/v3 v3.0.6
)

require (
	anetos.dev/anetos/cli v0.9.1 // indirect
	github.com/google/jsonschema-go v0.4.3 // indirect
	github.com/modelcontextprotocol/go-sdk v1.9.1 // indirect
	github.com/segmentio/asm v1.1.3 // indirect
	github.com/segmentio/encoding v0.5.4 // indirect
	github.com/yosida95/uritemplate/v3 v3.0.2 // indirect
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/oauth2 v0.38.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/telemetry v0.0.0-20261209163622-71384a4e5764 // indirect
	golang.org/x/term v0.49.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	golang.org/x/time v0.15.0 // indirect
	golang.org/x/tools v0.54.0 // indirect
	golang.org/x/vuln v1.11.0 // indirect
)

// Until the framework's modules are published (v0.5): a checkout of
// anetos-dev/anetos next to this one.
replace (
	anetos.dev/anetos => ../anetos
	anetos.dev/anetos/cli => ../anetos/cli
)

tool anetos.dev/anetos/cli/cmd/anetos
