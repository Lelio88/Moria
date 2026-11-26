package jeu

import "github.com/Lelio88/moria/internal/hasard"

// Etage est un niveau tel que la partie le garde : terrain, cases découvertes et état
// propre. Les niveaux sont persistants (regles/01 §2.6) : on les retrouve tels quels.
type Etage struct {
	*Niveau
	vu             [Hauteur + 1][Largeur + 1]bool
	Cartographie   bool // parchemin topographique : structure montée en vert
	EauEmpoisonnee bool
	Objets         []*Objet
	Monstres       []*Monstre // la tête de liste en premier
}

// Vu dit si la case a été découverte.
func (e *Etage) Vu(p Position) bool {
	return DansLaCarte(p) && e.vu[p.Y][p.X]
}

// Partie est une partie en cours. Toute l'aléa vient du générateur reçu : une graine et une
// suite de commandes rejouent toujours la même partie.
//
// Le déroulé suit la boucle de l'original (0xF5F2, regles/05 §4.1) : chaque appel à
// Appliquer est une lecture de commande ; la partie avance ensuite seule (paralysie, repos
// après un escalier) jusqu'à la commande suivante.
type Partie struct {
	g         *hasard.Generateur
	Joueur    Joueur
	etages    [NiveauMax + 1]*Etage
	Courant   int
	ecritures []Ecriture
	// evenements : ce qui s'est passé depuis le dernier relevé (evenements.go).
	evenements []Evenement
	fin        *Fin
	// visibles marque les cases éclairées à la dernière découverte (monstres affichés).
	visibles [Hauteur + 1][Largeur + 1]bool
	// bonusEnAttente : le joueur accéléré a une seconde commande dans ce tour.
	bonusEnAttente bool
	// reposAuto : le tour suivant un escalier est un repos sans touche (ds:B914).
	reposAuto         bool
	sac               []*Objet
	equipement        Equipement
	ident             identification
	lots              int  // dernier lot de flèches (ds:E533)
	anneauUniqueCree  bool // l'Anneau unique existe (ds:ABAF)
	attente           Question
	attenteCmd        TypeCommande              // commande qui a posé la question
	tourDiffere       bool                      // la commande coûte un tour, compté après la réponse
	bonusDiffere      bool                      // … et c'était la commande bonus d'un joueur accéléré
	monstresReveles   bool                      // parchemin « repérer les monstres », jusqu'à la commande suivante
	nomPour           *Objet                    // objet dont le type attend un nom
	objetDirige       *Objet                    // baguette ou objet à lancer qui attend sa direction
	objetsEnAttente   [NiveauMax + 1][]*Objet   // posés à la génération du niveau
	monstresEnAttente [NiveauMax + 1][]*Monstre // uniques posés à la génération
	tues              [NbEspeces + 1]int        // tableau de chasse (ds:B9F5)
	cumulXP           float64                   // reste du bonus de l'amulette d'expérience
	diff              Difficulte                // leviers de difficulté (PreReglageOrigine par défaut)
	resteXPHumain     int                       // centièmes d'expérience du talent Ambitieux
	usure             bool                      // l'équipement s'use (usure.go)
	sansEtat          bool                      // désignation sans l'état d'usure (designerSansEtat)
}

// NouvellePartie reproduit 0x48B7 : création du héros, niveau 1, placement (0xEED5).
// La création doit être valide (Creation.Valide).
func NouvellePartie(g *hasard.Generateur, c Creation) *Partie {
	p := &Partie{g: g, Joueur: nouveauJoueur(c), diff: c.Difficulte.Bornee(), usure: c.Remaster() && c.Usure}
	p.kitDeDepart()
	p.entrer(1)
	p.tirerApparences()
	if c.Remaster() {
		p.equipementDeClasse()
	}
	p.poserUniques()
	p.Joueur.Position = p.positionDeDepart()
	p.avancer()
	return p
}

// Etage renvoie le niveau courant.
func (p *Partie) Etage() *Etage { return p.etages[p.Courant] }

// Visible dit si la case est éclairée en ce moment (là où l'on voit les monstres).
func (p *Partie) Visible(q Position) bool {
	return DansLaCarte(q) && p.visibles[q.Y][q.X]
}

// SortieVisible dit si l'escalier de montée du niveau 1 se voit : il n'apparaît qu'avec le
// Silmaril (regles/01 §2.7).
func (p *Partie) SortieVisible() bool { return p.possedeSilmaril() }

// entrer reproduit 0x1A1A : le niveau est généré à la première visite seulement.
func (p *Partie) entrer(n int) {
	if p.etages[n] == nil {
		e := &Etage{Niveau: GenererNiveau(p.g, n)}
		p.poserMarchand(e, n)
		p.etages[n] = e
		p.genererObjets(e)
		p.deposerEnAttente(e)
	}
	p.Courant = n
}

// positionDeDepart tire une salle du niveau 1 comme 0xEED5. Correction de regles/01 B9 :
// l'original ne testait rien (départ sur l'eau, une trappe ou la sortie) ; on retire
// jusqu'à une salle de sol libre.
func (p *Partie) positionDeDepart() Position {
	for {
		q := Position{Y: (p.g.Intn(lignesDeSalles) + 1) * 2}
		q.X = (p.g.Intn(sallesParLigne) + 1) * 2
		if p.Etage().Carte.A(q) == Sol && !p.occupee(q) {
			return q
		}
	}
}

// occupee dit si une case du niveau courant porte un objet ou un monstre.
func (p *Partie) occupee(q Position) bool {
	return p.Etage().objetEn(q) != nil || p.monstreEn(q) != nil
}

// TypeCommande est une action du joueur (regles/05 §4.2).
type TypeCommande uint8

// Commandes du joueur. L'affichage traduit les touches (remappables) en commandes et
// demande lui-même les confirmations (« Vous désirez vraiment … ? »).
const (
	CmdDeplacer TypeCommande = iota
	CmdAttendre
	CmdDescendre
	CmdMonter
	CmdSuicider
	CmdAbandonner
)

// Direction d'un déplacement, numérotée comme l'original : 1 bas, 2 gauche, 3 droite, 4 haut.
type Direction int

// Les quatre directions.
const (
	Bas Direction = iota + 1
	Gauche
	Droite
	Haut
)

// vecteurs de direction lus dans MORIA4.DON (regles/01 §1.4), en (dy, dx).
var vecteurs = [...]Position{Bas: {1, 0}, Gauche: {0, -1}, Droite: {0, 1}, Haut: {-1, 0}}

// Commande est une commande du joueur.
type Commande struct {
	Type      TypeCommande
	Direction Direction
	Lettre    rune   // réponse : lettre du sac, pièce (a h c g) ou doigt ('1'..)
	Texte     string // réponse : nom donné
	Article   int    // achat : type de l'objet
}

// Deplacer construit la commande de déplacement.
func Deplacer(d Direction) Commande { return Commande{Type: CmdDeplacer, Direction: d} }

// Appliquer exécute une commande puis fait avancer la partie jusqu'à la commande suivante.
// Sans effet une fois la partie terminée.
func (p *Partie) Appliquer(c Commande) {
	if p.fin != nil {
		return
	}
	if p.attente != AucuneQuestion {
		if c.Type != CmdRepondre {
			return
		}
		p.repondre(c)
		if p.attente == AucuneQuestion && p.fin == nil {
			p.reprendre(p.tourDiffere, p.bonusDiffere)
		}
		return
	}
	bonus := p.bonusEnAttente
	p.bonusEnAttente = false
	tour := p.lireCommande(c)
	if p.attente != AucuneQuestion {
		p.tourDiffere, p.bonusDiffere = tour, bonus
		return
	}
	p.reprendre(tour, bonus)
}

// reprendre finit le tour d'une commande, une fois ses questions répondues.
func (p *Partie) reprendre(tour, bonus bool) {
	switch {
	case p.fin != nil:
		return
	case bonus && tour:
		p.decouvrir()
		p.finDuTour()
	case bonus:
		p.bonusEnAttente = true // commande gratuite : le joueur accéléré rejoue encore
		return
	case tour && !p.milieuDuTour():
		return
	}
	p.avancer()
}

// repondre dispatche la réponse à la question en attente.
func (p *Partie) repondre(c Commande) {
	switch p.attente {
	case QuestionObjet, QuestionAbandonForce:
		p.repondreObjet(c.Lettre)
	case QuestionPiece:
		p.attente = AucuneQuestion
		p.effacerLigne()
		p.enleverPiece(c.Lettre)
	case QuestionDoigt:
		p.attente = AucuneQuestion
		p.effacerLigne()
		p.oterDuDoigt(int(c.Lettre - '0'))
	case QuestionDirection:
		p.attente = AucuneQuestion
		p.diriger(c.Direction)
	case QuestionNom:
		p.attente = AucuneQuestion
		p.nommerType(c.Texte)
	}
}

// lireCommande reproduit 0xF020 ; elle dit si la commande a coûté un tour.
func (p *Partie) lireCommande(c Commande) bool {
	p.effacerLigne()
	p.monstresReveles = false
	if p.Joueur.Int < 1 {
		p.terminer(CauseFolie)
		return false
	}
	switch c.Type {
	case CmdDeplacer:
		return p.deplacer(c.Direction)
	case CmdAttendre:
		return true
	case CmdDescendre:
		p.descendre()
		return true
	case CmdMonter:
		p.monter()
		return true
	case CmdSuicider:
		p.terminer(CauseLassitude)
	case CmdAbandonner:
		p.terminer(CauseAbandon)
	case CmdManger:
		p.manger()
		return true
	case CmdBoire, CmdLire, CmdLaisser, CmdBrandir, CmdRevetir, CmdEnfiler, CmdBaguette, CmdLancer:
		if c.Type == CmdLire && p.Joueur.A(EffetAveugle) {
			return true // sous cécité, « l » ne fait rien (0xF342)
		}
		p.selection(c.Type)
		return true
	case CmdRenommer:
		p.selection(c.Type)
	case CmdAcheter:
		cat := CatArmure
		if c.Lettre == '2' {
			cat = CatArme
		}
		p.acheter(cat, c.Article)
	case CmdReparer:
		p.reparer(c.Article)
	case CmdEnlever:
		p.enleverArmure()
		return true
	case CmdOterAnneau:
		p.oterAnneau()
		return true
	}
	return false
}
