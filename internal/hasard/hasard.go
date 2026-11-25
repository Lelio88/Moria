// Package hasard reproduit le générateur pseudo-aléatoire de Turbo Pascal utilisé par Moria.
//
// Choix non évident : on garde l'algorithme exact de l'original (congruence linéaire
// graine*134775813+1 sur 32 bits, Random(n) = mot haut de la graine modulo n, relevé dans
// MORIA4.COM en 0x114C:0x1162 et 0x12670) plutôt que math/rand. Les formules du jeu ont été
// réglées avec ce générateur : sa distribution (modulo légèrement biaisé) fait partie des règles.
//
// Invariants : un Generateur est déterministe pour une graine donnée ; Intn(n) renvoie une
// valeur dans [0, n) et Intn(0) renvoie 0, comme l'original.
//
// Exemple :
//
//	g := hasard.Nouveau(42)
//	de := g.Intn(6) + 1
package hasard

// multiplicateur est la constante de la congruence linéaire de Turbo Pascal (0x08088405).
const multiplicateur uint32 = 134775813

// Generateur est un générateur Turbo Pascal à graine explicite. Sa valeur zéro est utilisable
// (graine 0). Il n'est pas sûr pour un usage concurrent.
type Generateur struct {
	graine uint32
}

// Nouveau renvoie un générateur initialisé avec la graine donnée (équivalent de RandSeed := graine).
func Nouveau(graine uint32) *Generateur {
	return &Generateur{graine: graine}
}

// Graine renvoie l'état courant, pour sauvegarder une partie et la reprendre à l'identique.
func (g *Generateur) Graine() uint32 {
	return g.graine
}

// suivant fait avancer la graine d'un pas.
func (g *Generateur) suivant() uint32 {
	g.graine = g.graine*multiplicateur + 1
	return g.graine
}

// Intn reproduit Random(n) de Turbo Pascal : une valeur dans [0, n). Pour n <= 0, renvoie 0
// après avoir quand même fait avancer la graine, comme l'original.
func (g *Generateur) Intn(n int) int {
	haut := g.suivant() >> 16
	if n <= 0 {
		return 0
	}
	return int(haut % uint32(n&0xffff))
}

// Entre renvoie un entier dans [min, max] (bornes incluses). Il consomme un seul tirage.
func (g *Generateur) Entre(min, max int) int {
	if max <= min {
		g.suivant()
		return min
	}
	return min + g.Intn(max-min+1)
}

// Reel renvoie un réel dans [0, 1), comme Random sans argument (graine / 2^32).
func (g *Generateur) Reel() float64 {
	return float64(g.suivant()) / 4294967296.0
}
