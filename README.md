# Provider Rustfs

`provider-rustfs` is a [Crossplane](https://crossplane.io/) provider
rustfs that is built using [Upjet](https://github.com/crossplane/upjet) code
generation tools and exposes XRM-conformant managed resources for the Rustfs
API.

## Warning

A word to everyone stumbling over this repository: This is a work in progress and not yet ready for production use. Please do not use this provider in production environments. This is my first attempt at writing a Crossplane provider and I am still learning. If you want to help me out, please feel free to contribute or provide feedback.

## Getting Started

This rustfs serves as a starting point for generating a new [Crossplane Provider](https://docs.crossplane.io/latest/packages/providers/) using the [`upjet`](https://github.com/crossplane/upjet) tooling. Please follow the guide linked below to generate a new Provider:

https://github.com/crossplane/upjet/blob/main/docs/generating-a-provider.md

## Developing

Run code-generation pipeline:
```console
go run cmd/generator/main.go "$PWD"
```

Run against a Kubernetes cluster:

```console
make run
```

Build, push, and install:

```console
make all
```

Build binary:

```console
make build
```

## Report a Bug

For filing bugs, suggesting improvements, or requesting new features, please
open an [issue](https://github.com/NAVRockClimber/provider-rustfs/issues).

## Thanks to

This repository uses the terraform provider for rustfs as a base for the Crossplane provider. Thanks a lot to the terraform provider authors for their work on this project. The terraform provider can be found here: https://github.com/weinmann-emt/terraform-provider-rustfs