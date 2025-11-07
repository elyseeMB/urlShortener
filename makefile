FUNCTIONS := generate
SAM := sam


GO := go



build:
	${MAKE} ${MAKEOPTS} $(foreach function,${FUNCTIONS}, build-${function})


build-%:
	cd internal/adapters/functions/$* && GOOS=linux GOARCH=amd64 CGO_ENABLED=0 ${GO} build -o bootstrap

sam-build:
	$(SAM) build

start:
	$(SAM) local start-api


clean:
	@rm -f $(foreach function,${FUNCTIONS}, internal/adapters/functions/${function}/bootstrap)

dev:
	$(MAKE) clean
	$(MAKE) build-generate
	$(MAKE) sam-build
	$(MAKE) start

