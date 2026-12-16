package core

// Match pairs saved windows with open ones of the same app: pairs[i] is the index
// in open for saved[i], or -1. taken marks open windows that are already spoken for.
//
// A window is recognised by its type and title. With strict set, the type must be
// the same, which rules out splash screens. Some apps invent a new type name on
// every run, so a second, loose pass should follow once things have settled.
func Match(saved, open []Window, taken map[uintptr]bool, strict bool) []int {
	pairs := make([]int, len(saved))
	for i := range pairs {
		pairs[i] = -1
	}
	used := map[int]bool{}
	for want := 3; want >= 0; want-- { // best matches first
		if strict && want < 2 {
			break
		}
		for i, s := range saved {
			if pairs[i] >= 0 {
				continue
			}
			for j, o := range open {
				if used[j] || taken[o.Handle] || appKeyForMatch(s) != appKeyForMatch(o) || score(s, o) != want {
					continue
				}
				pairs[i], used[j] = j, true
				break
			}
		}
	}
	return pairs
}

func score(a, b Window) int {
	n := 0
	if a.Class == b.Class {
		n += 2
	}
	if a.Title == b.Title {
		n++
	}
	return n
}

// appKeyForMatch is appKey, except that any Explorer window may be compared by title.
func appKeyForMatch(w Window) string {
	if w.Kind == KindExplorer {
		return "explorer"
	}
	return appKey(w)
}
