# Frogbot SAST diff false positive

Minimal reproduction: a Frogbot pull-request scan reports a pre-existing SAST
finding as new, on a file the pull request never touched.

- `httpclient/client.go` — one SSRF sink (`client.Do(req)`) reached by several
  data-flow paths, so the SAST scanner emits several findings for that one line.
- `util/greeting.go` — an unrelated file. The pull request changes only this file.

The SSRF finding exists on `master` and is identical on the pull-request branch,
so the scan should not report it. It is reported on every pull request.
