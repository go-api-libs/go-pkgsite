## The Specification

The official OpenAPI spec is linked at [pkg.go.dev/v1/openapi.yaml](https://pkg.go.dev/v1/openapi.yaml) but is actually JSON. At times it is quite repetitive. A cleaned up version is available [here in this repo](./api/openapi.json).

While the API was in beta, the spec was invalid, and for some routes [the documentation](https://pkg.go.dev/v1/api) only provided example requests that fail (e.g. with error code 400 Bad Request). The spec has been valid since.
