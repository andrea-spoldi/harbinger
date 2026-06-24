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
- [Backstage Catalog Source](#backstage-catalog-source)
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

## Backstage Catalog Source

In addition to parsing code annotations, Harbinger can read infrastructure
requirements straight from [Backstage](https://backstage.io) software
catalogs. This is useful if your service ownership and infrastructure intent
already live in `catalog-info.yaml` files rather than in code comments.

### Catalog File Format

Harbinger looks for files named `catalog-info.yaml` anywhere under the
project path (skipping hidden directories like `.git`) and reads any
`kind: Resource` document it finds:

```yaml
apiVersion: backstage.io/v1alpha1
kind: Resource
metadata:
  name: orders-table
  annotations:
    harbinger.io/provider: terraform
    harbinger.io/module: company/dynamodb-table
    harbinger.io/version: "1.4.0"
    harbinger.io/billing_mode: PAY_PER_REQUEST
spec:
  type: dynamodb-table
  owner: team-payments
```

### Annotation Mapping

| Backstage field | Maps to |
|---|---|
| `metadata.name` | Component name; the generated component type is `backstage.<name>` |
| `harbinger.io/provider` | The Harbinger provider to generate with. Only `terraform` is currently supported. |
| `harbinger.io/module` | **Required.** The Terraform module source for this resource. |
| `harbinger.io/version` | The Terraform module version. |
| `harbinger.io/*` (any other key) | Passed through as a component parameter, e.g. `harbinger.io/billing_mode` becomes the `billing_mode` parameter. |
| `spec.owner` | Passed through as the `owner` parameter. |

A resource name must be unique across all catalog files in a project;
Harbinger fails the run if it finds a duplicate.

### Usage

Point `generate` at a project containing `catalog-info.yaml` files and pass
`--source backstage`:

```bash
harbinger generate --project ./my-service --source backstage --output ./infrastructure
```

The components it produces flow through the same provider generation path as
annotation-sourced components, so all of the [provider configuration](#supported-providers)
and module resolution behaves identically regardless of source.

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
- [Adding New Modules](#adding-new-modules)

## Adding New Modules

Harbinger's modular architecture makes it easy to add support for new AWS services or extend existing ones. This guide walks you through creating a new infrastructure module.

### Module Structure

Each module must implement the `Module` interface defined in `internal/providers/terraform/common/utils.go`:

```go
type Module interface {
    Name() string
    Description() string
    DefaultParameters() map[string]interface{}
    RequiredParameters() []string
    ValidateParameters(params map[string]interface{}) []string
    GenerateTerraform(component models.ResourceComponent, indent int) (string, error)
    Examples() []string
}
```

### Step-by-Step Guide

#### 1. Create the Module File

Create a new Go file in the appropriate service directory under `internal/providers/terraform/core/`:

```bash
# For a new service
mkdir -p internal/providers/terraform/core/newservice
touch internal/providers/terraform/core/newservice/resource.go

# For an additional resource in an existing service
touch internal/providers/terraform/core/existingservice/newresource.go
```

#### 2. Implement the Module Interface

Here's a template for a new module:

```go
package servicename

import (
    "fmt"
    "strings"

    "harbinger/internal/models"
    "harbinger/internal/providers/terraform/common"
)

// ResourceModule provides functionality for AWS Service Resource
type ResourceModule struct {
    // Base implementation
}

// NewResource creates a new resource module
func NewResource() *ResourceModule {
    return &ResourceModule{}
}

// Name returns the module name (must be unique)
func (m *ResourceModule) Name() string {
    return "aws.service.Resource"
}

// Description returns the module description
func (m *ResourceModule) Description() string {
    return "Creates an AWS Service Resource with recommended settings"
}

// DefaultParameters returns golden-path default values
func (m *ResourceModule) DefaultParameters() map[string]interface{} {
    return map[string]interface{}{
        "parameter1": "default_value",
        "parameter2": true,
        "parameter3": 30,
    }
}

// RequiredParameters returns required parameters
func (m *ResourceModule) RequiredParameters() []string {
    return []string{"name"}
}

// Examples returns example annotations
func (m *ResourceModule) Examples() []string {
    return []string{
        "// @infra:resource service.resource my-resource",
        "// @infra:param name=\"my-resource-name\"",
        "// @infra:param parameter1=\"custom_value\"",
    }
}

// ValidateParameters validates provided parameters
func (m *ResourceModule) ValidateParameters(params map[string]interface{}) []string {
    var errors []string
    
    // Check required parameters
    for _, required := range m.RequiredParameters() {
        if _, ok := params[required]; !ok {
            errors = append(errors, fmt.Sprintf("parameter '%s' is required", required))
        }
    }
    
    // Add custom validation logic
    if param, ok := params["parameter3"].(float64); ok {
        if param < 1 || param > 100 {
            errors = append(errors, "parameter3 must be between 1 and 100")
        }
    }
    
    return errors
}

// GenerateTerraform generates Terraform code for this module
func (m *ResourceModule) GenerateTerraform(component models.ResourceComponent, indent int) (string, error) {
    var sb strings.Builder

    // Merge parameters with defaults
    params := m.DefaultParameters()
    for k, v := range component.Parameters {
        params[k] = v
    }

    // Extract parameters
    resourceName, _ := params["name"].(string)

    indentStr := strings.Repeat(" ", indent)
    sb.WriteString(fmt.Sprintf("%smodule \"%s\" {\n", indentStr, common.NormalizeResourceName(component.Name)))
    sb.WriteString(fmt.Sprintf("%s  source  = \"terraform-aws-modules/service-resource/aws\"\n", indentStr))
    sb.WriteString(fmt.Sprintf("%s  version = \"x.y.z\"\n\n", indentStr))
    sb.WriteString(fmt.Sprintf("%s  name = \"%s\"\n", indentStr, resourceName))

    // Set optional parameters
    if param1, ok := params["parameter1"].(string); ok {
        sb.WriteString(fmt.Sprintf("%s  parameter1 = \"%s\"\n", indentStr, param1))
    }

    // Add tags
    sb.WriteString(fmt.Sprintf("%s  tags = local.common_tags\n", indentStr))
    sb.WriteString(fmt.Sprintf("%s}\n", indentStr))

    return sb.String(), nil
}
```

#### 3. Register the Module

Add your new module to the registry in `internal/providers/terraform/core/registry.go`:

```go
// Import the new module package
import (
    // ... existing imports
    "harbinger/internal/providers/terraform/core/servicename"
)

// Register in NewModuleRegistry function
func NewModuleRegistry() *ModuleRegistry {
    // ... existing code
    
    // Register your new module
    r.RegisterModule(servicename.NewResource())
    
    // Register aliases for easier usage
    r.RegisterAlias("service.resource", "aws.service.Resource")
    r.RegisterAlias("service", "aws.service.Resource")  // Optional default
    
    return r
}
```

#### 4. Golden-Path Defaults

When defining default parameters, follow these principles:

- **Security First**: Enable encryption, use private access by default
- **Cost Optimization**: Enable features that reduce costs (e.g., long polling for SQS)
- **Reliability**: Configure appropriate timeouts, retries, and error handling
- **Observability**: Enable logging and monitoring where applicable
- **Compliance**: Set retention periods and backup policies appropriately

Example golden-path defaults for SQS:

```go
func (m *QueueModule) DefaultParameters() map[string]interface{} {
    return map[string]interface{}{
        "visibility_timeout_seconds":        30,           // Balanced timeout
        "message_retention_seconds":         1209600,      // 14 days max retention
        "receive_wait_time_seconds":         20,           // Enable long polling
        "kms_master_key_id":                "alias/aws/sqs", // Encryption enabled
        "enable_dead_letter_queue":          true,         // Error handling
        "max_receive_count":                 3,            // Reasonable retry limit
    }
}
```

#### 5. Testing Your Module

Create a test annotation in your code:

```go
// @infra:resource service.resource test-resource
// @infra:param name="test-resource-name"
func testFunction() {
    // Your test implementation
}
```

Generate and validate the infrastructure:

```bash
harbinger generate --project . --provider terraform --output ./test-infra
cd test-infra
terraform plan
```

### Multiple Resources in One Service

If you're adding a second resource to an existing service (like we did with SQS standard queues), you need to:

1. Create the new resource file with a unique constructor name (e.g., `NewQueue()` vs `New()`)
2. Register both modules in the registry
3. Ensure each module has a unique `Name()` return value
4. Add appropriate aliases for both resources

Example for SQS with both FIFO and standard queues:

```go
// In registry.go
import (
    "harbinger/internal/providers/terraform/core/sqs"
    sqsfifo "harbinger/internal/providers/terraform/core/sqs-fifo"
)

r.RegisterModule(sqs.New())        // Standard queue (aws.sqs.Queue)
r.RegisterModule(sqsfifo.New())    // FIFO queue (aws.sqs.Fifo)

// Aliases
r.RegisterAlias("sqs.fifo", "aws.sqs.Fifo")
r.RegisterAlias("sqs.queue", "aws.sqs.Queue") 
r.RegisterAlias("sqs", "aws.sqs.Queue")  // Default to standard queue
```

### Best Practices

1. **Naming Convention**: Use `aws.service.Resource` format for module names
2. **Constructor Naming**: Use `New()` for the primary resource, `NewSpecificType()` for additional resources
3. **Parameter Validation**: Always validate parameter ranges and required fields
4. **Error Messages**: Provide clear, actionable error messages
5. **Documentation**: Include comprehensive examples in the `Examples()` method
6. **Tags**: Always add the `ManagedBy: harbinger` tag and support custom tags
7. **Dependencies**: Handle resource dependencies properly in Terraform generation

### Available Helper Functions

The `common` package provides useful utilities:

- `common.NormalizeResourceName(name)`: Convert names to valid identifiers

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
