GO := go


build-%:
	cd internal/adapters/functions/$* && GOOS=linux GOARCH=amd64 CGO_ENABLED=0 ${GO} build -o bootstrap

