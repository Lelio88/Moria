package fenetre

import (
	"fmt"
	"math"

	"github.com/Lelio88/moria/internal/ecrans"
)

// Animations de la carte : une scène joue le lot d'animations d'une commande
// (ecrans.Panneau.Animations) par-dessus le canevas, sans jamais retenir le clavier ; un
// nouveau lot coupe la scène en cours. Fonctions pures : à l'image t, la scène rend ce qu'il
// faut dessiner (masques, sprites, effets) et l'état de l'écran (tremblement, rougeur, noir).
//
// Selon le réglage Animations :
//   - complètes : tout ;
//   - réduites : glissés, fondus, projectiles et chiffres, mais ni tremblement, ni éclat, ni
//     rougeur, ni étincelles (confort visuel) ;
//   - aucune : seulement les chiffres de dégâts et d'or, immobiles.

// Durées, en images (60 par seconde).
const (
	dureePas         = 6
	dureeEclat       = 14
	dureeChiffre     = 50
	dureeMort        = 24
	imagesParCase    = 2 // vitesse d'un projectile
	dureeAnneau      = 16
	dureeTremblement = 14
	dureeTeleport    = 24
	dureeNiveau      = 30
	amplitude        = 5.0 // tremblement, en pixels
	monteeChiffre    = 40  // pixels parcourus par un chiffre qui s'élève
)

// scene : le lot en cours, depuis l'image debut.
type scene struct {
	lot    int
	debut  int
	anims  []ecrans.Animation
	niveau ecrans.NiveauAnimations
	poupee *ecrans.Poupee // le héros équipé, qui glisse à la place de la tuile du joueur
}

// calques : ce qu'une scène dessine à une image.
type calques struct {
	masques  []ordre // sous les sprites : effacent l'arrivée d'un glissé
	sprites  []ordre // tuiles qui glissent ou s'effacent ; la lumière passe par-dessus
	effets   []ordre // éclats, chiffres, projectiles : au-dessus de la lumière
	decalage point   // tremblement de l'écran
	rougeur  float64 // bords rouges (joueur touché), de 0 à 1
	noir     float64 // fondu au noir de la carte (changement de niveau), de 0 à 1
}

// pixel : le coin d'une case d'écran 1-based.
func pixel(p ecrans.Point) (int, int) { return (p.X - 1) * cote, (p.Y - 1) * cote }

func lineaire(a, b int, f float64) int { return a + int(math.Round(float64(b-a)*f)) }

// calques rend la scène à l'image t.
func (s scene) calques(t int) calques {
	var c calques
	e := t - s.debut
	if e < 0 {
		return c
	}
	for _, a := range s.anims {
		s.animer(&c, a, e)
	}
	return c
}

func (s scene) completes() bool { return s.niveau == ecrans.AnimationsCompletes }
func (s scene) aucune() bool    { return s.niveau == ecrans.AnimationsAucune }

// animer ajoute aux calques l'animation a, e images après son début.
func (s scene) animer(c *calques, a ecrans.Animation, e int) {
	switch a.Genre {
	case ecrans.AnimPas:
		s.glisser(c, a, e)
	case ecrans.AnimCoup:
		s.eclat(c, a.Vers, e, teinteRougeVif)
		s.chiffre(c, a.Vers, e, fmt.Sprintf("-%d", a.Valeur), teinteRougeVif)
	case ecrans.AnimRate, ecrans.AnimEsquive:
		s.anneau(c, a.Vers, e)
	case ecrans.AnimTouche, ecrans.AnimBlessure:
		s.chiffre(c, a.Vers, e, fmt.Sprintf("-%d", a.Valeur), teinteRougeVif)
		if a.Genre == ecrans.AnimTouche && a.De != (ecrans.Point{}) {
			s.eclat(c, a.De, e, teinteBlanc)
		}
		s.secouer(c, e)
	case ecrans.AnimSouffle: // le feu du dragon : un éclat rouge sur le héros, l'écran tremble
		s.chiffre(c, a.Vers, e, fmt.Sprintf("-%d", a.Valeur), teinteRougeVif)
		s.eclat(c, a.Vers, e, teinteRougeVif)
		s.secouer(c, e)
	case ecrans.AnimMort:
		s.effacer(c, a, e)
	case ecrans.AnimProjectile:
		s.projectile(c, a, e)
	case ecrans.AnimOr:
		s.chiffre(c, a.Vers, e, fmt.Sprintf("+%d", a.Valeur), teinteJaune)
		s.etincelles(c, a.Vers, e)
	case ecrans.AnimTeleportation:
		s.eclat(c, a.De, e, teinteBleu)
		s.eclat(c, a.Vers, e, teinteBleu)
	case ecrans.AnimNiveau:
		if !s.aucune() && e < dureeNiveau {
			c.noir = max(c.noir, 1-float64(e)/dureeNiveau)
		}
	}
}

// glisser : la tuile part de De et arrive à Vers ; l'arrivée montre son fond en attendant.
func (s scene) glisser(c *calques, a ecrans.Animation, e int) {
	if s.aucune() || e >= dureePas {
		return
	}
	vx, vy := pixel(a.Vers)
	if nom, ok := nomImage(a.Fond); ok {
		c.masques = append(c.masques, ordre{genre: ordreTuile, x: vx, y: vy, l: cote, h: cote, image: nom})
	} else {
		c.masques = append(c.masques, ordre{genre: ordreRect, x: vx, y: vy, l: cote, h: cote, teinte: teinteNoir})
	}
	dx, dy := pixel(a.De)
	f := lisser(float64(e+1) / dureePas)
	x, y := lineaire(dx, vx, f), lineaire(dy, vy, f)
	if s.poupee != nil && a.Tuile == (ecrans.Tuile{Genre: ecrans.TuileJoueur, Code: ecrans.JoueurNormal}) {
		c.sprites = append(c.sprites, ordresPoupee(*s.poupee, x, y, cote)...)
		return
	}
	nom, ok := nomImage(a.Tuile)
	if !ok {
		return
	}
	c.sprites = append(c.sprites, ordre{genre: ordreTuile, x: x, y: y, l: cote, h: cote, image: nom})
}

// lisser : départ et arrivée en douceur.
func lisser(f float64) float64 { return f * f * (3 - 2*f) }

// effacer : la tuile du monstre tué pâlit, et quelques éclats s'en échappent.
func (s scene) effacer(c *calques, a ecrans.Animation, e int) {
	if s.aucune() || e >= dureeMort {
		return
	}
	nom, ok := nomImage(a.Tuile)
	if !ok {
		return
	}
	x, y := pixel(a.Vers)
	f := float64(e) / dureeMort
	c.sprites = append(c.sprites, ordre{genre: ordreTuile, x: x, y: y, l: cote, h: cote, image: nom,
		voile: float32(f)})
	if s.completes() {
		s.debris(c, a.Vers, e, dureeMort, teinteRougeVif)
	}
}

// eclat : la case s'illumine puis s'éteint (complètes seulement).
func (s scene) eclat(c *calques, p ecrans.Point, e int, t teinte) {
	if !s.completes() || e >= dureeEclat {
		return
	}
	x, y := pixel(p)
	c.effets = append(c.effets, ordre{genre: ordreRect, x: x, y: y, l: cote, h: cote, teinte: t,
		voile: float32(0.4 + 0.6*float64(e)/dureeEclat)})
}

// chiffre : un nombre qui s'élève de la case et s'estompe (immobile sans animations).
func (s scene) chiffre(c *calques, p ecrans.Point, e int, texte string, t teinte) {
	if e >= dureeChiffre {
		return
	}
	x, y := pixel(p)
	l := len([]rune(texte)) * largeurTexte
	x += (cote - l) / 2
	voile := float32(0)
	if !s.aucune() {
		y -= int(float64(monteeChiffre) * float64(e) / dureeChiffre)
		if e > dureeChiffre/2 {
			voile = float32(e-dureeChiffre/2) / (dureeChiffre / 2)
		}
	}
	y -= cote / 2
	c.effets = append(c.effets,
		ordre{genre: ordreTexte, x: x + 2, y: y + 2, l: l, h: cote, texte: texte, teinte: teinteNoir, voile: voile},
		ordre{genre: ordreTexte, x: x, y: y, l: l, h: cote, texte: texte, teinte: t, voile: voile})
}

// anneau : un coup dans le vide, quatre points qui s'écartent de la case.
func (s scene) anneau(c *calques, p ecrans.Point, e int) {
	if s.aucune() || e >= dureeAnneau {
		return
	}
	s.debris(c, p, e, dureeAnneau, teinteGris)
}

// debris : quatre petits carrés qui s'écartent du centre de la case et s'estompent.
func (s scene) debris(c *calques, p ecrans.Point, e, duree int, t teinte) {
	x, y := pixel(p)
	cx, cy := x+cote/2, y+cote/2
	r := cote / 2 * e / duree
	const taille = 4
	for _, d := range [4]point{{1, 1}, {-1, 1}, {1, -1}, {-1, -1}} {
		c.effets = append(c.effets, ordre{genre: ordreRect, x: cx + d.x*r - taille/2, y: cy + d.y*r - taille/2,
			l: taille, h: taille, teinte: t, voile: float32(e) / float32(duree)})
	}
}

// etincelles : l'or ramassé scintille (complètes seulement).
func (s scene) etincelles(c *calques, p ecrans.Point, e int) {
	if s.completes() && e < dureeAnneau {
		s.debris(c, p, e, dureeAnneau, teinteJaune)
	}
}

// secouer : l'écran tremble et ses bords rougissent (complètes seulement).
func (s scene) secouer(c *calques, e int) {
	if !s.completes() || e >= dureeTremblement {
		return
	}
	f := 1 - float64(e)/dureeTremblement
	c.decalage = point{int(math.Round(amplitude * f * math.Sin(float64(e)*2.1))),
		int(math.Round(amplitude * f * math.Cos(float64(e)*1.7)))}
	c.rougeur = max(c.rougeur, f)
}

// projectile : l'objet lancé (son icône, réduite) ou le sort (un éclat bleu) file vers Vers.
func (s scene) projectile(c *calques, a ecrans.Animation, e int) {
	if s.aucune() {
		return
	}
	dist := max(abs(a.Vers.X-a.De.X), abs(a.Vers.Y-a.De.Y), 1)
	duree := dist * imagesParCase
	if e >= duree {
		return
	}
	dx, dy := pixel(a.De)
	vx, vy := pixel(a.Vers)
	f := float64(e+1) / float64(duree)
	x, y := lineaire(dx, vx, f), lineaire(dy, vy, f)
	const demi = cote / 2
	if a.Valeur == ecrans.ProjectileSort {
		c.effets = append(c.effets, ordre{genre: ordreRect, x: x + demi/2, y: y + demi/2, l: demi, h: demi,
			teinte: teinteBleu})
		return
	}
	if nom, ok := nomImage(ecrans.Tuile{Genre: ecrans.TuileObjet, Code: a.Valeur}); ok {
		c.effets = append(c.effets, ordre{genre: ordreTuile, x: x + demi/2, y: y + demi/2, l: demi, h: demi,
			image: nom})
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// finie : la scène n'a plus rien à dessiner à l'image t (la plus longue animation est
// celle des chiffres, ou d'un long projectile).
func (s scene) finie(t int) bool {
	e := t - s.debut
	for _, a := range s.anims {
		if a.Genre == ecrans.AnimProjectile {
			if e < max(abs(a.Vers.X-a.De.X), abs(a.Vers.Y-a.De.Y), 1)*imagesParCase {
				return false
			}
		}
	}
	return e >= dureeChiffre
}
