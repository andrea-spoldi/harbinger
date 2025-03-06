# Harbinger

[![Go Report Card](https://goreportcard.com/badge/github.com/yourusername/harbinger)](https://goreportcard.com/report/github.com/yourusername/harbinger)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](https://github.com/yourusername/harbinger/blob/main/LICENSE)
[![Version](https://img.shields.io/github/v/release/yourusername/harbinger?include_prereleases&label=version)](https://github.com/yourusername/harbinger/releases)

<p align="center">
  <img src="docs/assets/harbinger-logo.png" alt="Harbinger Logo" width="250"/>
</p>

**Harbinger** transforms code annotations into infrastructure, enabling developers to declare infrastructure requirements directly in application code. Just as traditional harbingers announced important arrivals, your code annotations herald the infrastructure that your application needs.

## Table of Contents

- [Overview](#overview)
- [Key Features](#key-features)
- [Installation](#installation)
- [Quick Start](#quick-start)
- [Annotation Syntax](#annotation-syntax)
- [Supported Providers](#supported-providers)
- [Examples](#examples)
- [Documentation](#documentation)
- [Contributing](#contributing)
- [License](#license)

## Overview

Harbinger bridges the gap between application development and infrastructure provisioning by allowing developers to define infrastructure components using simple annotations in their code. These annotations are then transformed into robust, production-ready infrastructure configurations using popular IaC providers like Terraform.

Instead of maintaining separate infrastructure definitions, keep them close to the code that depends on them:

```go
// @infra:resource aws.s3.Bucket user-content-bucket
// @infra:param name="user-content-storage"
// @infra:param acl="private"
// @infra:param versioning_enabled=true
func uploadUserContent() {
    // Your implementation that uses this S3 bucket
}
```

## Key Features

- **Code-First Infrastructure**: Define infrastructure directly in your application code
- **Minimizes Context Switching**: No need to jump between code and infrastructure repositories
- **Module-Based Output**: Generates high-quality infrastructure using established Terraform modules
- **Multiple Languages**: Support for Go (with more languages coming soon)
- **Extensible Provider System**: Current support for Terraform with an architecture designed for multiple providers
- **Clear Documentation**: Auto-generates documentation for available infrastructure modules

## Installation

### Using Go Install

```bash
go install github.com/yourusername/harbinger/cmd/harbinger@latest
```

### From Source

```bash
git clone https://github.com/yourusername/harbinger.git
cd harbinger
make build
```

This will create the `harbinger` binary in the `bin` directory.

## Quick Start

1. Add infrastructure annotations to your Go code:

```go
// @infra:resource aws.s3.Bucket app-data
// @infra:param name="my-application-data"
// @infra:param acl="private"
```

2. Generate Terraform modules:

```bash
harbinger generate --project ./my-application --provider terraform --output ./infrastructure
```

3. Apply the generated Terraform configuration:

```bash
cd infrastructure
terraform init
terraform apply
```

## Annotation Syntax

Harbinger uses a simple, intuitive annotation syntax:

### Resource Declaration

```go
// @infra:resource TYPE NAME
```

Example:
```go
// @infra:resource aws.s3.Bucket user-uploads
```

### Parameter Definition

```go
// @infra:param KEY=VALUE
```

Example:
```go
// @infra:param name="user-uploads-bucket"
// @infra:param acl="private"
// @infra:param versioning_enabled=true
```

### Dependencies

```go
// @infra:depends_on TYPE:NAME
```

Example:
```go
// @infra:depends_on aws.s3.Bucket:user-uploads
```

### Tags

```go
// @infra:tag KEY=VALUE
```

Example:
```go
// @infra:tag environment="production"
// @infra:tag owner="data-team"
```

## Supported Providers

### Terraform

Harbinger generates Terraform configurations using high-quality, community-maintained modules:

- AWS resources (S3, DynamoDB, Lambda, and more)
- Flexible module configuration
- Automatic dependency management
- Support for variables and outputs

## Examples

### Simple Web Service

```go
// @infra:resource aws.s3.Bucket static-website
// @infra:param name="my-static-website"
// @infra:param website_enabled=true
// @infra:param website_index_document="index.html"
func serveStaticContent() {
    // Implementation
}

// @infra:resource aws.dynamodb.Table visitors
// @infra:param name="website-visitors"
// @infra:param billing_mode="PAY_PER_REQUEST"
// @infra:param hash_key="session_id"
// @infra:depends_on aws.s3.Bucket:static-website
func trackVisitors() {
    // Implementation
}
```

More examples can be found in the [examples directory](./examples).

## Documentation

- [Complete Annotation Reference](./docs/annotations.md)
- [Provider Configuration](./docs/providers.md)
- [Module Registry](./docs/modules.md)
- [Advanced Usage](./docs/advanced.md)

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

Please make sure your code passes the existing tests and linting rules.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

<p align="center">
  <i>Harbinger: Infrastructure Foretold in Code</i>
</p>
