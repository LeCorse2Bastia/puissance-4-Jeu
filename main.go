package main


import (
"fmt"
"os"
"strconv"


"puissance4/game"
)


func main() {
grille := game.NouvelleGrille()
joueur := 'X'


fmt.Println("Puissance 4 - vertical et horizontal uniquement. Tapez q pour quitter.")


for {
game.AfficherGrille(&grille)
fmt.Printf("Joueur %c, colonne 1-%d : ", joueur, game.Colonnes)


var saisie string
if _, err := fmt.Scan(&saisie); err != nil {
fmt.Fprintln(os.Stderr, "erreur de saisie:", err)
return
}
if saisie == "q" || saisie == "Q" {
fmt.Println("Au revoir")
return
}
col, err := strconv.Atoi(saisie)
if err != nil || col < 1 || col > game.Colonnes {
fmt.Println("Colonne invalide")
continue
}
if !game.Deposer(&grille, col, joueur) {
fmt.Println("Colonne pleine")
continue
}
if game.VerifierGagne(&grille, joueur) {
game.AfficherGrille(&grille)
fmt.Printf("Le joueur %c a gagné !\n", joueur)
return
}
if game.Pleine(&grille) {
game.AfficherGrille(&grille)
fmt.Println("Match nul")
return
}
if joueur == 'X' {
joueur = 'O'
} else {
joueur = 'X'
}
}
}