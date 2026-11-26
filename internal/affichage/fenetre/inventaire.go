package fenetre

import (
	"github.com/Lelio88/moria/internal/ecrans"
)

// Écran d'inventaire de la fenêtre (ecrans.Inventaire) : le personnage en grand à gauche,
// ses emplacements d'équipement au centre, le sac en grille à droite, et la zone
// « abandonner au sol ». On y glisse les objets : la fenêtre ne fait que traduire le geste
// en touche Glisser (objet, cible), les écrans décident. Fonctions pures, comme plan.go.

// Géométrie de l'écran d'inventaire, en pixels du canevas.
const (
	xPoupee       = 160
	yPoupee       = 150
	taillePoupee  = 448 // 14 fois la pièce de 32
	xEmplacements = 700
	yEmplacements = 150
	hEmplacement  = 72
	tailleIcone   = 64
	carsLibelleI  = 12
	carsObjetI    = 30 // la désignation s'arrête avant la grille du sac (bulle : en entier)
	xSacI         = 1460
	ySacI         = 150
	coteCase      = 128
	colonnesSac   = 8
	lignesSacMin  = 4
	ySol          = 700
	hSol          = 120
	yMessageI     = 1180
	yAideI        = 1260
	carsMessageI  = 140
	seuilGlisse   = 8 // pixels parcourus avant qu'un clic devienne un glissé
)

// zoneCible : une zone où l'on lâche un objet (ecrans.Cible* dans rang).
const zoneCible genreZone = zoneBulle + 1

// planifierInventaire met l'écran d'inventaire en page.
func planifierInventaire(inv *ecrans.Inventaire, e ihm) planPanneau {
	var p planPanneau
	t := inv.Titres
	p.texte((largeurCanevas-len([]rune(t.Titre))*largeurTexte)/2, 40, t.Titre, teinteBlanc)
	// Le personnage : on y lâche ce qu'on équipe ou ce qu'on utilise.
	p.rect(xPoupee-epaisseurTrait, yPoupee-epaisseurTrait, taillePoupee+2*epaisseurTrait,
		taillePoupee+2*epaisseurTrait, teinteCadre)
	p.rect(xPoupee, yPoupee, taillePoupee, taillePoupee, teinteFond)
	p.ordres = append(p.ordres, ordresPoupee(inv.Poupee, xPoupee, yPoupee, taillePoupee)...)
	p.zones = append(p.zones, zone{x: xPoupee, y: yPoupee, l: taillePoupee, h: taillePoupee,
		genre: zoneCible, rang: ecrans.CibleCorps})
	zoneSol(&p, t.Sol)
	emplacements(&p, inv)
	grilleSac(&p, inv)
	p.texte(xPoupee, yMessageI, tronquer(inv.Message, carsMessageI), teinteBlanc)
	p.texte(xPoupee, yAideI, tronquer(t.Aide, carsMessageI), teinteGris)
	if inv.Menu != nil {
		menuEn(&p, inv.Menu, e.ancre)
	}
	return p
}

// zoneSol : la zone « abandonner au sol », sous le personnage.
func zoneSol(p *planPanneau, libelle string) {
	p.rect(xPoupee-epaisseurTrait, ySol-epaisseurTrait, taillePoupee+2*epaisseurTrait, hSol+2*epaisseurTrait,
		teinteCadre)
	p.rect(xPoupee, ySol, taillePoupee, hSol, teinteFond)
	l := len([]rune(libelle)) * largeurTexte
	p.texte(xPoupee+(taillePoupee-l)/2, ySol+(hSol-cote)/2, libelle, teinteGris)
	p.zones = append(p.zones, zone{x: xPoupee, y: ySol, l: taillePoupee, h: hSol, genre: zoneCible,
		rang: ecrans.CibleSol})
}

// emplacements : arme, armure, heaume, gantelets, cape, doigts ; on y lâche aussi ce qu'on
// équipe.
func emplacements(p *planPanneau, inv *ecrans.Inventaire) {
	p.texte(xEmplacements, yEmplacements-2*cote+cote/2, inv.Titres.Equipement, teinteGris)
	for i, l := range inv.Equipement {
		y := yEmplacements + i*hEmplacement
		p.rect(xEmplacements, y, tailleIcone, tailleIcone, teinteFond)
		if l.Lettre != 0 {
			p.ordres = append(p.ordres, iconeObjet(l.Categorie, xEmplacements, y, tailleIcone))
		}
		xt := xEmplacements + tailleIcone + largeurTexte
		yt := y + (tailleIcone-cote)/2
		p.texte(xt, yt, tronquer(l.Emplacement, carsLibelleI-1), teinteGris)
		p.texte(xt+carsLibelleI*largeurTexte, yt, tronquer(l.Texte, carsObjetI), teinteBlanc)
		largeur := tailleIcone + (carsLibelleI+carsObjetI+1)*largeurTexte
		p.zones = append(p.zones, zone{x: xEmplacements, y: y, l: largeur, h: tailleIcone, genre: zoneCible,
			rang: ecrans.CibleCorps})
		if l.Lettre != 0 {
			p.zones = append(p.zones, zone{x: xEmplacements, y: y, l: largeur, h: tailleIcone, genre: zoneObjet,
				lettre: l.Lettre, bulle: l.Texte, image: imageObjet(l.Categorie)})
		}
	}
}

// grilleSac : le sac en cases, lettre et icône ; les objets portés ont un cadre jaune.
func grilleSac(p *planPanneau, inv *ecrans.Inventaire) {
	p.texte(xSacI, ySacI-2*cote+cote/2, inv.Titres.Sac, teinteGris)
	lignes := max((len(inv.Sac)+colonnesSac-1)/colonnesSac, lignesSacMin)
	p.zones = append(p.zones, zone{x: xSacI, y: ySacI, l: colonnesSac * coteCase, h: lignes * coteCase,
		genre: zoneCible, rang: ecrans.CibleSac})
	for i, o := range inv.Sac {
		x, y := xSacI+(i%colonnesSac)*coteCase, ySacI+(i/colonnesSac)*coteCase
		cadre := teinteCadre
		if o.Porte {
			cadre = teinteJaune
		}
		p.rect(x+4, y+4, coteCase-8, coteCase-8, cadre)
		p.rect(x+4+epaisseurTrait, y+4+epaisseurTrait, coteCase-8-2*epaisseurTrait, coteCase-8-2*epaisseurTrait,
			teinteFond)
		p.ordres = append(p.ordres, iconeObjet(o.Categorie, x+(coteCase-tailleIcone)/2, y+(coteCase-tailleIcone)/2,
			tailleIcone))
		p.texte(x+12, y+8, string(o.Lettre), teinteGris)
		p.zones = append(p.zones, zone{x: x, y: y, l: coteCase, h: coteCase, genre: zoneObjet, lettre: o.Lettre,
			bulle: o.Texte, image: imageObjet(o.Categorie)})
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
