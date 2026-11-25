// Package jeu contient les règles du Moria d'origine (v4.1.1), sans aucune entrée-sortie.
//
// Chaque règle reproduit une fiche de docs/regles/ ; le commentaire de la fonction cite la
// fiche et l'adresse du code machine d'origine. Les écarts sont des bugs corrigés, listés
// dans docs/bugs-corriges.md.
//
// Choix non évidents :
//   - Les coordonnées sont celles de l'original : 1-based, y = 1..23 (ligne), x = 1..79
//     (colonne). On garde ce repère pour recopier les formules sans traduction.
//   - La carte ne contient que le TERRAIN. Dans l'original, les objets étaient écrits dans la
//     carte ; ici ils vivent dans leur propre liste, ce qui supprime par construction le bug
//     de la sortie recouverte (regles/01 B5).
//   - Tout l'aléa vient du *hasard.Generateur reçu : une graine donne toujours le même niveau.
//
// Invariant : un niveau généré est entièrement connexe (tout ce qui n'est pas un mur est
// joignable depuis l'escalier de montée) ; test de propriété dans labyrinthe_test.go.
package jeu

// Dimensions de la carte d'un niveau (regles/01 §1.2).
const (
	Hauteur = 23
	Largeur = 79
	// NiveauMax est le niveau le plus profond (pas d'escalier de descente au-delà).
	NiveauMax = 15
)

// Position désigne une case de la carte, en coordonnées 1-based de l'original.
type Position struct {
	Y, X int
}

// Case est le terrain d'une case de la carte.
type Case uint8

// Terrains possibles (regles/01 §1.3). Les noms des murs décrivent le glyphe d'origine.
const (
	Sol            Case = iota // ' ' : salle, passage ouvert ou pilier évidé
	MurHorizontal              // ─
	MurVertical                // │
	Pilier                     // ┼
	PilierHaut                 // ┬ (bordure haute, pourtour bas d'une grande salle)
	PilierBas                  // ┴
	PilierGauche               // ├
	PilierDroit                // ┤
	CoinHautGauche             // ┌
	CoinHautDroit              // ┐
	CoinBasGauche              // └
	CoinBasDroit               // ┘
	Escalier                   // ∩
	Eau                        // ≈
	Magasin                    // ¢ (niveau 1)
	TrappeCachee               // invisible ; devient Trappe après une chute
	Trappe                     // #
	PiegeCache                 // piège à dégâts invisible
	Piege                      // ¥
)

// glyphes donne le caractère d'origine de chaque terrain (CP437 traduit en Unicode).
var glyphes = [...]rune{
	Sol: ' ', MurHorizontal: '─', MurVertical: '│', Pilier: '┼',
	PilierHaut: '┬', PilierBas: '┴', PilierGauche: '├', PilierDroit: '┤',
	CoinHautGauche: '┌', CoinHautDroit: '┐', CoinBasGauche: '└', CoinBasDroit: '┘',
	Escalier: '∩', Eau: '≈', Magasin: '¢', TrappeCachee: ' ', Trappe: '#',
	PiegeCache: ' ', Piege: '¥',
}

// Glyphe renvoie le caractère affiché pour ce terrain (les pièges cachés sont blancs).
func (c Case) Glyphe() rune {
	return glyphes[c]
}

// EstMur dit si la case appartient à l'ensemble MUR de l'original (ds:0xB76F) :
// segments et piliers, mais pas les coins.
func (c Case) EstMur() bool {
	return c >= MurHorizontal && c <= PilierDroit
}

// EstRenforce dit si la case est un pilier de bordure ou de grande salle (ds:0xB7AF),
// infranchissable même en passe-muraille.
func (c Case) EstRenforce() bool {
	return c >= PilierHaut && c <= PilierDroit
}

// EstCoin dit si la case est un coin du cadre.
func (c Case) EstCoin() bool {
	return c >= CoinHautGauche && c <= CoinBasDroit
}

// EstBlanc dit si la case vaut ' ' dans l'original : c'est le critère des positions libres
// (regles/01 §2.4). Les pièges cachés en font partie, comme dans la carte d'origine où ils
// étaient codés par des valeurs spéciales — mais on ne pose rien sur un piège existant.
func (c Case) EstBlanc() bool {
	return c == Sol
}

// Carte est le terrain d'un niveau, indexé [y][x] en 1-based (ligne et colonne 0 inutilisées).
type Carte [Hauteur + 1][Largeur + 1]Case

// A renvoie le terrain en p. Hors des bornes, il renvoie un pilier renforcé : le cadre est
// infranchissable (correction de regles/01 B3 et B4).
func (c *Carte) A(p Position) Case {
	if !DansLaCarte(p) {
		return PilierHaut
	}
	return c[p.Y][p.X]
}

// Poser écrit un terrain en p, s'il est dans la carte.
func (c *Carte) Poser(p Position, t Case) {
	if DansLaCarte(p) {
		c[p.Y][p.X] = t
	}
}

// DansLaCarte dit si p est sur la carte (cadre compris).
func DansLaCarte(p Position) bool {
	return p.Y >= 1 && p.Y <= Hauteur && p.X >= 1 && p.X <= Largeur
}

// EstSurLeCadre dit si p est sur la bordure extérieure (ligne 1 ou 23, colonne 1 ou 79).
func EstSurLeCadre(p Position) bool {
	return p.Y == 1 || p.Y == Hauteur || p.X == 1 || p.X == Largeur
}

// EstSalle dit si p est une salle de la grille (ligne et colonne paires).
func EstSalle(p Position) bool {
	return p.Y%2 == 0 && p.X%2 == 0 && !EstSurLeCadre(p) && DansLaCarte(p)
}

// gabarit remplit la carte comme le gabarit d'origine (unite_f98 0x10AD5) : salles vides,
// tous les murs internes debout, cadre et coins.
func (c *Carte) gabarit() {
	for y := 1; y <= Hauteur; y++ {
		for x := 1; x <= Largeur; x++ {
			c[y][x] = caseDuGabarit(y, x)
		}
	}
}

func caseDuGabarit(y, x int) Case {
	pairY, pairX := y%2 == 0, x%2 == 0
	switch {
	case y == 1 && x == 1:
		return CoinHautGauche
	case y == 1 && x == Largeur:
		return CoinHautDroit
	case y == Hauteur && x == 1:
		return CoinBasGauche
	case y == Hauteur && x == Largeur:
		return CoinBasDroit
	case y == 1:
		return choisir(pairX, MurHorizontal, PilierHaut)
	case y == Hauteur:
		return choisir(pairX, MurHorizontal, PilierBas)
	case x == 1:
		return choisir(pairY, MurVertical, PilierGauche)
	case x == Largeur:
		return choisir(pairY, MurVertical, PilierDroit)
	case pairY && pairX:
		return Sol
	case pairX:
		return MurHorizontal
	case pairY:
		return MurVertical
	default:
		return Pilier
	}
}

func choisir(cond bool, si, sinon Case) Case {
	if cond {
		return si
	}
	return sinon
}
