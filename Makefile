# Pulumi package generated from the Terraform provider (sdk/terraform) with pulumi-terraform-bridge.
VERSION ?= 0.0.1-dev
LDFLAGS := -X github.com/bivrotha-dev/bivrotha-pulumi/provider.Version=$(VERSION)
.PHONY: tidy tfgen provider build_sdks
tidy:
	go mod tidy
tfgen: tidy
	go run -ldflags "$(LDFLAGS)" ./provider/cmd/pulumi-tfgen-bivrotha schema --out provider/cmd/pulumi-resource-bivrotha
provider: tfgen
	go build -ldflags "$(LDFLAGS)" -o bin/pulumi-resource-bivrotha ./provider/cmd/pulumi-resource-bivrotha
build_sdks: tfgen
	for l in nodejs python go dotnet; do go run -ldflags "$(LDFLAGS)" ./provider/cmd/pulumi-tfgen-bivrotha $$l --out sdk/$$l; done
