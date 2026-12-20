# Offline module verification

The regular `make analyze` uses the live Go advisory database. To keep all modules on one set of advisories, download [the official database archive](https://go.dev/security/vuln/database) once, record its SHA-256 digest and use the installed govulncheck binary with a local file URI. A database can become stale. Refresh it before distributing binaries.

## Prepare

From the repository root on a connected Linux machine, install the pinned development tools and warm the Go caches. Keep the same operating system, architecture and Go toolchain for the disconnected run.

```sh
make bootstrap
curl --fail --location --retry 4 https://vuln.go.dev/vulndb.zip -o .work/govulndb.zip
sha256sum .work/govulndb.zip
```

## Check the modules

Check the digest against the saved value. Unpack the archive in a directory named after its contents, then export an absolute file URI. An absolute URI lets govulncheck find the same database from every nested module.

```sh
GOSPEC_VULNDB=$(python3 - <<'PY'
from pathlib import Path
import hashlib, zipfile
archive = Path('.work/govulndb.zip')
target = archive.with_name('vulndb-' + hashlib.sha256(archive.read_bytes()).hexdigest())
with zipfile.ZipFile(archive) as database:
    if database.testzip() is not None:
        raise ValueError('Damaged advisory archive')
    for entry in database.infolist():
        path = Path(entry.filename)
        if path.is_absolute() or '..' in path.parts:
            raise ValueError(path)
    database.extractall(target)
print(target.resolve().as_uri())
PY
)
export GOSPEC_VULNDB
test -n "$GOSPEC_VULNDB" && GOPROXY=off GOTOOLCHAIN=local make analyze licenses
```

The runner checks Go module sums, vet, shuffled race tests, Staticcheck and govulncheck. The output includes reports/dependencies.json and the coverage summaries. A nonzero exit is a gate failure. The full release target inherits GOSPEC_VULNDB. Use the operating system's network sandbox for untrusted projects.
