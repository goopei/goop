module github.com/qualanwoodard/goop/sandboxd

go 1.27.1

require (
	github.com/coder/websocket v1.8.17
	github.com/creack/pty v1.1.24
	github.com/qualanwoodard/goop/sandboxd/client v0.0.0
	github.com/spf13/cobra v1.10.2
	golang.org/x/crypto/x509roots/fallback v0.0.0-20261216131220-24b868333c62
)

require (
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/spf13/pflag v1.0.9 // indirect
)

replace github.com/qualanwoodard/goop/sandboxd/client => ./client
