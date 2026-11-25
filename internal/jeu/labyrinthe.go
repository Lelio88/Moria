package jeu

import "github.com/Lelio88/moria/internal/hasard"

// Constantes du labyrinthe d'origine (regles/01 §2.1) : 11 × 39 salles, 390 murs horizontaux
// internes et 418 verticaux, soit 808 murs tirables.
const (
	sallesParLigne    = 39
	lignesDeSalles    = 11
	nbSalles          = sallesParLigne * lignesDeSalles // 429
	nbMursHorizontaux = 390
	nbMursTirables    = 808
	ouverturesArbre   = nbSalles - 1 // 428 : arbre couvrant
	ouverturesTotales = ouverturesArbre + 32
)

// unionFind reproduit la structure de 0x3691, compression de chemin par saut comprise.
type unionFind [nbSalles + 1]int

func nouvelUnionFind() *unionFind {
	var u unionFind
	for k := range u {
		u[k] = k
	}
	return &u
}

// trouve suit exactement 0x3691 : t := v ; v := parent[v] ; parent[t] := parent[v].
func (u *unionFind) trouve(v int) int {
	for u[v] != v {
		t := v
		v = u[v]
		u[t] = u[v]
	}
	return v
}

// creuserLabyrinthe reproduit 0x3A12 et 0x36F8 : Kruskal par tirage aléatoire des murs
// jusqu'à un arbre couvrant (428 ouvertures), puis 32 murs de plus pour créer des boucles.
// La carte doit sortir du gabarit (tous les murs internes debout).
func creuserLabyrinthe(c *Carte, g *hasard.Generateur) {
	u := nouvelUnionFind()
	ouverts := 0
	for ouverts < ouverturesArbre {
		if casserUnMur(c, g, u, false) {
			ouverts++
		}
	}
	for ouverts < ouverturesTotales {
		if casserUnMur(c, g, u, true) {
			ouverts++
		}
	}
}

// casserUnMur tire un mur (regles/01 §2.1, casse_mur) et l'ouvre s'il est encore debout et,
// en phase d'arbre, s'il relie deux composantes distinctes. Il renvoie vrai s'il a ouvert.
func casserUnMur(c *Carte, g *hasard.Generateur, u *unionFind, cyclesPermis bool) bool {
	mur, a, b := murTire(g.Intn(nbMursTirables) + 1)
	if !c.A(mur).EstMur() {
		return false
	}
	ra, rb := u.trouve(a), u.trouve(b)
	if ra == rb && !cyclesPermis {
		return false
	}
	c.Poser(mur, Sol)
	if ra < rb {
		u[rb] = ra
	} else {
		u[ra] = rb
	}
	return true
}

// murTire traduit le numéro r (1..808) en position du mur et en numéros des deux salles
// qu'il sépare (salle (i,j) ↔ (i−1)·39 + j).
func murTire(r int) (mur Position, a, b int) {
	if r <= nbMursHorizontaux {
		l := (r-1)/sallesParLigne + 1
		col := (r-1)%sallesParLigne + 1
		return Position{Y: 2*l + 1, X: 2 * col}, r, r + sallesParLigne
	}
	r -= nbMursHorizontaux
	l := (r-1)/lignesDeSalles + 1
	m := (r-1)%lignesDeSalles + 1
	a = (m-1)*sallesParLigne + l
	return Position{Y: 2 * m, X: 2*l + 1}, a, a + 1
}
