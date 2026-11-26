package fenetre

import (
	"github.com/Lelio88/moria/internal/ecrans"
)

// Écran d'inventaire de la fenêtre (ecrans.Inventaire) : à gauche la fiche du personnage
// (sa poupée en grand et ses emplacements d'équipement), au centre le sac en grille et la
// zone « abandonner au sol », à droite le détail de l'objet choisi (grande icône, nom entier,
// actions avec leurs touches), en haut la barre d'état, en bas le dernier message et l'aide.
// On y choisit au clavier (les écrans tiennent le choix) ou à la souris, et l'on y glisse les
// objets : la fenêtre ne fait que traduire le geste en touche (ClicObjet, ClicMenu,
// Glisser), les écrans décident. Fonctions pures, comme plan.go.

// Géométrie de l'écran d'inventaire, en pixels du canevas.
const (
	yCartesI      = 128 // haut des trois colonnes
	hCartesI      = 1104
	xFiche        = 96
	lFiche        = 720
	taillePoupee  = 448 // 14 fois la pièce de 32
	xPoupee       = xFiche + (lFiche-taillePoupee)/2
	yPoupee       = yCartesI + 40
	yEmplacements = yPoupee + taillePoupee + 40
	hEmplacement  = 64
	tailleIcone   = 56
	carsLibelleI  = 11
	carsObjetI    = 28
	xSacI         = 880
	ySacI         = yPoupee
	coteCaseMax   = 144 // une case du sac, réduite si le sac a beaucoup de rangées
	colonnesSac   = ecrans.ColonnesSacInventaire
	lignesSacMin  = 4
	iconeSac      = 80
	hSol          = 96
	xDetail       = 1808
	lDetail       = 640
	iconeDetail   = 192
	carsDetail    = 36
	hAction       = 52
	yMessageI     = 1264
	yAideI        = 1328
	carsMessageI  = 150
	seuilGlisse   = 8 // pixels parcourus avant qu'un clic devienne un glissé
	traitChoix    = 5 // cadre de l'objet choisi
)

// zoneCible : une zone où l'on lâche un objet (ecrans.Cible* dans rang).
const zoneCible genreZone = zoneBulle + 1

// planifierInventaire met l'écran d'inventaire en page.
func planifierInventaire(inv *ecrans.Inventaire, e ihm) planPanneau {
	var p planPanneau
	t := inv.Titres
	p.texte((largeurCanevas-len([]rune(t.Titre))*largeurTexte)/2, 32, t.Titre, teinteCarteBord)
	if inv.Etat != "" {
		p.texte((largeurCanevas-len([]rune(inv.Etat))*largeurTexte)/2, 76, inv.Etat, teinteGris)
	}
	carte(&p, xFiche, yCartesI, lFiche, hCartesI)
	// Le personnage : on y lâche ce qu'on équipe ou ce qu'on utilise.
	p.ordres = append(p.ordres, ordresPoupee(inv.Poupee, xPoupee, yPoupee, taillePoupee)...)
	p.zones = append(p.zones, zone{x: xPoupee, y: yPoupee, l: taillePoupee, h: taillePoupee,
		genre: zoneCible, rang: ecrans.CibleCorps})
	emplacements(&p, inv)
	bas := grilleSac(&p, inv)
	zoneSol(&p, t.Sol, bas+24)
	detail(&p, inv)
	p.texte(xFiche, yMessageI, tronquer(inv.Message, carsMessageI), teinteBlanc)
	p.texte(xFiche, yAideI, tronquer(t.Aide, carsMessageI), teinteGris)
	if inv.Menu != nil {
		menuEn(&p, inv.Menu, e.ancre)
	}
	return p
}

// carte : un panneau sombre au liseré doré.
func carte(p *planPanneau, x, y, l, h int) {
	p.rect(x-3, y-3, l+6, h+6, teinteCarteBord)
	p.rect(x, y, l, h, teinteFond)
}

// coteSac : le côté d'une case pour n objets : toutes les rangées et la zone du sol
// tiennent au-dessus du message.
func coteSac(n int) int {
	lignes := max((n+colonnesSac-1)/colonnesSac, lignesSacMin)
	place := yMessageI - 2*24 - hSol - ySacI
	return min(coteCaseMax, place/lignes)
}

// zoneSol : la zone « abandonner au sol », sous le sac.
func zoneSol(p *planPanneau, libelle string, y int) {
	l := colonnesSac * coteCaseMax
	p.rect(xSacI, y, l, hSol, teinteCadre)
	p.rect(xSacI+epaisseurTrait, y+epaisseurTrait, l-2*epaisseurTrait, hSol-2*epaisseurTrait, teinteFond)
	lt := len([]rune(libelle)) * largeurTexte
	p.texte(xSacI+(l-lt)/2, y+(hSol-cote)/2, libelle, teinteGris)
	p.zones = append(p.zones, zone{x: xSacI, y: y, l: l, h: hSol, genre: zoneCible, rang: ecrans.CibleSol})
}

// emplacements : arme, armure, heaume, gantelets, cape, doigts, sous la poupée ; on y lâche
// aussi ce qu'on équipe.
func emplacements(p *planPanneau, inv *ecrans.Inventaire) {
	x := xFiche + 24
	for i, l := range inv.Equipement {
		y := yEmplacements + i*hEmplacement
		p.rect(x, y, tailleIcone, tailleIcone, teinteCarteVu)
		if l.Lettre != 0 {
			p.ordres = append(p.ordres, iconeObjet(l.Categorie, x, y, tailleIcone))
		}
		xt := x + tailleIcone + largeurTexte
		yt := y + (tailleIcone-cote)/2
		p.texte(xt, yt, tronquer(l.Emplacement, carsLibelleI-1), teinteGris)
		p.texte(xt+carsLibelleI*largeurTexte, yt, tronquer(l.Texte, carsObjetI), teinteBlanc)
		largeur := lFiche - 48
		p.zones = append(p.zones, zone{x: x, y: y, l: largeur, h: tailleIcone, genre: zoneCible,
			rang: ecrans.CibleCorps})
		if l.Lettre != 0 {
			p.zones = append(p.zones, zone{x: x, y: y, l: largeur, h: tailleIcone, genre: zoneObjet,
				lettre: l.Lettre, bulle: l.Texte, image: imageObjet(l.Categorie)})
		}
	}
}

// grilleSac : le sac en cases, lettre et icône ; l'objet choisi a un cadre doré épais, les
// objets portés un cadre jaune. Rend le bas de la grille.
func grilleSac(p *planPanneau, inv *ecrans.Inventaire) int {
	p.texte(xSacI, ySacI-cote-8, inv.Titres.Sac, teinteCarteBord)
	lignes := max((len(inv.Sac)+colonnesSac-1)/colonnesSac, lignesSacMin)
	coteCase := coteSac(len(inv.Sac))
	icone := min(iconeSac, coteCase-40)
	p.zones = append(p.zones, zone{x: xSacI, y: ySacI, l: colonnesSac * coteCase, h: lignes * coteCase,
		genre: zoneCible, rang: ecrans.CibleSac})
	for i := range lignes * colonnesSac {
		x, y := xSacI+(i%colonnesSac)*coteCase, ySacI+(i/colonnesSac)*coteCase
		if i >= len(inv.Sac) {
			p.rect(x+6, y+6, coteCase-12, coteCase-12, teinteCarteVu)
			continue
		}
		o := inv.Sac[i]
		cadre, trait := teinteCadre, epaisseurTrait
		switch {
		case i == inv.Choix:
			cadre, trait = teinteCarteBord, traitChoix
		case o.Porte:
			cadre = teinteJaune
		}
		fond := teinteFond
		if i == inv.Choix {
			fond = teinteCarteSol
		}
		p.rect(x+6, y+6, coteCase-12, coteCase-12, cadre)
		p.rect(x+6+trait, y+6+trait, coteCase-12-2*trait, coteCase-12-2*trait, fond)
		p.ordres = append(p.ordres, iconeObjet(o.Categorie, x+(coteCase-icone)/2, y+(coteCase-icone)/2+6, icone))
		p.texte(x+16, y+12, string(o.Lettre), teinteGris)
		p.zones = append(p.zones, zone{x: x, y: y, l: coteCase, h: coteCase, genre: zoneObjet, lettre: o.Lettre,
			bulle: o.Texte, image: imageObjet(o.Categorie)})
	}
	return ySacI + lignes*coteCase
}

// detail : l'objet choisi, en grand, son nom entier et ses actions (un clic en joue une).
func detail(p *planPanneau, inv *ecrans.Inventaire) {
	carte(p, xDetail, yCartesI, lDetail, hCartesI)
	if inv.Choix < 0 || inv.Choix >= len(inv.Sac) {
		return
	}
	o := inv.Sac[inv.Choix]
	xi := xDetail + (lDetail-iconeDetail)/2
	p.rect(xi-8, yPoupee-8, iconeDetail+16, iconeDetail+16, teinteCarteVu)
	p.ordres = append(p.ordres, iconeObjet(o.Categorie, xi, yPoupee, iconeDetail))
	y := yPoupee + iconeDetail + 40
	for _, l := range envelopper(o.Texte, carsDetail) {
		p.texte(xDetail+32, y, l, teinteBlanc)
		y += cote + 4
	}
	y += cote
	for i, a := range inv.Actions {
		t := teinteGris
		if i == 0 {
			p.rect(xDetail+16, y-8, lDetail-32, hAction-4, teinteCarteSol)
			t = teinteCarteBord
		}
		p.texte(xDetail+32, y, a, t)
		p.zones = append(p.zones, zone{x: xDetail + 16, y: y - 8, l: lDetail - 32, h: hAction - 4, genre: zoneMenu,
			rang: i})
		y += hAction
	}
}

func imageObjet(categorie int) string {
	nom, _ := nomImage(ecrans.Tuile{Genre: ecrans.TuileObjet, Code: categorie})
	return nom
}

func iconeObjet(categorie, x, y, taille int) ordre {
	return ordre{genre: ordreTuile, x: x, y: y, l: taille, h: taille, image: imageObjet(categorie)}
}

// lacher : la touche d'un objet lâché en (x, y), parti de (x0, y0) : un clic s'il n'a
// presque pas bougé, un glissé vers la cible sous la souris, ou rien hors de toute cible.
func lacher(zones []zone, lettre rune, x0, y0, x, y int) (ecrans.Touche, bool) {
	if abs(x-x0)+abs(y-y0) < seuilGlisse {
		return ecrans.Touche{Speciale: ecrans.ClicObjet, Car: lettre}, true
	}
	if z, ok := zoneEn(zones, x, y, zoneCible); ok {
		return ecrans.Touche{Speciale: ecrans.Glisser, Car: lettre, Rang: z.rang}, true
	}
	return ecrans.Touche{}, false
}
