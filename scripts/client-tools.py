"""Install isolated Linux x64 Java and .NET SDK generators, with digest checks."""
from hashlib import sha256, sha512
from pathlib import Path
import platform
import subprocess
import tarfile
import zipfile

root = Path(__file__).resolve().parents[1] / ".work" / "clients"
root.mkdir(parents=True, exist_ok=True)


def fetch(name, url, digest):
    path = root / name
    hash_file = sha512 if len(digest) == 128 else sha256
    if not path.exists():
        tmp = path.with_suffix(".download")
        subprocess.run(["curl", "-fsSL", "--retry", "3", "--max-time", "240", url, "-o", tmp], check=True)
        if hash_file(tmp.read_bytes()).hexdigest() != digest:
            raise ValueError("digest mismatch for " + name)
        tmp.replace(path)
    if hash_file(path.read_bytes()).hexdigest() != digest:
        raise ValueError("digest mismatch for " + name)
    return path


def runtime(name, archive):
    folder = root / name
    if not (folder / ".ready").exists():
        with tarfile.open(archive) as tar:
            tar.extractall(folder, filter="data")
        (folder / ".ready").touch()


if platform.system() != "Linux" or platform.machine() != "x86_64":
    raise SystemExit("The full SDK toolchain requires Linux x86_64")

jre = "https://github.com/adoptium/temurin21-binaries/releases/download/jdk-21.0.13.1%2B2/OpenJDK21U-jre_x64_linux_hotspot_21.0.13.1_2.tar.gz"
runtime("jre", fetch("jre.tar.gz", jre, "18f44fab9065217f3ba61d0eef8a7b5f3c3713aa7293001b0d4ac10ede3850f0"))
fetch("generator.jar", "https://repo.maven.apache.org/maven2/org/openapitools/openapi-generator-cli/7.28.0/openapi-generator-cli-7.28.0.jar",
      "5790e99b92fb0d3c423aebe524222fbb7b835e7088bafcc4f241f93f73845b00")
runtime("net", fetch("net.tar.gz", "https://builds.dotnet.microsoft.com/dotnet/aspnetcore/Runtime/10.0.16/aspnetcore-runtime-10.0.16-linux-x64.tar.gz",
                     "83b3fb5c730d118e3dfc23b3ec3bc52b3340bf793a73ed16c1e4d15fc8baf85ebe4b4d52f5ca2dc542dda67a55c060bc8911204ba2f3217d4b644b966cf1aa72"))
nswag = fetch("nswag.zip", "https://api.nuget.org/v3-flatcontainer/nswag.msbuild/14.8.0/nswag.msbuild.14.8.0.nupkg",
              "cb04e2e11e7e56e09a84526a5473c83e99ed56760559951262703d9e231990a3")
with zipfile.ZipFile(nswag) as archive:
    for member in archive.namelist():
        if member.startswith("tools/Net100/"):
            archive.extract(member, root)
for file, digest in {
    "FetchClient.liquid":"36b9edcb634db9f87259e1e56d8da97d3c4718de96c68e6aabff12199efd1f4e",
    "Client.ProcessResponse.HandleStatusCode.liquid":"55825936d61ada8a795a95e78816f3df0fafb2c590f415c10aa2eee9b453645c"
}.items():
    fetch(file, "https://raw.githubusercontent.com/RicoSuter/NSwag/v14.8.0/src/NSwag.CodeGeneration.TypeScript/Templates/" + file, digest)

print("Temurin JRE 21.0.13.1+2, OpenAPI Generator 7.28.0, ASP.NET Core 10.0.16, NSwag 14.8.0")

# Dated OAI releases keep offline validation reproducible.
fetch("oas-3.1.json", "https://spec.openapis.org/oas/3.1/schema/2026-11-05",
      "4751a7777357b26b09a9a61b9addd08081de2e65cf80d3ae0df2b4cd931b2d7b")
fetch("oas-3.2.json", "https://spec.openapis.org/oas/3.2/schema/2026-11-12",
      "f1f7ee38d431a7bb1082e4df2288dbe1d4d3f49081b497af249c07b77737fb43")

sqlc = fetch("sqlc.tar.gz", "https://github.com/sqlc-dev/sqlc/releases/download/v1.31.1/sqlc_1.31.1_linux_amd64.tar.gz",
             "497ae4fcdfa64c5b0c311ffe4c2bd991e43991e82e5367792ed78bc2dca27354")
with tarfile.open(sqlc) as archive:
    archive.extract("sqlc", root.parent / "bin", filter="data")
