package game


func Pleine(g *Grille) bool {
for r := 0; r < Lignes; r++ {
for c := 0; c < Colonnes; c++ {
if g[r][c] == '.' {
return false
}
}
}
return true
}