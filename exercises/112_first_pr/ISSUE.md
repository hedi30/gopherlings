# Latest() picks the wrong release candidate #42

**Opened by @release-bot-maintainer**

Our release bot uses `semver.Latest(tags, true)` to find the newest tag
(including pre-releases) and announce it. Yesterday it announced
`v2.0.0-rc.9`, but we had already tagged `v2.0.0-rc.10`!

Minimal reproduction:

```go
tags := []semver.Version{
	semver.MustParse("v1.9.3"),
	semver.MustParse("v2.0.0-rc.9"),
	semver.MustParse("v2.0.0-rc.10"),
}
v, _ := semver.Latest(tags, true)
fmt.Println(v) // prints 2.0.0-rc.9, expected 2.0.0-rc.10
```

`Sort` puts them in the wrong order too. I suspect the loop in `Latest`
or the sort comparison function is broken? Versions without a pre-release
part (like 1.9.0 vs 1.10.0) work fine.

**Environment:** go1.27, semver at main.

---

> **Maintainer note:** Thanks for the report! Could you (or anyone) send a
> PR? Please include a regression test. — @semver-maintainer
