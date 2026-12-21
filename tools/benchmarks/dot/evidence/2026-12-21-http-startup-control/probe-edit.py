from pathlib import Path
import sys

src = Path(sys.argv[1]).resolve(strict=True)
e = Path(__file__).resolve().parent
imports = {
    "canonical_altar.go", "canonical_network.go", "network_admission.go",
    "network_boundary.go", "network_lifetime.go", "network_response_delivery.go",
    "network_response_eligibility.go", "network_routes.go", "network_service.go",
    "observation_external_publication.go", "runtime.go",
}
files = [p for p in (src / "compiler").glob("*.go") if not p.name.endswith("_test.go")]
found = {p.name for p in files if '"net/http"' in p.read_text()}
if imports != found:
    raise ValueError(("HTTP import inventory changed", found))
for p in files:
    if p.name in imports:
        s = p.read_text()
        if s.count('"net/http"') != 1:
            raise ValueError(p)
        p.write_text(s.replace('"net/http"', 'http "github.com/RobertP-SyndicateLabs/SIC-lang/internal/dotprobehttp"'))
shim = src / "internal/dotprobehttp"
shim.mkdir(parents=True)
(shim / "http.go").write_bytes((e / "probe-http.go.txt").read_bytes())
