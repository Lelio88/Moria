package ecrans

import (
	"github.com/Lelio88/moria/internal/jeu"
	"github.com/Lelio88/moria/internal/reglages"
)

// Animations : les événements de la partie (jeu.Evenement), traduits en cases de l'écran
// pour un affichage qui sait les animer et les sonoriser (la fenêtre). Le terminal les
// ignore. Les bruits suivent les animations : ce que le joueur ne voit pas ne s'entend pas
// non plus, sauf ce qui lui arrive à lui (objet utilisé, souffle reçu).
//
// Choix non évidents :
//   - On n'anime que ce que le joueur voit : un monstre qui bouge n'est animé que si la case
//     d'arrivée le montre, et un monstre tué ne s'efface en fondu que s'il était dessiné juste
//     avant, sous l'apparence dessinée (déguisement, hallucination). Rien ne trahit un
//     monstre invisible ou hors de vue.
//   - Ce que le cœur ne relève pas se déduit de deux dessins successifs : PV perdus hors des
//     coups de monstre (piège, poison, chute), téléportation (le joueur change de case sans
//     pas), changement de niveau (qui remplace tout le reste : un fondu au noir).
//   - Les animations d'une commande forment un lot numéroté : l'affichage rejoue un lot une
//     seule fois, même si l'écran est redessiné plusieurs fois (confirmation, « encore »).

// GenreAnimation dit ce qu'il faut animer.
type GenreAnimation uint8

// Animations possibles.
const (
	AnimPas           GenreAnimation = iota + 1 // Tuile glisse de De à Vers ; Fond est sous Vers
	AnimCoup                                    // le joueur touche le monstre en Vers (Valeur : dégâts)
	AnimRate                                    // le joueur manque la case Vers
	AnimTouche                                  // le joueur (Vers) perd Valeur PV sous les coups d'un monstre (De s'il est vu)
	AnimEsquive                                 // un monstre manque le joueur (Vers)
	AnimMort                                    // Tuile s'efface en Vers
	AnimProjectile                              // un objet (Valeur : catégorie) ou un sort file de De à Vers
	AnimOr                                      // Valeur pièces d'or ramassées en Vers
	AnimBlessure                                // le joueur (Vers) perd Valeur PV hors des coups de monstre
	AnimTeleportation                           // le joueur passe de De à Vers sans marcher
	AnimNiveau                                  // nouveau niveau : fondu au noir
	AnimObjet                                   // le joueur utilise un objet (Valeur : catégorie, TypeObjet : type)
	AnimSouffle                                 // le joueur (Vers) perd Valeur PV dans le feu d'un dragon
)

// ProjectileSort : Valeur d'une AnimProjectile de baguette.
const ProjectileSort = jeu.ProjectileSort

// Point est une case de l'écran 80 × 25, 1-based.
type Point struct{ X, Y int }

// Animation est un fait à animer, en cases de l'écran.
type Animation struct {
	Genre    GenreAnimation
	De, Vers Point
	Tuile    Tuile // ce qui bouge ou disparaît, tel que dessiné ; l'attaquant vu d'un AnimTouche
	Fond     Tuile // terrain dessiné sous la case d'arrivée d'un pas
	Valeur   int
	// TypeObjet : type de l'objet d'un AnimObjet, dans sa catégorie (Valeur).
	TypeObjet int
}

// NiveauAnimations : réglage Animations, pour l'affichage.
type NiveauAnimations uint8

// Niveaux d'animation.
const (
	AnimationsCompletes NiveauAnimations = iota
	AnimationsReduites                   // ni tremblement, ni éclat, ni vacillement
	AnimationsAucune
)

// Rendu : les réglages qui ne regardent que l'affichage (la fenêtre), joints à chaque écran,
// et la musique que l'écran appelle.
type Rendu struct {
	Animations NiveauAnimations
	Cathodique bool
	Musique    Musique
	// Volumes, de 0 à 100 %.
	VolumeMusique, VolumeBruitages int
}

// GenreMusique : le moment de jeu que la musique accompagne.
type GenreMusique uint8

// Moments de jeu.
const (
	MusiqueMenu     GenreMusique = iota // hors partie : menu, création, réglages, scores
	MusiqueNiveau                       // la partie, au niveau Niveau
	MusiqueMort                         // la fin d'une partie perdue
	MusiqueVictoire                     // la sortie de Moria, le Silmaril en main
)

// Musique : ce que l'écran montré appelle ; l'affichage choisit les morceaux.
type Musique struct {
	Genre  GenreMusique
	Niveau int
}

// appliquerRendu joint à l'écran les réglages d'affichage en cours.
func (a *Application) appliquerRendu() {
	r := Rendu{Cathodique: a.r.Cathodique, Musique: a.musique, VolumeMusique: a.r.VolumeMusique,
		VolumeBruitages: a.r.VolumeBruitages}
	switch a.r.Animations {
	case reglages.AnimationsReduites:
		r.Animations = AnimationsReduites
	case reglages.AnimationsAucune:
		r.Animations = AnimationsAucune
	}
	a.e.rendu = r
}

// etatAnime : ce que deux dessins successifs comparent.
type etatAnime struct {
	position jeu.Position
	courant  int
	pv       int
	ok       bool
}

// animer traduit les événements en attente et les changements depuis le dessin précédent.
// Appelée après dessinerCarte : l'écran montre déjà l'état nouveau ; v.tuilesAvant, l'ancien.
func (v *vuePartie) animer() {
	j := &v.p.Joueur
	maintenant := etatAnime{position: j.Position, courant: v.p.Courant, pv: j.PV, ok: true}
	avant := v.avant
	v.avant = maintenant
	evenements := v.evenements
	v.evenements = nil
	if !avant.ok {
		return // premier dessin : rien n'a bougé
	}
	var anims []Animation
	if avant.courant != maintenant.courant {
		anims = []Animation{{Genre: AnimNiveau}}
	} else {
		anims = v.traduire(evenements, avant)
	}
	if len(anims) == 0 {
		return
	}
	v.nouveauLot()
	v.animations = anims
}

// nouveauLot numérote un nouveau lot d'animations. La numérotation est celle de toute la
// séance (Application.lots), pas de la seule partie : la fenêtre ne joue les bruits et les
// animations que d'un lot plus récent que le dernier reçu, et une nouvelle partie qui
// repartirait de 1 resterait muette.
func (v *vuePartie) nouveauLot() {
	v.a.lots++
	v.lot = v.a.lots
}

// traduire : les événements du niveau courant, puis les pertes de PV et la téléportation
// que les événements n'expliquent pas.
func (v *vuePartie) traduire(evenements []jeu.Evenement, avant etatAnime) []Animation {
	var out []Animation
	pas, touche := false, 0
	for _, e := range evenements {
		if e.Niveau != v.p.Courant {
			continue
		}
		if e.Type == jeu.EvPas && !e.Monstre {
			pas = true
		}
		if e.Type == jeu.EvTouche || e.Type == jeu.EvSouffle {
			touche += e.Valeur
		}
		if a, ok := v.traduireUn(e); ok {
			out = enchainer(out, a)
		}
	}
	joueur := v.versEcran(v.p.Joueur.Position)
	if perte := avant.pv - v.p.Joueur.PV - touche; perte > 0 {
		out = append(out, Animation{Genre: AnimBlessure, Vers: joueur, Valeur: perte})
	}
	if !pas && avant.position != v.p.Joueur.Position {
		out = append(out, Animation{Genre: AnimTeleportation, De: v.versEcran(avant.position), Vers: joueur})
	}
	return out
}

// enchainer : deux pas d'un même monstre dans le lot (monstre accéléré) n'en font qu'un.
func enchainer(out []Animation, a Animation) []Animation {
	if a.Genre == AnimPas {
		for i := range out {
			if out[i].Genre == AnimPas && out[i].Vers == a.De && out[i].Tuile == a.Tuile {
				out[i].Vers, out[i].Fond = a.Vers, a.Fond
				return out
			}
		}
	}
	return append(out, a)
}

// traduireUn : l'animation d'un événement, ou faux si le joueur ne doit pas la voir.
func (v *vuePartie) traduireUn(e jeu.Evenement) (Animation, bool) {
	de, vers := v.versEcran(e.De), v.versEcran(e.Vers)
	joueur := v.versEcran(v.p.Joueur.Position)
	switch e.Type {
	case jeu.EvPas:
		t := v.tuileEcran(vers)
		if e.Monstre && t.Genre != TuileMonstre || !e.Monstre && t.Genre != TuileJoueur {
			return Animation{}, false // arrivée invisible : rien ne bouge aux yeux du joueur
		}
		return Animation{Genre: AnimPas, De: de, Vers: vers, Tuile: t, Fond: v.fondEn(e.Vers)}, true
	case jeu.EvCoup:
		return Animation{Genre: AnimCoup, Vers: vers, Valeur: e.Valeur}, true
	case jeu.EvRate:
		return Animation{Genre: AnimRate, Vers: vers}, true
	case jeu.EvTouche:
		a := Animation{Genre: AnimTouche, Vers: joueur, Valeur: e.Valeur}
		if t := v.tuileEcran(de); t.Genre == TuileMonstre {
			a.De, a.Tuile = de, t
		}
		return a, true
	case jeu.EvSouffle:
		return Animation{Genre: AnimSouffle, Vers: joueur, Valeur: e.Valeur}, true
	case jeu.EvObjet:
		return Animation{Genre: AnimObjet, Vers: joueur, Valeur: e.Valeur, TypeObjet: e.TypeObjet}, true
	case jeu.EvEsquive:
		return Animation{Genre: AnimEsquive, Vers: joueur}, true
	case jeu.EvMort:
		t := v.tuileAvant(vers)
		if t.Genre != TuileMonstre {
			return Animation{}, false // il n'était pas dessiné : rien ne s'efface
		}
		return Animation{Genre: AnimMort, Vers: vers, Tuile: t}, true
	case jeu.EvProjectile:
		return Animation{Genre: AnimProjectile, De: de, Vers: vers, Valeur: e.Valeur}, true
	case jeu.EvOr:
		return Animation{Genre: AnimOr, Vers: vers, Valeur: e.Valeur}, true
	}
	return Animation{}, false
}

// versEcran : la case d'écran d'une position de carte (désorientation comprise).
func (v *vuePartie) versEcran(q jeu.Position) Point {
	return Point{X: q.X + v.decalage.X, Y: q.Y + 1 + v.decalage.Y}
}

func dansLEcran(p Point) bool { return p.X >= 1 && p.X <= Colonnes && p.Y >= 1 && p.Y <= Lignes }

func (v *vuePartie) tuileEcran(p Point) Tuile {
	if !dansLEcran(p) {
		return Tuile{}
	}
	return v.a.e.Case(p.X, p.Y).Tuile
}

func (v *vuePartie) tuileAvant(p Point) Tuile {
	if !dansLEcran(p) {
		return Tuile{}
	}
	return v.tuilesAvant[p.Y-1][p.X-1]
}

// fondEn : le terrain que la case q montrerait sans ce qui s'y tient (vide si elle n'est pas
// vue : on ne devine rien de plus que la carte).
func (v *vuePartie) fondEn(q jeu.Position) Tuile {
	terrain, vu := v.terrainMontre(q)
	if !vu {
		return Tuile{}
	}
	return tuileTerrain(terrain)
}

// retenirTuiles garde les tuiles de l'écran qui vient d'être dessiné (morts du lot suivant).
func (v *vuePartie) retenirTuiles() {
	for y := 1; y <= Lignes; y++ {
		for x := 1; x <= Colonnes; x++ {
			v.tuilesAvant[y-1][x-1] = v.a.e.Case(x, y).Tuile
		}
	}
}

// lumiere : les cases de l'écran que le joueur voit en ce moment, et la sienne.
func (v *vuePartie) lumiere(pn *Panneau) {
	p := v.p
	for y := 1; y <= jeu.Hauteur; y++ {
		for x := 1; x <= jeu.Largeur; x++ {
			q := jeu.Position{Y: y, X: x}
			if s := v.versEcran(q); dansLEcran(s) && (p.Visible(q) || q == p.Joueur.Position) {
				pn.Eclairees[s.Y-1][s.X-1] = true
			}
		}
	}
	pn.Joueur = v.versEcran(p.Joueur.Position)
}
