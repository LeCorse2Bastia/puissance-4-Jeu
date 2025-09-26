package game


func Deposer(g *Grille, col int, p rune) bool {
c := col - 1
for r := Lignes - 1; r >= 0; r-- {
if g[r][c] == '.' {
g[r][c] = p
return true
}
}
return false
}