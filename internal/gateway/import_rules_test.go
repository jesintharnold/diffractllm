package gateway

import (
	"os/exec"
	"strings"
	"testing"
)

// importLevels is the package layout of reference: a package may import only packages at its own
// level or below. Packages not listed here (new ones) fail the test until they get a level.
var importLevels = []struct {
	level    int
	prefixes []string
}{
	{0, []string{"internal/config", "internal/logging", "internal/settings", "internal/worker", "internal/observability", "internal/buildinfo", "internal/core/errs", "internal/ui"}},
	{1, []string{"internal/core/kinds"}},
	{2, []string{"internal/catalog"}},
	{3, []string{"internal/credential", "internal/governance/vkey", "internal/governance/budget", "internal/governance/usage"}},
	{4, []string{"internal/core/reqctx"}},
	{5, []string{"internal/core/hooks"}},
	{6, []string{"internal/transport", "internal/engine/providerplane", "internal/engine/affinity", "internal/engine/selection", "internal/providers"}},
	// governance still takes the concrete sqlstore; it moves below storage with its Store interface.
	{7, []string{"internal/storage"}},
	{8, []string{"internal/governance", "internal/engine/metrics"}},
	{9, []string{"internal/server"}},
	{10, []string{"internal/gateway", "cmd"}},
}

// forbidden lists imports that the levels allow but the design does not.
var forbidden = [][2]string{
	{"internal/providers", "internal/providers/"},            // the contract never imports a provider
	{"internal/engine/selection", "internal/engine/metrics"}, // selection reads latency through an interface
	{"internal/engine/metrics", "internal/engine/selection"},
	{"internal/catalog", "internal/storage"}, // C10: the catalog owns its Store interface
}

const module = "diffractllm/"

func levelOf(pkg string) (int, bool) {
	best, bestLen := -1, -1
	for _, l := range importLevels {
		for _, p := range l.prefixes {
			if (pkg == p || strings.HasPrefix(pkg, p+"/")) && len(p) > bestLen {
				best, bestLen = l.level, len(p)
			}
		}
	}
	return best, bestLen >= 0
}

func TestImportRules(t *testing.T) {
	out, err := exec.Command("go", "list", "-f", `{{.ImportPath}} {{join .Imports " "}}`, module+"...").Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 || fields[0] == strings.TrimSuffix(module, "/") {
			continue
		}
		pkg := strings.TrimPrefix(fields[0], module)
		from, ok := levelOf(pkg)
		if !ok {
			t.Errorf("%s has no level in importLevels", pkg)
			continue
		}
		for _, imp := range fields[1:] {
			if !strings.HasPrefix(imp, module) {
				continue
			}
			dep := strings.TrimPrefix(imp, module)
			if to, ok := levelOf(dep); ok && to > from {
				t.Errorf("%s (level %d) imports %s (level %d)", pkg, from, dep, to)
			}
			for _, f := range forbidden {
				if (pkg == f[0] || strings.HasPrefix(pkg, f[0]+"/") && !strings.HasSuffix(f[1], "/")) && strings.HasPrefix(dep, f[1]) && dep != pkg {
					t.Errorf("%s must not import %s", pkg, dep)
				}
			}
		}
	}
}
