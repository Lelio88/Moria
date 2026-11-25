package jeu

import (
	"testing"

	"github.com/Lelio88/moria/internal/hasard"
)

// TestParties_au_hasard joue des parties entières avec des commandes tirées au hasard : la
// partie ne doit jamais paniquer, le joueur ne doit jamais se trouver dans un mur, et une
// question posée doit toujours pouvoir recevoir sa réponse.
func TestParties_au_hasard(t *testing.T) {
	graines, coups := uint32(120), 3000
	if sousRace || testing.Short() {
		graines, coups = 12, 1500
	}
	commandes := []TypeCommande{CmdDeplacer, CmdDeplacer, CmdDeplacer, CmdDeplacer, CmdAttendre,
		CmdDescendre, CmdMonter, CmdManger, CmdBoire, CmdLire, CmdLaisser, CmdBrandir, CmdRevetir,
		CmdEnlever, CmdEnfiler, CmdOterAnneau, CmdRenommer, CmdBaguette, CmdLancer}
	for graine := uint32(1); graine <= graines; graine++ {
		de := hasard.Nouveau(graine * 7919)
		p := NouvellePartie(hasard.Nouveau(graine), Creation{Nom: "Robot", Standard: true})
		p.Joueur.PV, p.Joueur.PVMax = 1_000_000, 1_000_000 // le robot doit survivre pour explorer
		joues := 0
		for k := 0; k < coups; k++ {
			joues = k
			if _, fini := p.Terminee(); fini {
				break
			}
			c := Commande{Type: commandes[de.Intn(len(commandes))], Direction: Direction(de.Intn(4) + 1)}
			if p.Question() != AucuneQuestion {
				c = Commande{Type: CmdRepondre, Direction: Direction(de.Intn(5)),
					Lettre: rune("abcdefgh1234ahcg"[de.Intn(16)]), Texte: "x"}
			}
			if c.Type == CmdDescendre && de.Intn(3) == 0 {
				p.Joueur.Position = p.Etage().Descente // pousse le robot vers les profondeurs
			}
			p.Appliquer(c)
			p.Ecritures()
			pos := p.Joueur.Position
			if c := p.Etage().Carte.A(pos); (c.EstMur() && !p.Joueur.A(EffetPasseMuraille)) || !DansLaCarte(pos) || EstSurLeCadre(pos) {
				t.Fatalf("graine %d coup %d : joueur en %v sur %c", graine, k, pos, c.Glyphe())
			}
		}
		if graine == 1 {
			fin, _ := p.Terminee()
			t.Logf("graine 1 : %d coups, niveau %d, fin %+v", joues, p.Courant, fin)
		}
	}
}
