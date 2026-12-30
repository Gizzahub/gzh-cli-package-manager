module github.com/gizzahub/gzh-cli-package-manager

// Go 1.26.0 is the supported consumer baseline. The toolchain directive
// recommends the development compiler without raising that minimum.
go 1.26.0

toolchain go1.27.5

require (
	github.com/gizzahub/gzh-cli-core v0.1.1-0.20261230111842-e050504326de
	github.com/spf13/cobra v1.10.2
	github.com/stretchr/testify v1.12.1
	gopkg.in/yaml.v3 v3.0.1
)

require (
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/kr/text v0.2.0 // indirect
	github.com/spf13/pflag v1.0.10 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
)
