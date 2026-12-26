# Roadmap

Work not yet done in this module.

- **Notice when the API grows.** The client refuses a member it does not know,
  so one the API adds makes the call fail, as `deprecated` did for every
  module. The specification here is brought up to date by hand from
  `internal/api/openapi.yaml` of `golang.org/x/pkgsite`, which the module
  proxy serves: a run could compare the two. Debug mode, `"debug": true` in
  the `apilib` section of `devtool.json`, would let a program go on meanwhile.
- **Record the calls again.** The recordings were made before version 1.2.0,
  so none holds what it added.
- **Go through the pages.** The lists hold a `nextPageToken`, but no call
  fetches the next page by itself, as `x-pagination` makes one do.
