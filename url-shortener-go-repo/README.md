# Serverless URL Shortener (Go + AWS + Terraform)

A complete serverless URL shortener implementation using:

- Go
- API Gateway HTTP API
- AWS Lambda
- Amazon DynamoDB
- Amazon Cognito for authentication
- AWS WAF for abuse protection
- CloudWatch for monitoring
- Terraform for infrastructure

## Architecture

- `GET /{code}` is public and redirects to the long URL
- `POST /links`, `GET /links`, `DELETE /links/{code}` are protected with a JWT authorizer backed by Cognito

## Repo layout

```text
app/
  cmd/urlshortener/main.go
  internal/*.go
infra/
  versions.tf
  providers.tf
  variables.tf
  main.tf
  outputs.tf
  envs/*.tfvars
.github/workflows/ci-cd.yml
Makefile
```

## Local build

```bash
cd app
make test
make build
```

## Terraform

```bash
cd infra
terraform init
terraform plan -var-file=envs/dev.tfvars
terraform apply -var-file=envs/dev.tfvars
```

## Environment variables used by Lambda

- `TABLE_NAME`
- `OWNER_INDEX_NAME`
- `PUBLIC_BASE_URL`
- `DEFAULT_TTL_DAYS`

## API routes

- `GET /{code}` – redirect
- `POST /links` – create short link
- `GET /links` – list authenticated user's links
- `DELETE /links/{code}` – delete authenticated user's link
- `GET /health` – health check

## Notes

- The Go app uses random base62 codes.
- DynamoDB TTL handles expiry.
- WAF rate limiting is attached to the public API.
- Terraform is split by environment using tfvars.
