package jeu

// Événements de la partie : ce qui s'est passé pendant une commande (un pas, un coup, une
// mort, un projectile, de l'or ramassé, un objet utilisé), pour que les affichages l'animent et, plus tard, le
// sonorisent. L'original ne connaissait que la ligne de messages ; les événements n'en sont
// pas une traduction mais un relevé des faits, posé aux endroits où le cœur les décide.
//
// Invariants :
//   - les événements ne changent rien à la partie : aucun tirage au hasard, aucune règle ne
//     dépend d'eux (test TestEvenements_sans_effet_sur_la_partie) ;
//   - ils disent tout, même ce que le joueur ne voit pas (un monstre invisible qui bouge) :
//     c'est à l'affichage de ne montrer que ce qui se voit, comme pour la carte ;
//   - chaque événement porte le niveau où il a eu lieu : une chute en plein tour ne mélange
//     pas les cases de deux niveaux.

// TypeEvenement dit ce qui s'est passé.
type TypeEvenement uint8

// Événements possibles.
const (
	// EvPas : un pas d'une case (De → Vers), du joueur ou d'un monstre (Monstre).
	EvPas TypeEvenement = iota + 1
	// EvCoup : le joueur touche le monstre en Vers (Valeur : dégâts, Apparence).
	EvCoup
	// EvRate : le joueur manque le monstre en Vers.
	EvRate
	// EvTouche : le monstre en De touche le joueur (Valeur : PV perdus).
	EvTouche
	// EvEsquive : le monstre en De manque le joueur.
	EvEsquive
	// EvMort : le joueur tue le monstre en Vers (Apparence : ce qu'il paraissait).
	EvMort
	// EvProjectile : un objet lancé ou un sort de baguette file de De à Vers (Valeur : la
	// catégorie de l'objet lancé, ou ProjectileSort).
	EvProjectile
	// EvOr : le joueur ramasse Valeur pièces d'or en Vers.
	EvOr
	// EvObjet : le joueur brandit, revêt, enfile, boit, mange ou lit un objet (Valeur : sa
	// catégorie, TypeObjet : son type). Un refus (déjà en main, place prise) n'en produit
	// pas.
	EvObjet
	// EvSouffle : le dragon en De crache son feu sur le joueur (Valeur : PV perdus).
	EvSouffle
)

// ProjectileSort : la Valeur d'un EvProjectile de baguette (les objets lancés portent leur
// catégorie, de 0 à 8).
const ProjectileSort = -1

// Evenement est un fait de la partie, en positions de carte.
type Evenement struct {
	Type      TypeEvenement
	De, Vers  Position
	Valeur    int
	Monstre   bool // EvPas : c'est un monstre qui bouge ; EvCoup : la cible est un monstre
	Apparence int  // espèce affichée du monstre concerné (0 : aucun)
	TypeObjet int  // EvObjet : type de l'objet dans sa catégorie
	Niveau    int  // niveau où l'événement a eu lieu
}

// Evenements renvoie les événements produits depuis le dernier appel, puis les oublie.
func (p *Partie) Evenements() []Evenement {
	e := p.evenements
	p.evenements = nil
	return e
}

func (p *Partie) evenement(e Evenement) {
	e.Niveau = p.Courant
	p.evenements = append(p.evenements, e)
}

// objetUtilise relève l'objet o que le joueur vient de brandir, revêtir, enfiler, boire,
// manger ou lire.
func (p *Partie) objetUtilise(o *Objet) {
	p.evenement(Evenement{Type: EvObjet, Valeur: int(o.Categorie), TypeObjet: o.Type, Vers: p.Joueur.Position})
}
