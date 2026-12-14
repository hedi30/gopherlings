// Exercise 112: your first PR. ʕ◔ϖ◔ʔ
//
// This directory is a small open-source library, and a user just filed a
// bug. Read README.md (especially "Contributing") and ISSUE.md, then work
// like a contributor would:
//
//  1. Reproduce. Turn the report into a failing test case in
//     regression_test.go. That test proves the bug exists, then proves
//     your fix works, and keeps the bug from ever coming back.
//  2. Find the ROOT CAUSE. Reporters describe symptoms, and their guess
//     about where the bug lives is often wrong. Follow the data: which
//     function produces the value that is wrong? Read the existing tests
//     too - they tell you what is known to work, and what is not tested.
//  3. Fix it with the smallest change that is correct. No drive-by
//     refactors: those belong in a separate PR.
//  4. Run everything: go vet, gofmt (the runner checks it for this
//     exercise), and the whole test suite.
//
// In a real PR you would now write a description like "Fixes #42: ..."
// that explains the cause, and push. Here, making the runner happy counts.
//
// You may edit any file in this directory, tests included.

// Package semver parses and compares Semantic Versioning 2.0.0 versions.
//
// See https://semver.org for the specification.
package semver
