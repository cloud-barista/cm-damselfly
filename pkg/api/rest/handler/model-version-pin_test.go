package handler

import (
	"debug/buildinfo"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestCapModelVersions(t *testing.T) {
	in := []string{"v0.1.0", "v0.1.9", "v0.1.10", "v0.1.22", "v0.1.23", "v0.2.0", "v1.0.0"}
	got := capModelVersions(in, "v0.1.22")
	want := []string{"v0.1.0", "v0.1.9", "v0.1.10", "v0.1.22"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got := capModelVersions(nil, "v0.1.22"); len(got) != 0 {
		t.Fatalf("got %v, want empty", got)
	}
}

func goModRequireVersion(t *testing.T, modulePath string) string {
	t.Helper()
	b, err := os.ReadFile("../../../../go.mod")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(line)
		if len(f) >= 2 && f[0] == modulePath {
			return f[1]
		}
	}
	t.Fatalf("%s not found in go.mod", modulePath)
	return ""
}

// setCompiledModelVersions sets the compiled module versions during the test. The build information of a test binary
// has no dependency versions, so the tests give them instead.
func setCompiledModelVersions(t *testing.T, versions map[string]string) {
	t.Helper()
	compiledModuleVersionsOnce.Do(func() {})
	prev := compiledModuleVersions
	compiledModuleVersions = versions
	t.Cleanup(func() { compiledModuleVersions = prev })
}

func setCompiledModelVersionsFromGoMod(t *testing.T) {
	t.Helper()
	setCompiledModelVersions(t, map[string]string{
		infraModelTagSource.ModulePath:    goModRequireVersion(t, infraModelTagSource.ModulePath),
		softwareModelTagSource.ModulePath: goModRequireVersion(t, softwareModelTagSource.ModulePath),
	})
}

// TestBinaryRecordsGoModVersions builds the cm-damselfly binary as the Dockerfile does and checks that its build
// information has the imdl / smdl versions of go.mod, which compiledModelVersion reads at runtime.
func TestBinaryRecordsGoModVersions(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the binary")
	}
	bin := filepath.Join(t.TempDir(), "cm-damselfly")
	cmd := exec.Command("go", "build", "-ldflags", "-s -w", "-o", bin, "main.go")
	cmd.Dir = "../../../../cmd/cm-damselfly"
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	info, err := buildinfo.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, dep := range info.Deps {
		got[dep.Path] = dep.Version
	}
	for _, src := range []modelTagSource{infraModelTagSource, softwareModelTagSource} {
		if want := goModRequireVersion(t, src.ModulePath); got[src.ModulePath] != want {
			t.Fatalf("%s: binary %q, go.mod %q", src.ModulePath, got[src.ModulePath], want)
		}
	}
}

func TestCompiledModelVersionUnknown(t *testing.T) {
	setCompiledModelVersions(t, map[string]string{infraModelTagSource.ModulePath: "(devel)"})
	if _, ok := compiledModelVersion(infraModelTagSource.ModulePath); ok {
		t.Fatal("(devel) accepted as a compiled version")
	}
	in := []string{"v0.1.0", "v9.9.9"}
	if got := limitToCompiledModelVersion(infraModelTagSource, in); !reflect.DeepEqual(got, in) {
		t.Fatalf("got %v, want %v (not limited)", got, in)
	}
}

type fakeTransport func(*http.Request) *http.Response

func (f fakeTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r), nil }

func bumpPatch(v string) string {
	p := strings.Split(strings.TrimPrefix(v, "v"), ".")
	n, _ := strconv.Atoi(p[2])
	return "v" + p[0] + "." + p[1] + "." + strconv.Itoa(n+1)
}
func bumpMinor(v string) string {
	p := strings.Split(strings.TrimPrefix(v, "v"), ".")
	n, _ := strconv.Atoi(p[1])
	return "v" + p[0] + "." + strconv.Itoa(n+1) + ".0"
}

func withFakeTagServer(t *testing.T, githubOK bool) {
	t.Helper()
	prevTransport := modelVersionHTTPClient.Transport
	modelVersionCacheMu.Lock()
	prevCache := modelVersionCache
	modelVersionCache = map[string]modelVersionCacheEntry{}
	modelVersionCacheMu.Unlock()
	t.Cleanup(func() {
		modelVersionHTTPClient.Transport = prevTransport
		modelVersionCacheMu.Lock()
		modelVersionCache = prevCache
		modelVersionCacheMu.Unlock()
	})
	modelVersionHTTPClient.Transport = fakeTransport(func(r *http.Request) *http.Response {
		resp := func(code int, body string) *http.Response {
			return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}
		}
		for _, src := range []modelTagSource{infraModelTagSource, softwareModelTagSource} {
			cur, _ := compiledModelVersion(src.ModulePath)
			vs := []string{"v0.1.0", cur, bumpPatch(cur), bumpMinor(cur)}
			if r.URL.Host == "api.github.com" && strings.Contains(r.URL.Path, "/"+src.Repo+"/") {
				if !githubOK {
					return resp(403, "rate limited")
				}
				var refs []string
				for _, v := range vs {
					refs = append(refs, `{"ref":"refs/tags/`+src.TagPrefix+v+`"}`)
				}
				return resp(200, "["+strings.Join(refs, ",")+"]")
			}
			if r.URL.Host == "proxy.golang.org" && strings.Contains(r.URL.Path, src.ModulePath) {
				return resp(200, strings.Join(vs, "\n"))
			}
		}
		return resp(404, "")
	})
}

func checkLimited(t *testing.T) {
	t.Helper()
	for _, c := range []struct {
		src modelTagSource
		get func() ([]string, error)
	}{{infraModelTagSource, getInfraModelVersions}, {softwareModelTagSource, getSoftwareModelVersions}} {
		cur, _ := compiledModelVersion(c.src.ModulePath)
		got, err := c.get()
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{"v0.1.0", cur}; !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: got %v, want %v", c.src.ModulePath, got, want)
		}
		latest, _ := selectModelVersion("", got)
		if latest != cur {
			t.Fatalf("default version %s, want %s", latest, cur)
		}
		if _, err := selectModelVersion(bumpPatch(cur), got); err == nil {
			t.Fatalf("newer version %s accepted", bumpPatch(cur))
		}
	}
}

func TestGetModelTagVersionsLimitedToCompiledVersion(t *testing.T) {
	setCompiledModelVersionsFromGoMod(t)
	withFakeTagServer(t, true)
	checkLimited(t)
}

func TestGetModelTagVersionsLimitedOnProxyFallback(t *testing.T) {
	setCompiledModelVersionsFromGoMod(t)
	withFakeTagServer(t, false)
	checkLimited(t)
}
