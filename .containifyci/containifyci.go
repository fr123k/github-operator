//go:generate bash -c "if [ ! -f go.mod ]; then echo 'Initializing go.mod...'; go mod init .containifyci; else echo 'go.mod already exists. Skipping initialization.'; fi"
//go:generate go get github.com/containifyci/engine-ci/protos2
//go:generate go get github.com/containifyci/engine-ci/client
//go:generate go mod tidy

package main

import (
	"os"

	"github.com/containifyci/engine-ci/client/pkg/build"
	"github.com/containifyci/engine-ci/protos2"
)

func main() {
	os.Chdir("../")
	opts := build.NewGoServiceBuild("github-operator")
	opts.Image = ""
	opts.ContainerFiles = map[string]*protos2.ContainerFile{
		"build": DockerFile(),
	}
	build.BuildAsync(opts)
}

func DockerFile() *protos2.ContainerFile {
	return &protos2.ContainerFile{
		Name: "golang-1.27.4-alpine-custom",
		Content: `FROM golang:1.27-alpine

RUN apk --no-cache add git openssh-client curl bash && \
  rm -rf /var/cache/apk/*

# Install golangci-lint (required by engine-ci build step)
RUN go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 && \
	go clean -cache && \
	go clean -modcache

# Install kubebuilder envtest binaries (etcd, kube-apiserver, kubectl)
# Required by controller tests that use envtest. Keep the setup-envtest branch in
# sync with controller-runtime and the version with ENVTEST_K8S_VERSION in the Makefile.
RUN go install sigs.k8s.io/controller-runtime/tools/setup-envtest@release-0.25 && \
  mkdir -p /usr/local/kubebuilder/bin && \
  cp "$(setup-envtest use 1.37.0 --bin-dir /tmp/envtest -p path)"/* /usr/local/kubebuilder/bin/ && \
  ls -la /usr/local/kubebuilder/bin/ && \
  rm -rf /tmp/envtest "$(go env GOPATH)/bin/setup-envtest" && \
  go clean -cache && \
  go clean -modcache

WORKDIR /app`,
	}
}
