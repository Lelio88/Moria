package jeu

import "github.com/Lelio88/moria/internal/langue"

// Noms des listes de noms de MORIA4.DON, par catégorie.
var listesDeNoms = [nbCategories]string{
	CatPotion: "potion", CatParchemin: "parchemin", CatAnneau: "anneau",
	CatBaguette: "baguette", CatArmure: "armure", CatArme: "arme", CatAmulette: "amulette",
}

// Messages de la désignation (0x557C, regles/06 §1).
const (
	msgRation        = 403
	msgAlimentaire   = 404
	msgEnService     = 405
	msgPotion        = 406
	msgParchemin     = 407
	msgRenomme       = 408
	msgIntitule      = 409
	msgUnAnneau      = 410
	msgRenommeAnneau = 411
	msgUneBaguette   = 412
	msgRenommeeBag   = 413
	msgUnSilmaril    = 414
	msgGantelets     = 424
)

// designer reproduit 0x557C (avec pluriel ; montrer = faux) : toujours une espace en tête,
// puis la désignation selon ce que le joueur sait de l'objet.
func (p *Partie) designer(o *Objet) { p.designerAvec(o, true) }

// designerSansEtat désigne o sans son état d'usure (les messages d'usure le disent déjà).
func (p *Partie) designerSansEtat(o *Objet) {
	p.sansEtat = true
	p.designer(o)
	p.sansEtat = false
}

func (p *Partie) designerAvec(o *Objet, pluriel bool) {
	d := designation{p: p, o: o, pluriel: pluriel && o.Quantite > 1}
	p.texte("espace")
	switch o.Categorie {
	case CatNourriture:
		d.quantiteOu("objet.une")
		p.msg(msgRation)
		d.s()
		p.msg(msgAlimentaire)
		d.sAccord()
	case CatArmure, CatArme:
		d.equipable()
	case CatPotion, CatParchemin:
		d.potionOuParchemin()
	case CatAnneau:
		d.anneau()
	case CatBaguette:
		d.baguette()
	case CatAmulette:
		d.amulette()
	case CatOr:
		p.nombre(o.Valeur)
		p.msg(msgPiecesDOr)
	}
}

const msgPiecesDOr = 415

type designation struct {
	p       *Partie
	o       *Objet
	pluriel bool
}

// s reproduit la sous-procédure 0x5527 : le « s » du pluriel (toujours pour une arme en pile).
func (d designation) s() { d.marquePluriel("objet.s") }

// sAccord est le même « s » posé après un adjectif : le français l'accorde, l'anglais non
// (objet.s_accord vide). Seule la clé diffère de s.
func (d designation) sAccord() { d.marquePluriel("objet.s_accord") }

func (d designation) marquePluriel(cle langue.Cle) {
	if d.pluriel || (d.o.Categorie == CatArme && d.o.Quantite > 1) {
		d.p.texte(cle)
	}
}

// apparence écrit l'apparence d'un objet non identifié (couleur, matière, bois) entre
// objet.apparence_ouvre et objet.apparence_ferme : rien en français (« une potion rouge »),
// des parenthèses en anglais (« a potion (red) »), l'adjectif ne pouvant y précéder le nom.
func (d designation) apparence(k langue.Cle, accord bool) {
	d.p.texte("objet.apparence_ouvre")
	d.p.texte(k)
	if accord {
		d.sAccord()
	}
	d.p.texte("objet.apparence_ferme")
}

func (d designation) quantiteOu(article langue.Cle) {
	if d.pluriel {
		d.p.nombre(d.o.Quantite)
	} else {
		d.p.texte(article)
	}
}

func (d designation) vraiNom() langue.Cle {
	return langue.Nom(listesDeNoms[d.o.Categorie], d.o.Type)
}

func (d designation) plus() {
	if d.o.Valeur >= 0 {
		d.p.texte("objet.plus")
		d.p.nombre(d.o.Valeur)
		return
	}
	d.p.texte("objet.espace_moins")
	d.p.nombre(-d.o.Valeur)
}

// etat : « [73 %] » pour un objet entamé, « [hors d'usage] » pour un objet brisé (usure.go).
func (d designation) etat() {
	pc, suivi := d.p.Etat(d.o)
	switch {
	case !suivi || pc == 100 || d.p.sansEtat:
	case pc == 0:
		d.p.texte("objet.hors_usage")
	default:
		d.p.texte("objet.etat")
		d.p.nombre(pc)
		d.p.texte("objet.etat_fin")
	}
}

func (d designation) equipable() {
	o, p := d.o, d.p
	if o.Categorie == CatArmure && o.Type >= ArmureGantDex && o.Type <= ArmureGantForce {
		if o.Connu {
			p.texte(d.vraiNom())
		} else {
			p.msg(msgGantelets)
		}
	} else {
		if o.EstFleche() {
			p.nombre(o.Quantite)
		}
		p.texte(d.vraiNom())
		if o.Quantite > 1 {
			d.s()
		}
		if o.Connu {
			d.plus()
		}
	}
	d.etat()
	if p.equipe(o) {
		p.msg(msgEnService)
	}
}

func (d designation) potionOuParchemin() {
	o, p := d.o, d.p
	potion := o.Categorie == CatPotion
	if potion {
		d.quantiteOu("objet.une")
		p.msg(msgPotion)
	} else {
		d.quantiteOu("objet.un")
		p.msg(msgParchemin)
	}
	d.s()
	nomDonne := p.ident.renomme[o.Categorie][o.Type]
	switch {
	case p.ident.identifie[o.Categorie][o.Type]:
		p.texte("espace")
		p.texte(d.vraiNom())
		// Correction de regles/06 O1 : l'accord des parchemins visait 3 et 9 au lieu
		// des adjectifs « topographique » (4) et « vierge » (16).
		if (potion && o.Type >= 6 && o.Type <= 13) || (!potion && (o.Type == 4 || o.Type == 16)) {
			d.sAccord()
		}
		if potion {
			d.couleur(false)
		}
	case nomDonne != "":
		p.msg(msgRenomme)
		if potion {
			p.texte("objet.e")
		}
		d.sAccord()
		p.texte("espace")
		p.brut(nomDonne)
		if potion {
			d.couleur(true)
		}
	case !potion:
		p.msg(msgIntitule)
		d.sAccord()
		p.texte("espace")
		p.ecritures = append(p.ecritures, Ecriture{Type: EcrTitre, Nombre: o.Type})
	default:
		p.texte("espace")
		d.apparence(langue.Nom("couleur", p.ident.couleur[o.Type]), true)
	}
}

// couleur écrit « (rouge) » ; avecPluriel : la couleur s'accorde (potion renommée).
func (d designation) couleur(avecPluriel bool) {
	d.p.texte("objet.parenthese")
	d.p.texte(langue.Nom("couleur", d.p.ident.couleur[d.o.Type]))
	if avecPluriel {
		d.sAccord()
	}
	d.p.texte("objet.parenthese_seule")
}

func (d designation) entreParentheses(k langue.Cle) {
	d.p.texte("objet.parenthese")
	d.p.texte(k)
	d.p.texte("objet.parenthese_seule")
}

func (d designation) anneau() {
	o, p := d.o, d.p
	p.msg(msgUnAnneau)
	p.texte("espace")
	matiere := langue.Nom("matiere", p.ident.matiere[o.Type])
	switch {
	case p.ident.identifie[CatAnneau][o.Type]:
		p.texte(d.vraiNom())
		if (o.Type == anneauDegats || o.Type == anneauProtection || o.Type == anneauRegeneration) && o.Connu {
			d.plus()
		}
		d.entreParentheses(matiere)
	case p.ident.renomme[CatAnneau][o.Type] != "":
		p.msg(msgRenommeAnneau)
		p.texte("espace")
		p.brut(p.ident.renomme[CatAnneau][o.Type])
		d.entreParentheses(matiere)
	default:
		d.apparence(matiere, false)
	}
	for k := 1; k <= p.Joueur.Doigts; k++ {
		if p.equipement.Anneaux[k] == o {
			p.texte("objet.parenthese")
			p.nombre(k)
			p.texte("objet.parenthese_seule")
		}
	}
}

func (d designation) baguette() {
	o, p := d.o, d.p
	p.msg(msgUneBaguette)
	p.texte("espace")
	bois := langue.Nom("bois", p.ident.bois[o.Type])
	switch {
	case p.ident.identifie[CatBaguette][o.Type]:
		p.texte(d.vraiNom())
		if o.Connu {
			p.texte("objet.parenthese")
			p.nombre(abs(o.Valeur))
			p.texte("objet.charges")
		}
		d.entreParentheses(bois)
	case p.ident.renomme[CatBaguette][o.Type] != "":
		p.msg(msgRenommeeBag)
		p.texte("espace")
		p.brut(p.ident.renomme[CatBaguette][o.Type])
		d.entreParentheses(bois)
	default:
		d.apparence(bois, false)
	}
}

func (d designation) amulette() {
	o, p := d.o, d.p
	if o.Type == AmuletteSilmaril {
		p.msg(msgUnSilmaril)
		return
	}
	p.texte(langue.Nom("gemme", o.Lot))
	if o.Connu {
		p.texte(d.vraiNom())
	}
	if !o.Malefice {
		p.texte("objet.prix_ouvre")
		p.nombre(o.Prix)
		p.texte("objet.prix_ferme")
	}
}

// Designation renvoie les écritures qui désignent o (inventaire, listes de l'affichage).
func (p *Partie) Designation(o *Objet) []Ecriture {
	avant := p.ecritures
	p.ecritures = nil
	p.designer(o)
	d := p.ecritures
	p.ecritures = avant
	return d
}
