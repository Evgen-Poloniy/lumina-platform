TARGET = app
CGO_ENABLED = 0
GOOS = linux
GOARCH = amd64
CMD_API_DIR = cmd/lumina-platform
BUILD_DIR = bin

IMAGE_NAME = lumina-platform-image
CONTAINER_NAME = lumina-platform

CONFIG = config/config.yaml

GO_ENV_VAR = CGO_ENABLED=$(CGO_ENABLED) GOOS=$(GOOS) GOARCH=$(GOARCH)
FLAGS = -ldflags="-s -w"

all: $(TARGET)

$(TARGET):
	$(GO_ENV_VAR) go build $(FLAGS) -o $(BUILD_DIR)/$(TARGET) $(CMD_API_DIR)/main.go

launch:
	./$(BUILD_DIR)/$(TARGET)

run:
	go run $(CMD_API_DIR)/main.go

test:
	go test -count=1 -v ./test/...

swag-init:
	swag init -g internal/app/app.go

clean:
	rm $(BUILD_DIR)/$(TARGET)

install:
	mkdir -p local-deps
	[ -d local-deps/go-lumina ] || git clone https://github.com/nexula-rg/go-lumina.git ./local-deps/go-lumina
	rm -rf local-deps/go-lumina/.git
	go mod tidy

build-image:
	docker build -t $(IMAGE_NAME) .

run-container:
	docker run --name $(CONTAINER_NAME) \
	-v "$$PWD/config:/app/config" \
	--env-file config/.env \
	-p 3500:8080 \
	$(IMAGE_NAME)

start:
	docker start $(CONTAINER_NAME)

stop:
	docker stop $(CONTAINER_NAME)
