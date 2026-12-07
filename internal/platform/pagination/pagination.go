package pagination

import "strconv"

const DefaultPageSize = 10

// MaxPage bounds the requested page so a crafted ?page=2147483647 cannot force
// a pathological OFFSET (deep-pagination DoS). 100k pages × 100 rows = 10M rows,
// well beyond any real listing (PERS-04).
const MaxPage = 100000

var AllowedPageSizes = []int{10, 25, 50, 100}

func ParsePage(raw string) int {
	p, err := strconv.Atoi(raw)
	if err != nil || p <= 0 {
		return 1
	}
	if p > MaxPage {
		return MaxPage
	}
	return p
}

func ParsePageSize(raw string) int {
	ps, err := strconv.Atoi(raw)
	if err != nil || ps <= 0 {
		return DefaultPageSize
	}
	for _, allowed := range AllowedPageSizes {
		if ps == allowed {
			return ps
		}
	}
	return DefaultPageSize
}
