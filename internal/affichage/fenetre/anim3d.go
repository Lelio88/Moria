package fenetre

import (
	"fmt"

	"github.com/Lelio88/moria/internal/ecrans"
)

// Animations en première personne : le lot d'animations de la carte (animation.go) rejoué
// dans la vue (vue3d.go). Fonction pure : à l'image t, la scène rend ce que la vue ajoute
// (monstres qui glissent ou s'effacent, éclats sur les monstres touchés, projectiles qui
// filent, débris, chiffres qui s'élèvent, éclairs de tout l'écran) et le geste des mains
// (mains3d.go). Le tremblement, les bords rouges et le fondu au noir viennent des calques de
// la carte, communs aux deux vues.
//
// Choix non évidents :
//   - Le joueur est la caméra : ce qui le vise (chiffre d'un coup reçu, or ramassé) s'affiche
//     au milieu de l'écran plutôt que dans la scène, et ce qu'il fait (frapper, lancer, boire)
//     se voit à ses mains.
//   - Les réglages d'animation valent comme sur la carte : sans animations, seuls les
//     chiffres restent, immobiles ; réduites, ni éclat, ni éclair, ni débris.

// Durées des gestes, en images.
const (
	dureeAttaque3D = 16
	dureeRecul3D   = 12
	dureeLancer3D  = 14
	dureeObjet3D   = 40
	dureeArme3D    = 30
	hautProjectile = 0.42 // un projectile file un peu sous les yeux (en cases)
	tailleProj3D   = 0.22
	tailleSort3D   = 0.18
	tailleDebris3D = 0.05
	monteeTexte3D  = 0.45 // en cases : un chiffre s'élève au-dessus du monstre
)

// cellule : la case de la scène d'une case d'écran.
type cellule [2]int

func celluleDe(p ecrans.Point) cellule { return cellule{p.X - 1, p.Y - premiereLigneCarte} }

func (c cellule) centre() (float64, float64) { return float64(c[0]) + 0.5, float64(c[1]) + 0.5 }

// eclat3D : un monstre touché s'illumine de la teinte, de la force donnée.
type eclat3D struct {
	force  float32
	teinte [3]uint8
}

// texte3D : un chiffre qui s'élève au-dessus d'une case, ou au milieu de l'écran (joueur).
type texte3D struct {
	ou        cellule
	surJoueur bool
	texte     string
	teinte    teinte
	montee    float64 // de 0 à 1
	voile     float32
}

// geste3D : ce que font les mains ; chaque progression va de 0 à 1, négative s'il n'y a rien.
type geste3D struct {
	attaque, recul, lancer, objet, changeArme float64
	imageObjet                                string
}

func gesteNul() geste3D {
	return geste3D{attaque: -1, recul: -1, lancer: -1, objet: -1, changeArme: -1}
}

// categorieArme : la catégorie des armes dans un AnimObjet (images/objet-7-arme.png) ; s'en
// servir, c'est la manier : la main droite change d'arme, la torche reste en main.
const categorieArme = 7

// effets3D : ce que le lot en cours ajoute à la vue à une image.
type effets3D struct {
	places     map[cellule][2]float64 // un monstre qui glisse : sa case d'arrivée → sa position
	eclats     map[cellule]eclat3D
	sprites    []sprite3D // monstres qui s'effacent, projectiles, débris
	textes     []texte3D
	flash      teinte
	forceFlash float32
	geste      geste3D
}

// anime : vrai si les effets changent la vue (il faut la recalculer à chaque image).
func (e *effets3D) anime() bool {
	return len(e.places)+len(e.eclats)+len(e.sprites) > 0
}

// Teintes des éclats, en couleurs de rendu.
var (
	eclatRouge = [3]uint8{255, 70, 50}
	eclatBlanc = [3]uint8{255, 255, 255}
	debrisGris = [3]uint8{190, 190, 190}
	debrisOr   = [3]uint8{255, 230, 90}
	lueurSort  = [3]uint8{110, 140, 255}
)

// effets3D rend les effets de la scène à l'image t ; joueur est la case d'écran du héros.
func (s scene) effets3D(t int, joueur ecrans.Point) effets3D {
	ef := effets3D{geste: gesteNul()}
	e := t - s.debut
	if e < 0 || s.finie(t) {
		return ef
	}
	for _, a := range s.anims {
		s.animer3D(&ef, a, e, joueur)
	}
	return ef
}

func (s scene) animer3D(ef *effets3D, a ecrans.Animation, e int, joueur ecrans.Point) {
	switch a.Genre {
	case ecrans.AnimPas:
		s.glisser3D(ef, a, e)
	case ecrans.AnimCoup:
		s.eclater3D(ef, celluleDe(a.Vers), e, eclatRouge)
		ef.textes = s.chiffre3D(ef.textes, celluleDe(a.Vers), false, e, fmt.Sprintf("-%d", a.Valeur), teinteRougeVif)
		s.gesteDe(&ef.geste.attaque, e, dureeAttaque3D)
	case ecrans.AnimRate:
		s.debris3D(ef, celluleDe(a.Vers), e, dureeAnneau, debrisGris)
		s.gesteDe(&ef.geste.attaque, e, dureeAttaque3D)
	case ecrans.AnimEsquive:
		s.gesteDe(&ef.geste.recul, e, dureeRecul3D/2)
	case ecrans.AnimTouche, ecrans.AnimBlessure, ecrans.AnimSouffle:
		ef.textes = s.chiffre3D(ef.textes, cellule{}, true, e, fmt.Sprintf("-%d", a.Valeur), teinteRougeVif)
		if a.Genre == ecrans.AnimTouche && a.De != (ecrans.Point{}) {
			s.eclater3D(ef, celluleDe(a.De), e, eclatBlanc)
		}
		if a.Genre == ecrans.AnimSouffle {
			s.eclairer3D(ef, e, dureeEclat*2, teinteRougeVif)
		}
		s.gesteDe(&ef.geste.recul, e, dureeRecul3D)
	case ecrans.AnimMort:
		s.effacer3D(ef, a, e)
	case ecrans.AnimProjectile:
		s.projectile3D(ef, a, e)
		if a.De == joueur {
			s.gesteDe(&ef.geste.lancer, e, dureeLancer3D)
		}
	case ecrans.AnimOr:
		ef.textes = s.chiffre3D(ef.textes, cellule{}, true, e, fmt.Sprintf("+%d", a.Valeur), teinteJaune)
	case ecrans.AnimTeleportation:
		s.eclairer3D(ef, e, dureeTeleport, teinteBleu)
	case ecrans.AnimObjet:
		if a.Valeur == categorieArme {
			s.gesteDe(&ef.geste.changeArme, e, dureeArme3D)
			return
		}
		if nom, ok := nomImage(ecrans.Tuile{Genre: ecrans.TuileObjet, Code: a.Valeur}); ok {
			s.gesteDe(&ef.geste.objet, e, dureeObjet3D)
			if ef.geste.objet >= 0 {
				ef.geste.imageObjet = nom
			}
		}
	}
}

// gesteDe : la progression d'un geste de la durée donnée (sans animations : aucun geste).
func (s scene) gesteDe(p *float64, e, duree int) {
	if s.aucune() || e >= duree {
		return
	}
	*p = max(*p, float64(e)/float64(duree))
}

// glisser3D : un monstre qui fait un pas glisse de sa case de départ à celle d'arrivée (le
// pas du joueur, lui, est le glissement de la caméra).
func (s scene) glisser3D(ef *effets3D, a ecrans.Animation, e int) {
	if s.aucune() || e >= dureePas || a.Tuile.Genre != ecrans.TuileMonstre {
		return
	}
	dx, dy := celluleDe(a.De).centre()
	vx, vy := celluleDe(a.Vers).centre()
	f := lisser(float64(e+1) / dureePas)
	if ef.places == nil {
		ef.places = map[cellule][2]float64{}
	}
	ef.places[celluleDe(a.Vers)] = [2]float64{dx + (vx-dx)*f, dy + (vy-dy)*f}
}

// eclater3D : le monstre de la case s'illumine puis s'éteint (complètes seulement).
func (s scene) eclater3D(ef *effets3D, c cellule, e int, t [3]uint8) {
	if !s.completes() || e >= dureeEclat {
		return
	}
	if ef.eclats == nil {
		ef.eclats = map[cellule]eclat3D{}
	}
	ef.eclats[c] = eclat3D{force: float32(0.85 * (1 - float64(e)/dureeEclat)), teinte: t}
}

// eclairer3D : tout l'écran s'éclaire de la teinte, puis s'éteint (complètes seulement).
func (s scene) eclairer3D(ef *effets3D, e, duree int, t teinte) {
	if !s.completes() || e >= duree {
		return
	}
	if f := float32(0.55 * (1 - float64(e)/float64(duree))); f > ef.forceFlash {
		ef.flash, ef.forceFlash = t, f
	}
}

// chiffre3D : un nombre qui s'élève et s'estompe (immobile sans animations).
func (s scene) chiffre3D(textes []texte3D, c cellule, surJoueur bool, e int, texte string, t teinte) []texte3D {
	if e >= dureeChiffre {
		return textes
	}
	tx := texte3D{ou: c, surJoueur: surJoueur, texte: texte, teinte: t}
	if !s.aucune() {
		tx.montee = float64(e) / dureeChiffre
		if e > dureeChiffre/2 {
			tx.voile = float32(e-dureeChiffre/2) / (dureeChiffre / 2)
		}
	}
	return append(textes, tx)
}

// effacer3D : le monstre tué pâlit debout dans sa case, et quelques éclats s'en échappent.
func (s scene) effacer3D(ef *effets3D, a ecrans.Animation, e int) {
	nom, ok := nomImage(a.Tuile)
	if s.aucune() || e >= dureeMort || !ok {
		return
	}
	x, y := celluleDe(a.Vers).centre()
	ef.sprites = append(ef.sprites, sprite3D{x: x, y: y, image: nom, taille: tailleMons,
		voile: float32(e) / dureeMort})
	if s.completes() {
		s.debris3D(ef, celluleDe(a.Vers), e, dureeMort, eclatRouge)
	}
}

// debris3D : quatre petits carrés qui s'écartent du milieu de la case et s'estompent.
func (s scene) debris3D(ef *effets3D, c cellule, e, duree int, couleur [3]uint8) {
	if s.aucune() || e >= duree || (!s.completes() && couleur != debrisGris) {
		return
	}
	x, y := c.centre()
	r := 0.35 * float64(e) / float64(duree)
	for _, d := range [4][2]float64{{1, 1}, {-1, 1}, {1, -1}, {-1, -1}} {
		ef.sprites = append(ef.sprites, sprite3D{x: x + d[0]*r, y: y + d[0]*r*0.5, couleur: couleur,
			taille: tailleDebris3D, z: 0.4 + d[1]*r, voile: float32(e) / float32(duree), lueur: true})
	}
}

// projectile3D : l'objet lancé (son icône) ou le sort (une lueur bleue) file vers sa cible.
func (s scene) projectile3D(ef *effets3D, a ecrans.Animation, e int) {
	if s.aucune() {
		return
	}
	duree := max(abs(a.Vers.X-a.De.X), abs(a.Vers.Y-a.De.Y), 1) * imagesParCase
	if e >= duree {
		return
	}
	dx, dy := celluleDe(a.De).centre()
	vx, vy := celluleDe(a.Vers).centre()
	f := float64(e+1) / float64(duree)
	sp := sprite3D{x: dx + (vx-dx)*f, y: dy + (vy-dy)*f, z: hautProjectile, taille: tailleProj3D}
	if a.Valeur == ecrans.ProjectileSort {
		sp.couleur, sp.taille, sp.lueur = lueurSort, tailleSort3D, true
	} else if nom, ok := nomImage(ecrans.Tuile{Genre: ecrans.TuileObjet, Code: a.Valeur}); ok {
		sp.image = nom
	} else {
		return
	}
	ef.sprites = append(ef.sprites, sp)
}

// avecEffets : les sprites de la scène, déplacés et éclairés par les effets, plus les leurs.
func avecEffets(objets []sprite3D, ef *effets3D) []sprite3D {
	if !ef.anime() {
		return objets
	}
	out := make([]sprite3D, 0, len(objets)+len(ef.sprites))
	for _, sp := range objets {
		c := cellule{int(sp.x), int(sp.y)}
		if p, ok := ef.places[c]; ok {
			sp.x, sp.y = p[0], p[1]
		}
		if ec, ok := ef.eclats[c]; ok {
			sp.eclat, sp.teinteEclat = ec.force, ec.teinte
		}
		out = append(out, sp)
	}
	return append(out, ef.sprites...)
}
