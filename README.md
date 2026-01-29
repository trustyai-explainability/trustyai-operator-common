# TrustyAI Operator Common

This module provides shared utilities and common types for TrustyAI operators.

## Overview

The `trustyai-operator-common` module contains reusable components that can be shared across multiple TrustyAI operators, including:

- Common API types (Condition, CABundleConfig)
- Utility functions for Kubernetes resource management
- Constants for common configurations

## Installation

To use this module in your operator, add it to your `go.mod`:

```bash
go get github.com/trustyai-explainability/trustyai-operator-common@v0.1.0
```

## Usage

### Importing Common Types

```go
import (
    "github.com/trustyai-explainability/trustyai-operator-common/api/common"
)

// Use the CABundleConfig type
caBundleConfig := &common.CABundleConfig{
    ConfigMapName: "my-ca-bundle",
    ConfigMapKeys: []string{"ca-bundle.crt"},
}
```

### Using Utility Functions

```go
import (
    "github.com/trustyai-explainability/trustyai-operator-common/pkg/utils"
)

// Check if a deployment is ready
if utils.IsDeploymentReady(deployment) {
    // Deployment is ready
}
```

### Using Constants

```go
import (
    "github.com/trustyai-explainability/trustyai-operator-common/pkg/constants"
)

// Use common constants
configMapName := constants.ConfigMap
```

## Package Structure

```
trustyai-operator-common/
├── api/
│   └── common/          # Common API types
│       ├── ca_bundle.go # CA bundle configuration type
│       └── condition.go # Condition type for status
└── pkg/
    ├── constants/       # Common constants
    │   └── constants.go
    └── utils/           # Utility functions
        ├── auth.go
        ├── ca.go
        ├── configmap.go
        ├── deployment.go
        ├── finalizers.go
        ├── generic_object.go
        ├── logging.go
        ├── parser.go
        ├── roles.go
        ├── route.go
        ├── secrets.go
        ├── service_accounts.go
        ├── service.go
        ├── status.go
        └── utils.go
```

## API Stability

This module follows semantic versioning. Breaking changes will only be introduced in major version updates.

## Contributing

Contributions are welcome! Please ensure all tests pass before submitting a pull request.

## License

Apache License 2.0
