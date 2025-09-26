package game


const (
Lignes = 6
Colonnes = 7
)


type Grille [Lignes][Colonnes]rune


func NouvelleGrille() (g Grille) {
for r := 0; r < Lignes; r++ {
for c := 0; c < Colonnes; c++ {
g[r][c] = '.'
}
}
return
}