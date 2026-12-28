module github.com/qualanwoodard/goop/api-server

go 1.27.1

require (
	github.com/danielgtaylor/huma/v2 v2.41.0
	github.com/google/uuid v1.6.0
	github.com/google/wire v0.7.0
	github.com/jackc/pgx/v5 v5.13.0
	github.com/qualanwoodard/goop/api-server/client v0.0.0
	github.com/qualanwoodard/goop/e2b v0.0.0
	github.com/qualanwoodard/goop/secrets v0.0.0
	github.com/qualanwoodard/goop/workflows v0.0.0
	github.com/stretchr/testify v1.12.1
	go.temporal.io/sdk v1.52.0
	go.yaml.in/yaml/v3 v3.0.6
)

require (
	github.com/facebookgo/clock v0.0.0-20150410010913-600d898af40a // indirect
	github.com/gogo/protobuf v1.3.2 // indirect
	github.com/golang/mock v1.6.0 // indirect
	github.com/google/subcommands v1.2.0 // indirect
	github.com/grpc-ecosystem/go-grpc-middleware/v2 v2.3.2 // indirect
	github.com/grpc-ecosystem/grpc-gateway/v2 v2.22.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.3 // indirect
	github.com/nexus-rpc/nexus-proto-annotations v0.1.0 // indirect
	github.com/nexus-rpc/sdk-go v0.8.0 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	github.com/robfig/cron v1.2.0 // indirect
	github.com/stretchr/objx v0.5.3 // indirect
	go.temporal.io/api v1.64.3 // indirect
	golang.org/x/mod v0.42.0 // indirect
	golang.org/x/net v0.63.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	golang.org/x/time v0.16.0 // indirect
	golang.org/x/tools v0.52.0 // indirect
	google.golang.org/genproto/googleapis/api v0.0.0-20260526163538-3dc84a4a5aaa // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260526163538-3dc84a4a5aaa // indirect
	google.golang.org/grpc v1.83.2 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)

tool github.com/google/wire/cmd/wire

// The secrets project and the workflows' contract live in this repository: secrets/ at the top, workflows/ beside api-server/, e2b/ under sandbox/.
replace github.com/qualanwoodard/goop/secrets => ../../secrets

replace github.com/qualanwoodard/goop/workflows => ../workflows

replace github.com/qualanwoodard/goop/e2b => ../../sandbox/e2b

replace github.com/qualanwoodard/goop/api-server/client => ./client
