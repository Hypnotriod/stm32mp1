APPLICATION=hello-world
IMAGE_TAG=debian-armv7hf-golang-gtk3-gtk4
CONTAINER_NAME=debian-armv7hf-golang-gtk3-gtk4

build:
	CGO_ENABLED=1 go build --tags $(GO_TAGS) -v -o ./bin/$(APPLICATION) ./cmd/$(APPLICATION)

build-armv7hf-docker-image:
	docker build --platform linux/arm/v7 -t ${IMAGE_TAG} -f debian-armv7hf-golang-gtk3-gtk4.Dockerfile .

build-armv7hf:
	docker run --rm -it --platform linux/arm/v7 \
	-v "$(CURDIR):/workspace" -v "$(CURDIR)/bin/.gomodcache:/go/pkg/mod" -v "$(CURDIR)/bin/.gocache:/root/.cache/go-build" \
	--name ${CONTAINER_NAME} ${IMAGE_TAG} \
	bash -c "CGO_ENABLED=1 go build --tags $(GO_TAGS) -v -o ./bin/$(APPLICATION)-armv7hf ./cmd/$(APPLICATION) ; exit"

clean:
	rm -rf ./bin/
