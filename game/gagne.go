package game


func VerifierGagne(g *Grille, p rune) bool {
for r := 0; r < Lignes; r++ {
cnt := 0
for c := 0; c < Colonnes; c++ {
if g[r][c] == p {
cnt++
if cnt >= 4 {
return true
}
} else {
cnt = 0
}
}
}
for c := 0; c < Colonnes; c++ {
cnt := 0
for r := 0; r < Lignes; r++ {
if g[r][c] == p {
cnt++
if cnt >= 4 {
return true
}
} else {
cnt = 0
}
}
}
return false
}