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
//     fenêtre sans la déformer ; elle n'est recalculée que quand l'écran change.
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

	"github.com/hajimehoshi/ebiten/v2"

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

// Lancer ouvre la fenêtre et y exécute les écrans (executer) jusqu'à leur fin. Il rend
// l'erreur des écrans, ou celle d'Ebitengine si la fenêtre n'a pas pu s'ouvrir.
func Lancer(titre string, executer func(ecrans.Console) error) error {
	r, err := chargerRessources()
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
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowClosingHandled(true)
	ebiten.SetWindowSize(tailleInitiale())
	errJeu := ebiten.RunGame(&jeuEbiten{f: f, r: r})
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
	for _, t := range j.clavier.lire() {
		select {
		case j.f.touches <- t:
		default: // file pleine : la touche est perdue, comme un tampon clavier saturé
		}
	}
	return nil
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
	}
	if version != j.dessine {
		p := planifier(&vue)
		j.canevas.Clear()
		j.r.dessiner(j.canevas, p.ordres)
		j.curseur, j.dessine = p.curseur, version
	}
	ecranEbiten.DrawImage(j.canevas, nil)
	if j.dessine != 0 && j.image/periodeCurseur%2 == 0 {
		j.r.dessiner(ecranEbiten, []ordre{j.curseur})
	}
}

// Layout : le canevas a une taille fixe ; Ebitengine le met à l'échelle de la fenêtre.
func (j *jeuEbiten) Layout(int, int) (int, int) { return largeurCanevas, hauteurCanevas }
