package gopkgsite_test

import (
	"net/http"
	"testing"

	"github.com/go-api-libs/api/apitest"
	"github.com/go-api-libs/go-pkgsite/pkg/gopkgsite"
)

// newClient is a client of a server that answers every request with body.
func newClient(t *testing.T, body string) *gopkgsite.Client {
	t.Helper()

	c, err := gopkgsite.NewClient(gopkgsite.WithBaseURL(apitest.BodyServer(t, http.StatusOK, "application/json", []byte(body))))
	if err != nil {
		t.Fatal(err)
	}

	return c
}

// What version 1.2.0 of the API answers with, which the recordings, made before it, do not hold.
func TestV1_2(t *testing.T) {
	t.Parallel()

	t.Run("module", func(t *testing.T) {
		t.Parallel()

		m, err := newClient(t, `{"path":"example.com/m","version":"v1.0.0","deprecated":true,"deprecationReason":"use m/v2","retracted":true,"retractionReason":"broken"}`).
			GetModule(t.Context(), "example.com/m", nil)
		if err != nil {
			t.Fatal(err)
		}

		if !m.Deprecated || m.DeprecationReason != "use m/v2" || !m.Retracted || m.RetractionReason != "broken" {
			t.Errorf("got %+v", m)
		}
	})

	t.Run("search", func(t *testing.T) {
		t.Parallel()

		rsp, err := newClient(t, `{"items":[{"packagePath":"example.com/m","importedByCounts":{"packages":12,"modules":-1}}],"total":1}`).
			GetSearch(t.Context(), &gopkgsite.GetSearchParams{Q: "m"})
		if err != nil {
			t.Fatal(err)
		}

		if got := rsp.Items[0].ImportedByCounts; got.Packages != 12 || got.Modules != -1 {
			t.Errorf("got %+v", got)
		}
	})

	t.Run("package", func(t *testing.T) {
		t.Parallel()

		p, err := newClient(t, `{"path":"example.com/m","importedByCounts":{"packages":3,"modules":2}}`).
			GetPackage(t.Context(), "example.com/m", &gopkgsite.GetPackageParams{ImportedByCounts: new(true)})
		if err != nil {
			t.Fatal(err)
		}

		if got := p.ImportedByCounts; got.Packages != 3 || got.Modules != 2 {
			t.Errorf("got %+v", got)
		}
	})
}
