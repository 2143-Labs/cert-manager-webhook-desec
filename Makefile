IMAGE_NAME := ghcr.io/2143-labs/cert-manager-webhook-desec
IMAGE_TAG := latest

OUT := $(shell pwd)/_out

.PHONY: test build rendered-manifest.yaml

test:
	go test ./...

build:
	docker build -t "$(IMAGE_NAME):$(IMAGE_TAG)" .

rendered-manifest.yaml:
	mkdir -p "$(OUT)"
	helm template desec-webhook \
	    --set image.repository=$(IMAGE_NAME) \
	    --set image.tag=$(IMAGE_TAG) \
	    deploy/desec-webhook > "$(OUT)/rendered-manifest.yaml"
