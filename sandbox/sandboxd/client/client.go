// Package client is the contract for running sandboxd, and acpd, which sandboxd runs: one struct
// per command, its flags as fields. sandboxd binds its flags from these structs (Bind) and callers
// build its command lines from them (Args), so the two cannot drift apart: rename or add a field
// and both sides change, or fail to compile. acpd is TypeScript, so its flags are generated from
// ACPD (see gen.go).
//
// Every flag is required: whoever runs sandboxd decides every setting (the worker, from its
// config.yml), and sandboxd keeps none of its own.
package client

// VSCodeInstall downloads an openvscode-server release, unless it is already installed.
type VSCodeInstall struct {
	Version string `flag:"version" usage:"openvscode-server release to install, such as 1.109.5"`
	SHA256  string `flag:"sha256" usage:"SHA-256 of the release's linux-x64 tarball, in hex"`
}

func (c VSCodeInstall) Args() []string { return command(c, "vscode", "install") }

// Start starts the agent (Run) in the background and returns once every way into the sandbox
// answers. Run serves them in the foreground; it takes the same flags.
//
// Run hands its environment to acpd, which passes the ACP adapter the credentials it reads (such
// as ANTHROPIC_API_KEY; see sandbox/acpd/src/adapter.ts): secrets, so not flags. They are those of the
// Start that started Run: a later Start returns early and changes nothing.
type Start struct {
	VSCodeVersion string `flag:"vscode-version" usage:"installed openvscode-server release to serve"`
	VSCodePort    int    `flag:"vscode-port" usage:"port the editor listens on"`
	VSCodeFolder  string `flag:"vscode-folder" usage:"absolute folder the editor opens; empty for none"`
	ACPPort       int    `flag:"acp-port" usage:"port acpd serves ACP on"`
	TerminalPort  int    `flag:"terminal-port" usage:"port shells are served on, over WebSocket; they open in vscode-folder"`
}

func (c Start) Args() []string { return command(c, "start") }

// RunArgs is the same agent in the foreground, which Start runs.
func (c Start) RunArgs() []string { return command(c, "run") }

// Connections counts connections to the ways in this agent serves.
func (c Start) Connections() Connections {
	return Connections{VSCodePort: c.VSCodePort, ACPPort: c.ACPPort, TerminalPort: c.TerminalPort}
}

// Connections prints how many connections are open to the sandbox's ways in.
type Connections struct {
	VSCodePort   int `flag:"vscode-port" usage:"port the editor listens on"`
	ACPPort      int `flag:"acp-port" usage:"port acpd serves ACP on"`
	TerminalPort int `flag:"terminal-port" usage:"port shells are served on"`
}

func (c Connections) Args() []string { return command(c, "connections") }

// Ports are every way into the sandbox; a new way in adds its port here and to Start.
func (c Connections) Ports() []int { return []int{c.VSCodePort, c.ACPPort, c.TerminalPort} }

// RepoClone fetches a GitHub repository and checks it out, replacing whatever Dir held. It reads
// GITHUB_TOKEN, if set, to fetch private repositories: a secret, so not a flag.
type RepoClone struct {
	Repo string `flag:"repo" usage:"GitHub repository, owner/name"`
	Ref  string `flag:"ref" usage:"branch, tag or commit to check out; empty for the default branch"`
	Dir  string `flag:"dir" usage:"where to check it out, relative to the working directory"`
}

func (c RepoClone) Args() []string { return command(c, "repo", "clone") }

// ACPD is acpd's command line, which sandboxd's Run starts.
type ACPD struct {
	Port int `flag:"port" usage:"port to serve ACP on"`
}

func (c ACPD) Args() []string { return command(c) }
