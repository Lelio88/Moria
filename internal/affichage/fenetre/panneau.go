package fenetre

import (
	"fmt"
	"strings"

	"github.com/Lelio88/moria/internal/ecrans"
)

// Mise en page du panneau de la partie (ecrans.Panneau), sous la carte : journal à gauche,
// état et équipement au centre, sac à droite. Comme plan.go, ce sont des fonctions pures :
// elles rendent des ordres de dessin et des zones (ce qui est sous la souris), testées sans
// carte graphique.

// Géométrie du panneau, en pixels du canevas.
const (
	lignesPanneau  = 19 // le canevas atteint ainsi les proportions d'un écran 16:9
	hautPanneau    = ecrans.Lignes * cote
	margePanneau   = 8
	lignesContenu  = 17 // lignes de contenu sous le titre de chaque colonne
	xJournal       = 16
	carsJournal    = 54
	xEtat          = 912
	carsEtat       = 44
	xSac           = 1648
	largeurSac     = 864
	carsLibelle    = 11 // largeur du libellé d'un emplacement d'équipement
	largeurJauge   = 400
	hauteurJauge   = 20
	epaisseurTrait = 2
	pasMolette     = 3 // lignes du journal par cran de molette
)

// genreZone : ce que la souris trouve dans une zone.
type genreZone uint8

const (
	zoneObjet   genreZone = iota + 1 // un objet du sac ou de l'équipement (lettre)
	zoneMenu                         // une entrée du menu d'actions (rang)
	zoneJournal                      // le journal (molette)
	zoneBulle                        // un texte tronqué, que la bulle montre en entier
)

// zone : un rectangle du canevas et ce qu'il désigne.
type zone struct {
	x, y, l, h int
	genre      genreZone
	lettre     rune
	rang       int
	bulle      string // texte complet montré au survol, s'il y en a un
	image      string // icône de l'objet, dessinée sous la souris pendant un glissé
}

func (z zone) contient(x, y int) bool {
	return x >= z.x && x < z.x+z.l && y >= z.y && y < z.y+z.h
}

// ihm : l'état propre à la fenêtre qui change le panneau (molette, position du menu).
type ihm struct {
	defilement int   // lignes du journal remontées par la molette
	ancre      point // où le menu d'actions s'ouvre (le dernier clic)
}

type point struct{ x, y int }

// teinte : couleurs du panneau (texte, jauges, fonds).
type teinte uint8

const (
	teinteBlanc teinte = iota
	teinteGris
	teinteJaune
	teinteRouge
	teinteVert
	teinteBleu
	teinteFond   // fond du panneau, du menu et de la bulle
	teinteCadre  // traits de séparation et bord du menu
	teinteSurvol // voile posé sur une zone survolée
	teinteRougeVif
	teinteNoir
	// interface de la vue première personne (hud.go)
	teinteHUD       // fond translucide des messages et de l'état
	teinteCarteMur  // mini-carte et carte : mur
	teinteCarteSol  // sol vu en ce moment
	teinteCarteVu   // sol connu (souvenir)
	teinteCarteBord // cadre doré
	teintePV        // jauge des points de vie
	teintePVFond    // fond de la jauge
	teinteCarteFond // fond de la mini-carte
)

// planPanneau : ordres de dessin et zones du panneau.
type planPanneau struct {
	ordres []ordre
	zones  []zone
}

func (p *planPanneau) texte(x, y int, s string, t teinte) {
	if s == "" {
		return
	}
	p.ordres = append(p.ordres, ordre{genre: ordreTexte, x: x, y: y, l: len([]rune(s)) * largeurTexte,
		h: cote, texte: s, teinte: t})
}

func (p *planPanneau) rect(x, y, l, h int, t teinte) {
	p.ordres = append(p.ordres, ordre{genre: ordreRect, x: x, y: y, l: l, h: h, teinte: t})
}

func (p *planPanneau) icone(x, y, categorie int) {
	if nom, ok := nomImage(ecrans.Tuile{Genre: ecrans.TuileObjet, Code: categorie}); ok {
		p.ordres = append(p.ordres, ordre{genre: ordreTuile, x: x, y: y, l: cote, h: cote, image: nom})
	}
}

// ligneY : ordonnée de la ligne i du panneau (0 : titres).
func ligneY(i int) int { return hautPanneau + margePanneau + i*cote }

// planifierPanneau met le panneau en page.
func planifierPanneau(pn *ecrans.Panneau, e ihm) planPanneau {
	var p planPanneau
	p.rect(0, hautPanneau, largeurCanevas, epaisseurTrait, teinteCadre)
	journal(&p, pn, e.defilement)
	etat(&p, pn)
	sac(&p, pn)
	if pn.Menu != nil {
		menuEn(&p, pn.Menu, e.ancre)
	}
	return p
}

// journal : les dernières lignes, la plus récente en bas, remontées de defilement lignes.
func journal(p *planPanneau, pn *ecrans.Panneau, defilement int) {
	p.texte(xJournal, ligneY(0), pn.Titres.Journal, teinteGris)
	var lignes []string
	for _, m := range pn.Journal {
		lignes = append(lignes, envelopper(m, carsJournal)...)
	}
	fin := len(lignes) - min(max(defilement, 0), max(len(lignes)-lignesContenu, 0))
	debut := max(fin-lignesContenu, 0)
	for i, l := range lignes[debut:fin] {
		t := teinteGris
		if fin == len(lignes) && debut+i >= len(lignes)-dernieres(pn, carsJournal) {
			t = teinteBlanc // le dernier message reste en blanc
		}
		p.texte(xJournal, ligneY(1+i), l, t)
	}
	p.zones = append(p.zones, zone{x: 0, y: ligneY(0), l: xEtat - largeurTexte,
		h: (lignesContenu + 1) * cote, genre: zoneJournal})
}

// dernieres : nombre de lignes qu'occupe le dernier message.
func dernieres(pn *ecrans.Panneau, largeur int) int {
	if len(pn.Journal) == 0 {
		return 0
	}
	return len(envelopper(pn.Journal[len(pn.Journal)-1], largeur))
}

// etat : PV, faim, soif, jauges détaillées, équipement, effets et monstres en vue.
func etat(p *planPanneau, pn *ecrans.Panneau) {
	t := pn.Titres
	jauge(p, 1, t.PV, pn.PV, pn.PVMax, fmt.Sprintf("%d/%d", pn.PV, pn.PVMax))
	x := xEtat
	if pn.Faim {
		p.icone(x, ligneY(2), 1) // jeu.CatNourriture
		p.texte(x+2*largeurTexte, ligneY(2), t.Faim, teinteJaune)
		x += (3 + len([]rune(t.Faim))) * largeurTexte
	}
	if pn.Soif {
		p.icone(x, ligneY(2), 2) // jeu.CatPotion
		p.texte(x+2*largeurTexte, ligneY(2), t.Soif, teinteJaune)
	}
	ligne := 3
	if d := pn.Detail; d != nil {
		jauge(p, 3, t.Nourriture, d.Nourriture, d.NourritureMax, fmt.Sprint(d.Nourriture))
		jauge(p, 4, t.Eau, d.Eau, d.EauMax, fmt.Sprint(d.Eau))
		ligne = 5
	}
	p.texte(xEtat, ligneY(ligne), t.Equipement, teinteGris)
	for i, l := range pn.Equipement {
		y := ligneY(ligne + 1 + i)
		p.texte(xEtat, y, tronquer(l.Emplacement, carsLibelle-1), teinteGris)
		x := xEtat + carsLibelle*largeurTexte
		if l.Lettre != 0 {
			p.icone(x, y, l.Categorie)
		}
		texte := l.Texte
		if l.Lettre != 0 {
			texte = string(l.Lettre) + ") " + l.Texte
		}
		objet(p, x+2*largeurTexte+largeurTexte/2, y, carsEtat-carsLibelle-3, texte, l, teinteBlanc)
	}
	if d := pn.Detail; d != nil {
		suite := ligne + 2 + len(pn.Equipement)
		liste(p, suite, t.Effets, d.Effets, t.Aucun)
		liste(p, suite+1, t.EnVue, d.Monstres, t.Aucun)
	}
}

// liste : « Effets : confus, invisible » sur une ligne, tronquée, la bulle en entier.
func liste(p *planPanneau, ligne int, titre string, noms []string, aucun string) {
	if ligne > lignesContenu {
		return
	}
	s := titre + aucun
	if len(noms) > 0 {
		s = titre + strings.Join(noms, ", ")
	}
	court := tronquer(s, carsEtat)
	p.texte(xEtat, ligneY(ligne), court, teinteGris)
	if court != s {
		p.zones = append(p.zones, zone{x: xEtat, y: ligneY(ligne), l: carsEtat * largeurTexte, h: cote,
			genre: zoneBulle, bulle: s})
	}
}

// jauge : libellé, barre et valeur sur la ligne i de la colonne d'état.
func jauge(p *planPanneau, i int, libelle string, v, max int, valeur string) {
	y := ligneY(i)
	p.texte(xEtat, y, libelle, teinteGris)
	x := xEtat + carsLibelle*largeurTexte
	yb := y + (cote-hauteurJauge)/2
	p.rect(x, yb, largeurJauge, hauteurJauge, teinteCadre)
	if max > 0 {
		plein := min(max0(v), max) * largeurJauge / max
		t := teinteVert
		if v*4 < max {
			t = teinteRouge
		}
		p.rect(x, yb, plein, hauteurJauge, t)
	}
	p.texte(x+largeurJauge+largeurTexte, y, valeur, teinteBlanc)
}

func max0(v int) int { return max(v, 0) }

// sac : les objets en colonnes de lignesContenu, lettre, icône et désignation.
func sac(p *planPanneau, pn *ecrans.Panneau) {
	p.texte(xSac, ligneY(0), fmt.Sprintf("%s (%d)", pn.Titres.Sac, len(pn.Sac)), teinteGris)
	colonnes := max((len(pn.Sac)+lignesContenu-1)/lignesContenu, 1)
	l := largeurSac / colonnes
	for i, o := range pn.Sac {
		x, y := xSac+(i/lignesContenu)*l, ligneY(1+i%lignesContenu)
		p.texte(x, y, string(o.Lettre), teinteGris)
		p.icone(x+largeurTexte+largeurTexte/2, y, o.Categorie)
		t := teinteBlanc
		if o.Porte {
			t = teinteJaune
		}
		objet(p, x+4*largeurTexte, y, l/largeurTexte-5, o.Texte, o, t)
	}
}

// objet : le texte d'un objet, tronqué, et sa zone (clic, bulle) quand il y a un objet.
func objet(p *planPanneau, x, y, cars int, texte string, l ecrans.LigneObjet, t teinte) {
	court := tronquer(texte, cars)
	p.texte(x, y, court, t)
	if l.Lettre == 0 {
		return
	}
	bulle := ""
	if court != texte {
		bulle = l.Texte
	}
	p.zones = append(p.zones, zone{x: x - 4*largeurTexte, y: y, l: (cars + 4) * largeurTexte, h: cote,
		genre: zoneObjet, lettre: l.Lettre, bulle: bulle})
}

// menu : la boîte des actions, ouverte au-dessus du dernier clic, gardée dans le canevas.
func menuEn(p *planPanneau, m *ecrans.Menu, a point) {
	larg := 0
	for _, e := range m.Entrees {
		larg = max(larg, len([]rune(e)))
	}
	l, h := (larg+2)*largeurTexte, len(m.Entrees)*cote+2*margePanneau
	x := min(max(a.x, epaisseurTrait), largeurCanevas-l-epaisseurTrait) // cadre compris
	y := min(max(a.y-h, epaisseurTrait), hauteurCanevas-h-epaisseurTrait)
	p.rect(x-epaisseurTrait, y-epaisseurTrait, l+2*epaisseurTrait, h+2*epaisseurTrait, teinteCadre)
	p.rect(x, y, l, h, teinteFond)
	for i, e := range m.Entrees {
		ye := y + margePanneau + i*cote
		p.texte(x+largeurTexte, ye, e, teinteBlanc)
		p.zones = append(p.zones, zone{x: x, y: ye, l: l, h: cote, genre: zoneMenu, rang: i})
	}
}

// envelopper coupe s en lignes d'au plus n caractères, aux espaces quand c'est possible.
func envelopper(s string, n int) []string {
	var out []string
	r := []rune(s)
	for len(r) > n {
		coupe := n
		for i := n; i > n/2; i-- {
			if r[i] == ' ' {
				coupe = i
				break
			}
		}
		out = append(out, strings.TrimRight(string(r[:coupe]), " "))
		r = []rune(strings.TrimLeft(string(r[coupe:]), " "))
	}
	return append(out, string(r))
}

// tronquer garde n caractères au plus, le dernier remplacé par « » » s'il en manque (la
// police VGA n'a pas « … »).
func tronquer(s string, n int) string {
	r := []rune(s)
	if len(r) <= n || n <= 0 {
		return s
	}
	return string(r[:n-1]) + "»"
}

// zoneEn : la zone la plus haute (dernière dessinée) sous (x, y).
func zoneEn(zones []zone, x, y int, genres ...genreZone) (zone, bool) {
	for i := len(zones) - 1; i >= 0; i-- {
		z := zones[i]
		if !z.contient(x, y) {
			continue
		}
		for _, g := range genres {
			if z.genre == g {
				return z, true
			}
		}
	}
	return zone{}, false
}

// clic traduit un clic en touche pour les écrans : menu ouvert, une entrée ou Échap
// (cliquer ailleurs le ferme) ; sinon un objet, ou rien.
func clic(zones []zone, menuOuvert bool, x, y int) (ecrans.Touche, bool) {
	if menuOuvert {
		if z, ok := zoneEn(zones, x, y, zoneMenu); ok {
			return ecrans.Touche{Speciale: ecrans.ClicMenu, Rang: z.rang}, true
		}
		return ecrans.Touche{Speciale: ecrans.Echap}, true
	}
	if z, ok := zoneEn(zones, x, y, zoneObjet); ok {
		return ecrans.Touche{Speciale: ecrans.ClicObjet, Car: z.lettre}, true
	}
	return ecrans.Touche{}, false
}

// bulle : le texte à montrer sous la souris : un texte tronqué du panneau, ou ce que montre
// la case de carte survolée.
func bulle(v *instantane, zones []zone, x, y int) string {
	if v.panneau != nil && v.panneau.Menu != nil || v.inventaire != nil && v.inventaire.Menu != nil {
		return "" // le menu ouvert recouvre tout
	}
	if z, ok := zoneEn(zones, x, y, zoneObjet, zoneBulle); ok {
		return z.bulle
	}
	if v.panneau == nil || v.panneau.Vue3D != nil || y < cote || y >= hautPanneau-cote || x < 0 || x >= largeurCanevas {
		return "" // hors de la carte (lignes 2 à 24), ou carte remplacée par la vue première personne
	}
	k := v.cases[y/cote][x/cote]
	return nomDeTuile(k.Tuile, &v.panneau.Noms)
}

// nomDeTuile : ce qu'une tuile montre au joueur, avec les noms que fournissent les écrans.
func nomDeTuile(t ecrans.Tuile, n *ecrans.NomsCases) string {
	c := t.Code
	switch t.Genre {
	case ecrans.TuileTerrain:
		if c >= 0 && c < len(n.Terrains) {
			return n.Terrains[c]
		}
	case ecrans.TuileObjet:
		if c >= 0 && c < len(n.Objets) {
			return n.Objets[c]
		}
	case ecrans.TuileMonstre:
		if c >= 1 && c < len(n.Monstres) && n.Monstres[c] != "" {
			return n.Monstres[c]
		}
		return n.Monstre
	case ecrans.TuileJoueur:
		return n.Joueur
	}
	return ""
}

// planBulle : la boîte de la bulle près de la souris, gardée dans le canevas.
func planBulle(s string, x, y int) []ordre {
	if s == "" {
		return nil
	}
	l, h := (len([]rune(s))+2)*largeurTexte, cote+margePanneau
	bx := min(max(x+largeurTexte, 0), largeurCanevas-l)
	by := min(max(y+cote, 0), hauteurCanevas-h)
	if by < y+cote { // pas de place dessous : au-dessus de la souris
		by = max(y-h-margePanneau, 0)
	}
	return []ordre{
		{genre: ordreRect, x: bx - epaisseurTrait, y: by - epaisseurTrait, l: l + 2*epaisseurTrait,
			h: h + 2*epaisseurTrait, teinte: teinteCadre},
		{genre: ordreRect, x: bx, y: by, l: l, h: h, teinte: teinteFond},
		{genre: ordreTexte, x: bx + largeurTexte, y: by + margePanneau/2, l: l - 2*largeurTexte, h: cote,
			texte: s, teinte: teinteBlanc},
	}
}
