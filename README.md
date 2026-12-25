# indicis-go

Pre-built platform native libraries for [`github.com/jmylchreest/indicis/go`](https://github.com/jmylchreest/indicis).

Each supported platform is published as an independent Go module tagged at `lib/<platform>/v<X.Y.Z>`:

- `github.com/jmylchreest/indicis-go/lib/darwin_amd64`
- `github.com/jmylchreest/indicis-go/lib/darwin_arm64`
- `github.com/jmylchreest/indicis-go/lib/linux_amd64`
- `github.com/jmylchreest/indicis-go/lib/linux_arm64`
- `github.com/jmylchreest/indicis-go/lib/windows_amd64`

Native module versions are independent of the wrapper version and only change when the published library bytes change.
