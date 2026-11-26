// Package fenetre est l'affichage graphique du remaster : une fenêtre Ebitengine qui montre
// les écrans de internal/ecrans, la carte en tuiles (Dungeon Crawl, CC0) et le texte dans la
// police VGA 8 × 16 de l'original.
//
// Choix non évidents :
//   - Les écrans (internal/ecrans) sont écrits comme une boucle bloquante (Console.Touche
//     attend une touche), alors qu'Ebitengine appelle Update et Draw soixante fois par
//     seconde. Lancer fait donc tourner les écrans dans une goroutine : Update leur passe les
//     touches par un canal, Montrer leur prend une copie de l'écran sous verrou.
//   - Fermer la fenêtre ne coupe pas le programme : la fenêtre répond Fermeture aux écrans,
//     qui terminent proprement (comme un terminal perdu), et Lancer attend leur fin.
//   - La mise en page (plan.go) et la traduction du clavier (clavier.go) sont des fonctions
//     pures, testées sans carte graphique ; seul Draw parle à Ebitengine.
//   - L'image se dessine sur un canevas de taille fixe qu'Ebitengine met à l'échelle de la
//     fenêtre sans la déformer ; elle n'est recalculée que quand l'écran change (ou le
//     défilement du journal, ou la place du menu). La bulle de survol et la zone survolée
//     se dessinent par-dessus, à chaque image.
//   - Par image, dans l'ordre : le canevas de l'écran, les glissés des animations, la
//     lumière (lumiere.go), les éclats et chiffres, le panneau (calque à part : le menu
//     d'actions ne passe jamais dans l'ombre), le curseur et la bulle ; puis, si le réglage
//     le demande, le filtre cathodique (cathodique.go) sur le tout. Les animations
//     (animation.go) ne retiennent jamais le clavier : un nouveau lot coupe le précédent.
//   - Le son (sons.go, audio.go) suit les mêmes lots que les animations : chaque lot ne
//     sonne qu'une fois ; la musique suit le moment de jeu que l'écran annonce (Rendu).
//   - La souris ne joue jamais elle-même : un clic devient une touche (ClicObjet, ClicMenu,
//     Échap pour fermer le menu) que les écrans traduisent comme le clavier. La molette fait
//     défiler le journal, sans rien dire aux écrans.
//
// Invariants : ce paquet n'importe pas l'autre affichage (internal/affichage/terminal) ni le
// cœur (internal/jeu) ; ce qu'il montre d'une case de carte vient de sa Tuile, jamais d'une
// déduction.
//
// Usage :
//
//	err := fenetre.Lancer("Moria", func(c ecrans.Console) error {
//		app := ecrans.NouvelleApplication(c, cat, cheminScores, graine)
//		return app.Lancer()
//	})
package fenetre

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/Lelio88/moria/internal/ecrans"
)

// capaciteTouches : touches tapées d'avance avant que les écrans ne les lisent.
const capaciteTouches = 64

// part de l'écran du moniteur occupée par la fenêtre à l'ouverture.
const partMoniteur = 0.9

// Fenetre est la Console des écrans dans une fenêtre Ebitengine.
type Fenetre struct {
	mu       sync.Mutex
	vue      instantane
	version  int // change à chaque Montrer ; Draw ne recalcule le canevas que si elle bouge
	touches  chan ecrans.Touche
	fermee   chan struct{} // fermé quand le joueur ferme la fenêtre
	fermer   sync.Once
	finie    chan struct{} // fermé quand les écrans ont fini
	errEcran error
}

// Montrer prend une copie de l'écran ; la fenêtre la dessinera à l'image suivante.
func (f *Fenetre) Montrer(e *ecrans.Ecran) {
	v := copier(e)
	f.mu.Lock()
	f.vue = v
	f.version++
	f.mu.Unlock()
}

// Touche attend une touche, ou rend Fermeture quand la fenêtre est fermée.
func (f *Fenetre) Touche() ecrans.Touche {
	select {
	case t := <-f.touches:
		return t
	case <-f.fermee:
		return ecrans.Touche{Speciale: ecrans.Fermeture}
	}
}

// ToucheAvant attend une touche au plus d ; faux si le délai est écoulé (lecture des
// rediffusions).
func (f *Fenetre) ToucheAvant(d time.Duration) (ecrans.Touche, bool) {
	minuteur := time.NewTimer(d)
	defer minuteur.Stop()
	select {
	case t := <-f.touches:
		return t, true
	case <-f.fermee:
		return ecrans.Touche{Speciale: ecrans.Fermeture}, true
	case <-minuteur.C:
		return ecrans.Touche{}, false
	}
}

// Lancer ouvre la fenêtre et y exécute les écrans (executer) jusqu'à leur fin. Il rend
// l'erreur des écrans, ou celle d'Ebitengine si la fenêtre n'a pas pu s'ouvrir.
func Lancer(titre string, executer func(ecrans.Console) error) error {
	r, err := chargerRessources()
	if err != nil {
		return err
	}
	crt, err := compilerCathodique()
	if err != nil {
		return err
	}
	icones, err := chargerIcones()
	if err != nil {
		return err
	}
	f := &Fenetre{
		touches: make(chan ecrans.Touche, capaciteTouches),
		fermee:  make(chan struct{}),
		finie:   make(chan struct{}),
	}
	go func() {
		defer close(f.finie)
		f.errEcran = executer(f)
	}()
	ebiten.SetWindowTitle(titre)
	ebiten.SetWindowIcon(icones)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowClosingHandled(true)
	ebiten.SetWindowSize(tailleInitiale())
	r3d, err := nouveauRendeur3D()
	if err != nil {
		return err
	}
	errJeu := ebiten.RunGame(&jeuEbiten{f: f, r: r, crt: crt, lumiere: nouveauxCalquesLumiere(),
		rougeur: imageRougeur(), son: nouvelleSonorisation(), v3d: etat3D{rendeur: r3d}})
	f.fermerFenetre()
	<-f.finie // les écrans finissent toujours : Touche rend Fermeture désormais
	if errJeu != nil && !errors.Is(errJeu, ebiten.Termination) {
		return errors.Join(fmt.Errorf("fenêtre : %w", errJeu), f.errEcran)
	}
	return f.errEcran
}

func (f *Fenetre) fermerFenetre() { f.fermer.Do(func() { close(f.fermee) }) }

// tailleInitiale : la plus grande fenêtre aux proportions du canevas qui tienne dans le
// moniteur.
func tailleInitiale() (int, int) {
	mw, mh := ebiten.Monitor().Size()
	w := int(float64(mw) * partMoniteur)
	h := w * hauteurCanevas / largeurCanevas
	if limite := int(float64(mh) * partMoniteur); h > limite {
		h = limite
		w = h * largeurCanevas / hauteurCanevas
	}
	return w, h
}

// jeuEbiten relie la Fenetre à la boucle d'Ebitengine.
type jeuEbiten struct {
	f       *Fenetre
	r       *ressources
	clavier clavier
	canevas *ebiten.Image
	dessine int   // version de l'écran déjà dessinée sur le canevas (0 : aucune)
	curseur ordre // curseur de l'écran dessiné
	image   int   // compteur d'images (clignotement du curseur)
	// Souris : état propre à la fenêtre (molette, ancre du menu), celui avec lequel le
	// canevas a été dessiné, et les zones et l'écran de ce dessin.
	ihm       ihm
	ihmDessin ihm
	zones     []zone
	vue       instantane
	// Animations, lumière et filtre : la scène du dernier lot, le calque du panneau (dessiné
	// après la lumière), les calques de lumière, l'image des bords rouges, l'image de
	// travail du filtre et son shader.
	scene   scene
	glisse  glisse // objet de l'inventaire en cours de glissé
	couche  *ebiten.Image
	lumiere calquesLumiere
	rougeur *ebiten.Image
	tampon  *ebiten.Image
	crt     *ebiten.Shader
	// son : musique et bruitages (audio.go) ; nil dans les tests, sans carte son.
	son *sonorisation
	// v3d : la vue première personne (vue3d_fenetre.go).
	v3d etat3D
	// fond : le couloir animé des menus du Remaster (menu3d.go).
	fond fondMenu
}

// Update lit le clavier et transmet les touches ; il arrête la boucle quand les écrans ont
// fini.
func (j *jeuEbiten) Update() error {
	select {
	case <-j.f.finie:
		return ebiten.Termination
	default:
	}
	if ebiten.IsWindowBeingClosed() {
		j.f.fermerFenetre()
		return nil
	}
	j.image++
	touches := j.clavier.lire()
	if t, ok := j.souris(); ok {
		touches = append(touches, t)
	}
	for _, t := range touches {
		select {
		case j.f.touches <- t:
		default: // file pleine : la touche est perdue, comme un tampon clavier saturé
		}
	}
	return nil
}

// glisse : un objet saisi dans l'inventaire, bouton tenu.
type glisse struct {
	actif  bool
	lettre rune
	x0, y0 int
	image  string
}

// sourisInventaire : saisir un objet, le lâcher sur une cible (ou cliquer), choisir au menu.
func (j *jeuEbiten) sourisInventaire(inv *ecrans.Inventaire, x, y int) (ecrans.Touche, bool) {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		if inv.Menu != nil {
			return clic(j.zones, true, x, y)
		}
		if z, ok := zoneEn(j.zones, x, y, zoneMenu); ok { // une action du détail de l'objet choisi
			return ecrans.Touche{Speciale: ecrans.ClicMenu, Rang: z.rang}, true
		}
		if z, ok := zoneEn(j.zones, x, y, zoneObjet); ok {
			j.glisse = glisse{actif: true, lettre: z.lettre, x0: x, y0: y, image: z.image}
		}
		return ecrans.Touche{}, false
	}
	if !j.glisse.actif || !inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
		return ecrans.Touche{}, false
	}
	g := j.glisse
	j.glisse = glisse{}
	t, ok := lacher(j.zones, g.lettre, g.x0, g.y0, x, y)
	if ok && t.Speciale == ecrans.ClicObjet {
		j.ihm.ancre = point{x, y}
	}
	return t, ok
}

// souris : la molette sur le journal le fait défiler ; un clic gauche devient une touche.
func (j *jeuEbiten) souris() (ecrans.Touche, bool) {
	x, y := ebiten.CursorPosition()
	if inv := j.vue.inventaire; inv != nil {
		return j.sourisInventaire(inv, x, y)
	}
	if j.vue.accueil != nil { // un clic sur une entrée du menu la valide
		if !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			return ecrans.Touche{}, false
		}
		if z, ok := zoneEn(j.zones, x, y, zoneMenu); ok {
			return ecrans.Touche{Speciale: ecrans.ClicMenu, Rang: z.rang}, true
		}
		return ecrans.Touche{}, false
	}
	j.glisse = glisse{}
	if _, dy := ebiten.Wheel(); dy != 0 {
		if _, ok := zoneEn(j.zones, x, y, zoneJournal); ok {
			if dy > 0 {
				j.ihm.defilement += pasMolette
			} else {
				j.ihm.defilement = max(j.ihm.defilement-pasMolette, 0)
			}
		}
	}
	if !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) || j.vue.panneau == nil {
		return ecrans.Touche{}, false
	}
	t, ok := clic(j.zones, j.vue.panneau.Menu != nil, x, y)
	if ok && t.Speciale == ecrans.ClicObjet {
		j.ihm.ancre = point{x, y}
	}
	return t, ok
}

// Draw recopie le canevas, recalculé seulement quand l'écran a changé, puis le curseur.
func (j *jeuEbiten) Draw(ecranEbiten *ebiten.Image) {
	j.f.mu.Lock()
	version := j.f.version
	var vue instantane
	if version != j.dessine {
		vue = j.f.vue // copie seulement quand l'écran a changé
	}
	j.f.mu.Unlock()
	if j.canevas == nil {
		j.canevas = ebiten.NewImage(largeurCanevas, hauteurCanevas)
		j.couche = ebiten.NewImage(largeurCanevas, hauteurCanevas)
		j.tampon = ebiten.NewImage(largeurCanevas, hauteurCanevas)
	}
	if version != j.dessine {
		j.vue = vue
		j.nouvelEcran()
	}
	if j.son != nil {
		j.son.suivre(j.vue.rendu, j.image)
	}
	if version != j.dessine || j.ihm != j.ihmDessin {
		j.redessiner()
		j.dessine, j.ihmDessin = version, j.ihm
	}
	if !j.vue.rendu.Cathodique {
		j.composer(ecranEbiten)
		return
	}
	j.tampon.Clear()
	j.composer(j.tampon)
	filtrer(ecranEbiten, j.tampon, j.crt)
}

// nouvelEcran : un nouveau lot d'animations commence, et la lumière suit l'écran.
func (j *jeuEbiten) nouvelEcran() {
	if inv := j.vue.inventaire; inv != nil && j.son != nil {
		j.son.entendre(inv.Lot, inv.Animations, inv.Poupee, j.vue.rendu.VolumeBruitages)
	}
	pn := j.vue.panneau
	if pn == nil {
		return
	}
	if j.son != nil {
		j.son.entendre(pn.Lot, pn.Animations, pn.Poupee, j.vue.rendu.VolumeBruitages)
	}
	j.lumiere.remplir(eclairer(pn))
	j.v3d.suivre(&j.vue, j.image)
	if pn.Lot != j.scene.lot {
		pp := pn.Poupee
		j.scene = scene{lot: pn.Lot, debut: j.image, anims: pn.Animations, niveau: j.vue.rendu.Animations,
			poupee: &pp}
	}
}

// composer dessine une image complète sur dst.
func (j *jeuEbiten) composer(dst *ebiten.Image) {
	var c calques
	if j.vue.panneau != nil && !j.scene.finie(j.image) {
		c = j.scene.calques(j.image)
	}
	if acc := j.vue.accueil; acc != nil { // un menu du Remaster, sur le couloir ou la partie
		if acc.SurPartie && j.v3d.active {
			j.r.dessiner(dst, j.v3d.dessiner(dst, j.image, point{}, nil, j.vue.rendu.Animations))
			j.r.dessiner(dst, []ordre{{genre: ordreRect, l: largeurCanevas, h: hauteurCanevas, teinte: teinteNoir,
				voile: 1 - voilePause}})
		} else {
			j.fond.dessiner(dst, j.v3d.rendeur, j.image)
		}
		dst.DrawImage(j.couche, nil)
		j.fond.dessinerLogo(dst, acc)
		return
	}
	if j.vue.texteSeul() && j.v3d.rendeur != nil { // écrans de texte : sur le couloir, dans une carte
		j.fond.dessiner(dst, j.v3d.rendeur, j.image)
		j.r.dessiner(dst, carteTexte())
	}
	enVue3D := j.vue.panneau != nil && j.vue.panneau.Vue3D != nil
	if !enVue3D { // en première personne, la vue couvre tout : ni texte, ni panneau
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(c.decalage.x), float64(c.decalage.y))
		dst.DrawImage(j.canevas, op)
	}
	if pn := j.vue.panneau; enVue3D {
		var sc *scene
		if !j.scene.finie(j.image) {
			sc = &j.scene
		}
		j.r.dessiner(dst, j.v3d.dessiner(dst, j.image, c.decalage, sc, j.vue.rendu.Animations))
		j.r.dessiner(dst, ordresHUD(&j.vue))
		j.v3d.mini.dessiner(dst, j.r, &j.vue, &j.v3d.scene)
	} else if pn != nil {
		j.r.dessiner(dst, decaler(c.masques, c.decalage))
		j.r.dessiner(dst, decaler(c.sprites, c.decalage))
		j.lumiere.dessiner(dst, c.decalage, flamme(j.image, j.vue.rendu.Animations == ecrans.AnimationsCompletes))
		j.r.dessiner(dst, decaler(c.effets, c.decalage))
	}
	if j.vue.panneau != nil {
		y0, h := (premiereLigneCarte-1)*cote, lignesCarte*cote // la carte
		hr := hautPanneau
		if enVue3D { // la vue couvre tout le canevas
			y0, h, hr = 0, hauteurCanevas, hauteurCanevas
		}
		if c.noir > 0 {
			j.r.dessiner(dst, []ordre{{genre: ordreRect, x: 0, y: y0,
				l: largeurCanevas, h: h, teinte: teinteNoir, voile: float32(1 - c.noir)}})
		}
		if c.rougeur > 0 {
			o := &ebiten.DrawImageOptions{}
			b := j.rougeur.Bounds()
			o.GeoM.Scale(float64(largeurCanevas)/float64(b.Dx()), float64(hr)/float64(b.Dy()))
			o.ColorScale.ScaleAlpha(float32(c.rougeur))
			o.Filter = ebiten.FilterLinear
			dst.DrawImage(j.rougeur, o)
		}
	}
	if enVue3D { // ni panneau, ni curseur, ni bulles : l'interface est celle de hud.go
		return
	}
	dst.DrawImage(j.couche, nil)
	if j.dessine != 0 && j.image/periodeCurseur%2 == 0 {
		j.r.dessiner(dst, []ordre{j.curseur})
	}
	j.survol(dst)
}

// decaler : les ordres déplacés du tremblement de l'écran.
func decaler(ordres []ordre, d point) []ordre {
	if d == (point{}) {
		return ordres
	}
	out := make([]ordre, len(ordres))
	for i, o := range ordres {
		o.x, o.y = o.x+d.x, o.y+d.y
		out[i] = o
	}
	return out
}

// redessiner recalcule le canevas : l'écran 80 × 25, puis le panneau s'il y en a un.
func (j *jeuEbiten) redessiner() {
	j.canevas.Clear()
	j.couche.Clear()
	if acc := j.vue.accueil; acc != nil {
		pa := planAccueil(acc)
		j.r.dessiner(j.couche, pa.ordres)
		j.curseur, j.zones = ordre{}, pa.zones
		return
	}
	if inv := j.vue.inventaire; inv != nil {
		pi := planifierInventaire(inv, j.ihm)
		j.r.dessiner(j.canevas, pi.ordres)
		j.curseur, j.zones = ordre{}, pi.zones
		return
	}
	p := planifier(&j.vue)
	j.r.dessiner(j.canevas, p.ordres)
	j.curseur, j.zones = p.curseur, nil
	if pn := j.vue.panneau; pn != nil && pn.Carte != nil { // carte du niveau : la légende remplace le panneau
		j.r.dessiner(j.couche, ordresCarte(pn.Carte, pn.Poupee))
		j.curseur = ordre{}
		return
	}
	if j.vue.panneau != nil && j.vue.panneau.Vue3D == nil {
		pp := planifierPanneau(j.vue.panneau, j.ihm)
		j.r.dessiner(j.couche, pp.ordres)
		j.zones = pp.zones
	}
}

// survol : la zone cliquable sous la souris est éclairée, et la bulle montre ce qu'elle
// désigne.
func (j *jeuEbiten) survol(dst *ebiten.Image) {
	x, y := ebiten.CursorPosition()
	if z, ok := zoneEn(j.zones, x, y, zoneObjet, zoneMenu); ok {
		j.r.dessiner(dst, []ordre{{genre: ordreRect, x: z.x, y: z.y, l: z.l, h: z.h, teinte: teinteSurvol}})
	}
	if g := j.glisse; g.actif && abs(x-g.x0)+abs(y-g.y0) >= seuilGlisse {
		j.r.dessiner(dst, []ordre{{genre: ordreTuile, x: x - tailleIcone/2, y: y - tailleIcone/2,
			l: tailleIcone, h: tailleIcone, image: g.image}})
		return
	}
	j.r.dessiner(dst, planBulle(bulle(&j.vue, j.zones, x, y), x, y))
}

// Layout : le canevas a une taille fixe ; Ebitengine le met à l'échelle de la fenêtre.
func (j *jeuEbiten) Layout(int, int) (int, int) { return largeurCanevas, hauteurCanevas }
