# QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
VERSION ?= 1.0.2
LDFLAGS := -s -w -X quanticobit.com/qbshield/internal/core.Version=$(VERSION)
.PHONY: test build dist clean
test:
	go vet ./... && go test ./...
build:
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o qbshield ./cmd/qbshield
dist:
	VERSION=$(VERSION) ./build.sh
clean:
	rm -rf dist qbshield
