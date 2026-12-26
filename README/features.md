- **All eight calls** of version 1.2.0 of the API.
- **Errors**: an error the API answers with is a `*gopkgsite.Error`, with the fixes it suggests and, for an ambiguous path,
  the candidates.
- **A fake for tests**: package `gopkgsitetest` starts a server that answers as your test says, and a client that calls it.
