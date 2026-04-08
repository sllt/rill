## Custom analyzer

This package implements a basic analyzer for checking various common workflow error conditions.

In your own .golangci.yaml configuration file, you can enable it like this:

```yaml
version: "2"

linters:
  enable:
    - rill

  settings:
    custom:
      rill:
        type: module
        original-url: github.com/sllt/rill/analyzer
```