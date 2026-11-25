package jeu

// Nombre d'apparences tirées en début de partie (regles/03 §3.1).
const (
	nbCouleurs       = 24
	nbMatieres       = 19
	nbBois           = 22
	nbGemmes         = 10
	nbSyllabes       = 20
	maxTypes         = 24
	syllabesMin      = 4
	syllabesTirage   = 6
	longueurTitreMax = 28
)

// identification garde ce que le joueur sait des types d'objets, et les apparences de la
// partie (ds:9A5E, 9ABE, 8A22, A337…).
type identification struct {
	identifie [nbCategories][maxTypes + 1]bool
	renomme   [nbCategories][maxTypes + 1]string // nom donné par le joueur, "" sinon
	couleur   [nbCouleurs + 1]int                // couleur de la potion de type t
	matiere   [nbMatieres + 1]int
	bois      [nbBois + 1]int
	gemme     [nbGemmes + 1]int
	titre     [maxTypes + 1][]int // syllabes (1..20) du titre du parchemin de type t
}

// tirerApparences reproduit 0x2FE0 (titres des parchemins) puis 0x30EC (couleurs,
// matières, bois, gemmes), dans cet ordre.
func (p *Partie) tirerApparences() {
	id := &p.ident
	for t := 1; t <= maxTypes; t++ {
		n := p.g.Intn(syllabesTirage) + syllabesMin
		id.titre[t] = make([]int, n)
		for k := range id.titre[t] {
			id.titre[t][k] = p.g.Intn(nbSyllabes) + 1
		}
	}
	p.permuter(id.couleur[:])
	p.permuter(id.matiere[:])
	p.permuter(id.bois[:])
	p.permuter(id.gemme[:])
}

// permuter reproduit 0x3086 : chaque k = 1..n prend la première place libre à partir d'un
// tirage (sondage linéaire, permutation non uniforme, comme l'original).
func (p *Partie) permuter(perm []int) {
	n := len(perm) - 1
	for k := 1; k <= n; k++ {
		i := p.g.Intn(n) + 1
		for perm[i] != 0 {
			i = i%n + 1
		}
		perm[i] = k
	}
}

// Identifie dit si le type d'objet est connu du joueur.
func (p *Partie) Identifie(c Categorie, t int) bool { return p.ident.identifie[c][t] }

// Renomme renvoie le nom donné par le joueur à un type d'objet, ou "".
func (p *Partie) Renomme(c Categorie, t int) string { return p.ident.renomme[c][t] }

// Apparence renvoie le rang de l'apparence (couleur, matière, bois ou gemme) d'un objet.
func (p *Partie) Apparence(o *Objet) int {
	switch o.Categorie {
	case CatPotion:
		return p.ident.couleur[o.Type]
	case CatAnneau:
		return p.ident.matiere[o.Type]
	case CatBaguette:
		return p.ident.bois[o.Type]
	case CatAmulette:
		return o.Lot // la désignation lit la table de base (objets-ui D1)
	}
	return 0
}

// Titre renvoie les syllabes du titre d'un parchemin non identifié.
func (p *Partie) Titre(t int) []int { return p.ident.titre[t] }
