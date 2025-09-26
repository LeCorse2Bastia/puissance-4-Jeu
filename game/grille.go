package game

import "fmt"

func AfficherGrille(g *Grille) {
	fmt.Println()
	for r := 0; r < Lignes; r++ {
		for c := 0; c < Colonnes; c++ {
			fmt.Printf("%c ", g[r][c])
		}
		fmt.Println()
	}
	for i := 1; i <= Colonnes; i++ {
		fmt.Printf("%d ", i)
	}
	fmt.Println("\n")
}
