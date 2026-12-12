package updater

import (
	"strconv"
	"strings"
)

func TagVersion(tag string) (string, bool) {
	tag = strings.TrimSpace(tag)
	const prefix = "makalight-v"
	if !strings.HasPrefix(strings.ToLower(tag), prefix) {
		return "", false
	}
	ver := strings.TrimSpace(tag[len(prefix):])
	if ver == "" {
		return "", false
	}
	return ver, true
}

func Compare(a, b string) int {
	a = strings.TrimPrefix(strings.TrimSpace(a), "v")
	b = strings.TrimPrefix(strings.TrimSpace(b), "v")
	ap := parseParts(a)
	bp := parseParts(b)
	n := len(ap)
	if len(bp) > n {
		n = len(bp)
	}
	for i := 0; i < n; i++ {
		av, bv := 0, 0
		if i < len(ap) {
			av = ap[i]
		}
		if i < len(bp) {
			bv = bp[i]
		}
		if av > bv {
			return 1
		}
		if av < bv {
			return -1
		}
	}
	return 0
}

func parseParts(v string) []int {
	chunks := strings.Split(v, ".")
	out := make([]int, 0, len(chunks))
	for _, c := range chunks {
		c = strings.TrimSpace(c)
		if c == "" {
			out = append(out, 0)
			continue
		}
		if i := strings.IndexAny(c, "-+"); i >= 0 {
			c = c[:i]
		}
		n, err := strconv.Atoi(c)
		if err != nil {
			n = 0
		}
		out = append(out, n)
	}
	return out
}
