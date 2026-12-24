package main

//Task1
// import "fmt"
// func main() {
// 	grades := []float64{17, 12.5, 19, 8, 15.5, 20, 11}
// 	sum, low, hig := 0.0, grades[0], grades[0]
// 	for _, g := range grades {
// 		sum += g
// 		low = min(low, g)
// 		hig = max(hig, g)
// 	}
// 	avg := sum / float64(len(grades))
// 	var above []float64
// 	for _, g := range grades {
// 		if g > avg {
// 			above = append(above, g)
// 		}
// 	}
// 	fmt.Printf("avg=%.2f min=%v max=%v above=%v\n", avg, low, hig, above)
// }

// Task2
// import "fmt"
// func main() {
// 	original := []int{1, 2, 3, 4, 5}
// 	part := original[1:3
// 	fmt.Println(part, len(part), cap(part))
// 	part = append(part, 100)
// 	fmt.Println(part)
// 	fmt.Println(original)
// }

// Task3
// func main() {
// 	text := "سلام بر سارا و علی"
// 	counts := map[rune]int{}
// 	for _, r := range text {
// 		if !unicode.IsSpace(r) {
// 			counts[r]++
// 		}
// 	}
// 	keys := slices.Collect(maps.Keys(counts))
// 	slices.SortFunc(keys, func(a, b rune) int {
// 		return cmp.Or(cmp.Compare(counts[b], counts[a]), cmp.Compare(a, b))
// 	})
// 	for _, r := range keys {
// 		fmt.Printf("%c=%d ", r, counts[r])
// 	}
// 	fmt.Println()
// }

// Task4
// func dedupe(items []string) []string {
// 	seen := map[string]bool{}
// 	var out []string
// 	for _, it := range items {
// 		if !seen[it] {
// 			seen[it] = true
// 			out = append(out, it)
// 		}
// 	}
// 	return out
// }
// func main() {
// 	fmt.Println(dedupe([]string{"go", "rust", "go", "python", "rust", "go"}))
// }

// Task5
// func main() {
// 	people := []string{"sara:backend", "reza:frontend", "ali:backend",
// 		"mina:devops", "nima:frontend", "broken"}

// 	teams := map[string][]string{}
// 	for _, p := range people {
// 		name, team, ok := strings.Cut(p, ":")
// 		if !ok {
// 			fmt.Printf("skipping %q: no team\n", p)
// 			continue
// 		}
// 		teams[team] = append(teams[team], name)
// 	}

// 	for _, team := range slices.Sorted(maps.Keys(teams)) {
// 		fmt.Printf("%-9s %s\n", team, strings.Join(teams[team], ", "))
// 	}
// }
