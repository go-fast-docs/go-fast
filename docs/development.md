# Before a release

`go run ./internal/corpusdiff -base v0.6.6` compares what a release and the code here give for every file of the public test corpus (`GOFAST_CORPUS`, else `../.testdata/corpus`), in JSON and in Markdown (`-spans` adds JSON with spans). It counts the files that changed in each folder; the development files that changed are named, and `-out dir` keeps what each build gave for them. Held-out files are only counted. The code here is built with the environment's `GOWORK`, so a workspace can bring in libraries not yet released. Each library's CI also runs staticcheck, govulncheck (weekly as well) and an API comparison with its last release: an incompatible change needs a new minor version in the CHANGELOG.

`THIRD-PARTY-NOTICES` goes with every built program and has the notices of the libraries as go.mod pins them. After a change of a version, write it anew with `go test ./internal/notices -update`; a test fails until that is done.

After a release, the job `winget` of the release workflow has put the manifests of `go-fast-docs.gofast` on a branch of the fork of Microsoft's list of packages (it needs the secret `WINGET_FORK_TOKEN`). Its summary has the link that opens the pull request to Microsoft: open it, and answer what their checks ask. A failure of that job stops nothing else.
