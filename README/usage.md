To install the library, use the following command:

```shell
go get github.com/go-api-libs/go-pkgsite/pkg/gopkgsite
```

The API needs no key.

### Example: Search for a Package

```go
package main

import (
	"context"
	"fmt"

	"github.com/go-api-libs/go-pkgsite/pkg/gopkgsite"
)

func main() {
	c, err := gopkgsite.NewClient()
	if err != nil {
		panic(err)
	}

	results, err := c.GetSearch(context.Background(), &gopkgsite.GetSearchParams{Q: "rate limiter", Limit: new(10)})
	if err != nil {
		panic(err)
	}

	for _, r := range results.Items {
		fmt.Printf("%s %s: %s\n", r.PackagePath, r.Version, r.Synopsis)
	}
}
```
