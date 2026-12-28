// Code generated from contract.json by `go generate`; DO NOT EDIT.

package secrets

// The named secrets: local.json, and production.json in production.
const (
	// For models that go to Anthropic.
	AnthropicAPIKey = "ANTHROPIC_API_KEY" // llm-gateway
	// Calls Amazon Bedrock, with the two below.
	AWSAccessKeyID     = "AWS_ACCESS_KEY_ID"     // worker, llm-gateway
	AWSRegion          = "AWS_REGION"            // worker, llm-gateway
	AWSSecretAccessKey = "AWS_SECRET_ACCESS_KEY" // worker, llm-gateway
	// Encrypts stored connection tokens: openssl rand -base64 32.
	ConnectEncryptionKey = "CONNECT_ENCRYPTION_KEY" // api-server
	// E2B's API key, which creates and resumes sandboxes.
	E2BAPIKey = "E2B_API_KEY" // api-server, worker
	// A classic personal access token with write:packages.
	GHCRToken = "GHCR_TOKEN" // worker, deploy
	// The GitHub account that owns the sandbox images.
	GHCRUsername = "GHCR_USERNAME" // worker, deploy
	// The GitHub App's client ID.
	GitHubAppClientID = "GITHUB_APP_CLIENT_ID" // api-server, worker
	// The GitHub App's client secret, for sign-in.
	GitHubAppClientSecret = "GITHUB_APP_CLIENT_SECRET" // api-server
	// The LLM gateway's admin key: sk-<openssl rand -hex 24>.
	LLMGatewayMasterKey = "LLM_GATEWAY_MASTER_KEY" // llm-gateway
	// For models that go to OpenAI.
	OpenAIAPIKey = "OPENAI_API_KEY" // llm-gateway
	// The database's connection URL.
	PostgresURL = "POSTGRES_URL" // api-server, database
)

// The secrets that are files of their own, beside local.json.
const (
	// The GitHub App's private key.
	GitHubAppPrivateKeyPEM = "github_app_private_key.pem" // worker
)

// The parts of Goop that read secrets.
const (
	APIServer  Reader = "api-server"
	Database   Reader = "database"
	Deploy     Reader = "deploy"
	LLMGateway Reader = "llm-gateway"
	Worker     Reader = "worker"
)

// contract is what each reader may read.
var contract = map[Reader]access{
	APIServer:  {required: []string{"CONNECT_ENCRYPTION_KEY", "E2B_API_KEY", "GITHUB_APP_CLIENT_ID", "GITHUB_APP_CLIENT_SECRET", "POSTGRES_URL"}, optional: []string(nil), files: []string(nil)},
	Database:   {required: []string{"POSTGRES_URL"}, optional: []string(nil), files: []string(nil)},
	Deploy:     {required: []string{"GHCR_TOKEN", "GHCR_USERNAME"}, optional: []string(nil), files: []string(nil)},
	LLMGateway: {required: []string{"AWS_ACCESS_KEY_ID", "AWS_REGION", "AWS_SECRET_ACCESS_KEY"}, optional: []string{"ANTHROPIC_API_KEY", "LLM_GATEWAY_MASTER_KEY", "OPENAI_API_KEY"}, files: []string(nil)},
	Worker:     {required: []string{"AWS_ACCESS_KEY_ID", "AWS_REGION", "AWS_SECRET_ACCESS_KEY", "E2B_API_KEY", "GHCR_TOKEN", "GHCR_USERNAME", "GITHUB_APP_CLIENT_ID"}, optional: []string(nil), files: []string{"github_app_private_key.pem"}},
}

// What infra/deploy/.env and Terraform's environment hold; nothing in Go reads them.
var (
	deployEnv    = []string{"TUNNEL_TOKEN", "POSTGRES_PASSWORD", "SANDBOXD_VERSION", "ACPD_VERSION"}
	terraformEnv = []string{"AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY", "CLOUDFLARE_API_TOKEN", "TF_STATE_BUCKET", "TF_VAR_zone", "TF_VAR_hostname", "TF_VAR_access_emails"}
)
