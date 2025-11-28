all: test

build:
	@go build

test: build
	@./d02.shellcommands

cross:
	@./crossbuild.sh

clean:
	@go clean
	@rm -f *~
	@rm -rf dist
