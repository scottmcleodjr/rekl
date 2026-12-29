SHELL = /bin/sh

app_name  = rekl
main_file = app.go
src_files = $(wildcard *.go) $(wildcard */*.go) go.mod go.sum
bin_dir   = bin

exact_tag := $(shell git describe --tags --exact-match 2>/dev/null)
is_clean  := $(shell git diff --quiet HEAD 2>/dev/null && echo yes)
last_tag  := $(shell git describe --tags --abbrev=0 2>/dev/null)
git_sha   := $(shell git rev-parse --short HEAD 2>/dev/null)

ifneq ($(and $(exact_tag),$(is_clean)),)
  version := $(exact_tag)
else ifneq ($(and $(last_tag),$(git_sha)),)
  version := $(last_tag)-$(git_sha)-devel
else ifneq ($(git_sha),)
  version := $(git_sha)-devel
endif

ifneq ($(version),)
  build_flags := -ldflags "-X 'main.version=$(version)'"
endif

all: build
.PHONY: all

build: $(bin_dir) $(bin_dir)/$(app_name)
.PHONY: build

run: build
	$(bin_dir)/$(app_name)
.PHONY: run

beep: build
	$(bin_dir)/$(app_name) -beep
.PHONY: beep

clean:
	rm -rf ${bin_dir}
.PHONY: clean

test:
	go test -v -cover -race ./...
.PHONY: test

$(bin_dir):
	mkdir -p $@

$(bin_dir)/$(app_name): $(bin_dir) $(src_files)
	go build $(build_flags) -o $@ $(main_file)
