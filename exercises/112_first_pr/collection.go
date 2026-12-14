package semver

import "slices"

// Sort sorts versions in ascending order of precedence.
func Sort(vs []Version) {
	slices.SortStableFunc(vs, Compare)
}

// Latest returns the version with the highest precedence. Pre-releases are
// skipped unless includePre is true. ok is false if no version qualifies.
func Latest(vs []Version, includePre bool) (latest Version, ok bool) {
	for _, v := range vs {
		if v.IsPrerelease() && !includePre {
			continue
		}
		if !ok || Less(latest, v) {
			latest, ok = v, true
		}
	}
	return latest, ok
}
