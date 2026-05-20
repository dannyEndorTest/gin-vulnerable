module github.com/dannyEndorTest/gin-vulnerable

go 1.22.8

require (
	github.com/gin-gonic/gin v1.10.0
	github.com/ollama/ollama v0.5.0
)

// CVE-2023-29401 is in gin v1.7.0 and was fixed in v1.9.1. The replace pins
// the actual resolved version to v1.7.0 so the vulnerable code path stays
// in the build. MVS (driven by ollama's transitive deps) would otherwise
// promote gin to v1.10.0 — the require line above only reflects what tidy
// computes, not what compiles.
replace github.com/gin-gonic/gin => github.com/gin-gonic/gin v1.7.0

require (
	github.com/gabriel-vasile/mimetype v1.4.3 // indirect
	github.com/gin-contrib/sse v0.1.0 // indirect
	github.com/go-playground/locales v0.14.1 // indirect
	github.com/go-playground/universal-translator v0.18.1 // indirect
	github.com/go-playground/validator/v10 v10.20.0 // indirect
	github.com/golang/protobuf v1.5.4 // indirect
	github.com/json-iterator/go v1.1.12 // indirect
	github.com/leodido/go-urn v1.4.0 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/modern-go/concurrent v0.0.0-20180306012644-bacd9c7ef1dd // indirect
	github.com/modern-go/reflect2 v1.0.2 // indirect
	github.com/ugorji/go/codec v1.2.12 // indirect
	golang.org/x/crypto v0.23.0 // indirect
	golang.org/x/net v0.25.0 // indirect
	golang.org/x/sys v0.20.0 // indirect
	golang.org/x/text v0.20.0 // indirect
	google.golang.org/protobuf v1.34.1 // indirect
	gopkg.in/yaml.v2 v2.2.8 // indirect
)
