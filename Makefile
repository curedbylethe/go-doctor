export GOTOOLCHAIN := local

.PHONY: verify verify-go verify-compatibility verify-docs verify-prose screenshot

verify: verify-compatibility verify-go verify-docs verify-prose

verify-go:
	go test ./...
	CGO_ENABLED=1 go test -race ./...
	go vet ./...

verify-compatibility:
	node scripts/check-compatibility.mjs
	go mod tidy -diff

verify-docs:
	cd docs && npm ci && npm run build

verify-prose:
	sh scripts/check-prose.sh

screenshot:
	node docs/scripts/check-examples.mjs --screenshot
