---
name: lab2-tests
description: Run and diagnose Go unit tests, the Aurora browser workflow, and Windows build checks for the Lab 2 ticket generator.
---

Run from the repository root.

1. Set `CGO_ENABLED=0` for unit tests and vet so they can run without native WebView headers. Run `go test -count=1 -v ./internal/lab2 ./cmd/lab2` for parsing and journal behavior, then `go test ./...` and `go vet ./...` to check both labs.
2. For the Aurora UI, run `npm ci --prefix cmd/lab2/ui` and `npm exec --prefix cmd/lab2/ui -- playwright install chromium`. Set `LAB2_BROWSER_TESTS=1` and run `go test -count=1 -v ./cmd/lab2 -run '^TestAuroraBrowser$'`. Use `LAB2_BROWSER_CHANNEL=chrome` to use an already installed Chrome. The test starts a temporary local server, loads the production UI and exercises the actual Go ticket service on temporary copies of the inputs. Set `LAB2_PREVIEW_DIR` to save the two screenshots.
3. For GitHub Actions, match the run to the requested commit with `gh run list --commit <sha>`. Inspect a failing job with `gh run view <run-id> --log-failed`. The Windows workflow separately compiles the native application and checks that the WebView2 window opens.

Report what passed or failed. The Chromium workflow covers UI interactions and the journal. The Windows startup check covers the native window, and an interactive test on the user's laptop is separate.
