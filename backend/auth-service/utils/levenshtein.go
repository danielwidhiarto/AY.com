package utils

func DamerauLevenshtein(a, b string) int {
	da := make(map[rune]int)
	maxDist := len(a) + len(b)
	d := make([][]int, len(a)+2)
	for i := range d {
		d[i] = make([]int, len(b)+2)
	}

	d[0][0] = maxDist
	for i := 0; i <= len(a); i++ {
		d[i+1][0] = maxDist
		d[i+1][1] = i
	}
	for j := 0; j <= len(b); j++ {
		d[0][j+1] = maxDist
		d[1][j+1] = j
	}

	for i := 1; i <= len(a); i++ {
		db := 0
		for j := 1; j <= len(b); j++ {
			i1 := da[rune(b[j-1])]
			j1 := db

			cost := 0
			if a[i-1] != b[j-1] {
				cost = 1
				db = j
			}

			d[i+1][j+1] = min(
				d[i][j]+cost,
				d[i+1][j]+1,
				d[i][j+1]+1,
				d[i1][j1]+(i-i1-1)+1+(j-j1-1),
			)
		}
		da[rune(a[i-1])] = i
	}

	return d[len(a)+1][len(b)+1]
}

func min(vals ...int) int {
	m := vals[0]
	for _, v := range vals[1:] {
		if v < m {
			m = v
		}
	}
	return m
}
