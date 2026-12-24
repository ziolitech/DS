package greedy

import "sort"

func minDamage(power int, damage []int, health []int) int64 {
	n := len(damage)

	type enemy struct {
		dmg   int64
		turns int64
	}

	p := int64(power)
	enemies := make([]enemy, n)

	for i := 0; i < n; i++ {
		h := int64(health[i])
		turns := (h + p - 1) / p
		enemies[i] = enemy{
			dmg:   int64(damage[i]),
			turns: turns,
		}
	}

	// It sorts by damage-per-second (ratio of dmg to normalized health)
	//  in descending order, using cross-multiplication so we don't need floating-point division.
	sort.Slice(enemies, func(i, j int) bool {
		// indicates something[i] > something[j]...it means  .. value at i-th pos is better.
		return enemies[i].turns*enemies[j].dmg < enemies[j].turns*enemies[i].dmg
	})

	var elapsed int64
	var totalDamage int64
	for _, e := range enemies {
		elapsed += e.turns
		totalDamage += elapsed * e.dmg
	}

	return totalDamage
}
