# Clean Skelet

### For local run
`
APP_NAME=clean-skelet \
APP_VERSION=1.0.0 \
HTTP_PORT=8086 \
LOG_LEVEL=debug \
PG_POOL_MAX=2 \
PG_URL=postgres://user:myAwEsOm3pa55@w0rd@localhost:5432/db \
SWAGGER_ENABLED=true go run cmd/clean-skelet/main.go
`


### Generate swagger docs
`
swag init -d cmd/clean-skelet/,internal/controller/restapi/ -g main.go
`
