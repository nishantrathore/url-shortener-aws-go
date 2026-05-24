.PHONY: build test clean package

build:
	cd app && go build -o bin/urlshortener ./cmd/urlshortener

test:
	cd app && go test ./...

package: clean build
	mkdir -p dist
	cd app && GOOS=linux GOARCH=amd64 go build -o bootstrap ./cmd/urlshortener
	cd app && zip -q -j ../dist/lambda.zip bootstrap
	cd app && rm -f bootstrap

clean:
	rm -rf app/bin app/bootstrap dist
