package jeu

// Usure de l'équipement : règle du remaster (regles/07 §5), désactivable, absente des règles
// Origine 1986. Chaque coup porté use l'arme en main, chaque coup reçu use chaque pièce
// d'armure portée, et la rouille d'origine abîme en plus l'armure qu'elle ronge. Un objet
// usé jusqu'au bout est hors d'usage : il reste dans le sac mais ne sert plus (une arme
// brisée frappe comme le poing, une armure brisée ne protège plus, des gantelets brisés
// n'aident plus), jusqu'à ce qu'un marchand le répare contre de l'or. Avec l'usure, un
// marchand tient aussi boutique aux niveaux 5 et 10.
//
// Choix non évidents :
//   - L'usure ne tire aucun nombre : elle compte les coups. Une partie avec ou sans usure
//     tire les mêmes nombres tant que rien ne casse (seule l'efficacité des objets brisés et
//     la case du marchand des niveaux 5 et 10 changent la suite).
//   - Objet.Usure compte l'usure accumulée (0 : neuf), pas ce qui reste : tout objet créé,
//     où que ce soit, naît neuf sans qu'on y pense, et la durabilité maximale reste une
//     table (durabiliteMax), qu'un enchantement allonge.
//   - Les flèches ne s'usent pas (elles se perdent déjà en touchant).
//
// Invariant : 0 ≤ Usure ≤ durabiliteMax ; sans usure (Origine, ou réglage coupé), Usure
// reste 0 et HorsDUsage est toujours faux.

// Constantes de l'usure.
const (
	usureRouille     = 20 // usure qu'ajoute la rouille à l'armure qu'elle ronge
	seuilAlerteUsure = 20 // en %, l'avertissement « va bientôt lâcher »
	gainEnchantement = 15 // % de durabilité gagnés par point d'enchantement positif
	marchandBas      = 5  // niveaux où un marchand s'ajoute avec l'usure
	marchandFond     = 10
)

// CmdReparer répare au marchand la Reparations()[Article] ; ne coûte pas de tour.
const CmdReparer TypeCommande = CmdAcheter + 1

// Durabilité de base, en coups, par type (MORIA4.DON : armes 1..15, armures 1..11).
var (
	durabiliteArme = [...]int{0, 120, 120, 130, 170, 140, 150, 150, 180, 260, 170, 200, 0, 230, 210, 210}
	// cuir, cuir renforcé, cotte de mailles, fer, acier, mithril, heaume, cape, trois gantelets
	durabiliteArmure = [...]int{0, 120, 160, 200, 230, 260, 400, 150, 120, 150, 150, 150}
)

// Prix de référence des objets que le marchand ne vend pas (réparation).
const (
	prixRefArme     = 5000
	prixRefArmure   = 800
	diviseurReparer = 2 // réparer un objet brisé coûte la moitié de son prix neuf
)

// durabiliteMax : les coups que l'objet encaisse avant d'être hors d'usage ; 0 s'il ne
// s'use pas.
func durabiliteMax(o *Objet) int {
	base := 0
	switch o.Categorie {
	case CatArme:
		if o.Type > 0 && o.Type < len(durabiliteArme) {
			base = durabiliteArme[o.Type]
		}
	case CatArmure:
		if o.Type > 0 && o.Type < len(durabiliteArmure) {
			base = durabiliteArmure[o.Type]
		}
	}
	return base * (100 + gainEnchantement*max(o.Valeur, 0)) / 100
}

// Usure dit si l'usure de l'équipement s'applique à cette partie.
func (p *Partie) Usure() bool { return p.usure }

// HorsDUsage dit si l'objet est usé jusqu'au bout.
func (p *Partie) HorsDUsage(o *Objet) bool {
	if o == nil || !p.usure {
		return false
	}
	m := durabiliteMax(o)
	return m > 0 && o.Usure >= m
}

// Etat renvoie ce qui reste de l'objet, en pour cent arrondi au-dessus (0 seulement hors
// d'usage), et faux si l'objet ne s'use pas dans cette partie.
func (p *Partie) Etat(o *Objet) (int, bool) {
	m := durabiliteMax(o)
	if !p.usure || m == 0 {
		return 100, false
	}
	reste := max(m-o.Usure, 0)
	return (reste*100 + m - 1) / m, true
}

// user ajoute n à l'usure de o ; avertit quand l'objet faiblit et quand il lâche.
func (p *Partie) user(o *Objet, n int) {
	if o == nil || !p.usure || durabiliteMax(o) == 0 || p.HorsDUsage(o) {
		return
	}
	avant, _ := p.Etat(o)
	o.Usure = min(o.Usure+n, durabiliteMax(o))
	apres, _ := p.Etat(o)
	switch {
	case p.HorsDUsage(o):
		p.texte("usure.lache")
		p.designerSansEtat(o)
		p.texte("usure.lache_fin")
		p.recalculerCA()
	case avant > seuilAlerteUsure && apres <= seuilAlerteUsure:
		p.texte("usure.faiblit")
		p.designerSansEtat(o)
		p.texte("usure.faiblit_fin")
	}
}

// userArmures : un coup reçu use chaque pièce d'armure portée.
func (p *Partie) userArmures() {
	eq := &p.equipement
	for _, o := range []*Objet{eq.Armure, eq.Heaume, eq.Gantelets, eq.Cape} {
		p.user(o, 1)
	}
}

// enService : l'objet porté, s'il n'est pas hors d'usage (nil sinon).
func (p *Partie) enService(o *Objet) *Objet {
	if p.HorsDUsage(o) {
		return nil
	}
	return o
}

// Reparation est un objet que le marchand peut réparer, et son prix.
type Reparation struct {
	Objet *Objet
	Prix  int
}

// Reparations renvoie les objets du sac usés que le marchand répare et que le joueur peut
// payer, dans l'ordre du sac.
func (p *Partie) Reparations() []Reparation {
	if !p.usure {
		return nil
	}
	var out []Reparation
	for _, o := range p.sac {
		if o.Usure == 0 || durabiliteMax(o) == 0 {
			continue
		}
		if prix := prixReparation(o); prix <= p.Joueur.Or {
			out = append(out, Reparation{Objet: o, Prix: prix})
		}
	}
	return out
}

// prixReparation : la part usée du prix neuf, divisée par diviseurReparer ; au moins 1.
func prixReparation(o *Objet) int {
	neuf := 0
	switch o.Categorie {
	case CatArme:
		neuf = prixArme[o.Type]
		if neuf == 0 {
			neuf = prixRefArme
		}
	case CatArmure:
		neuf = prixArmure[o.Type]
		if neuf == 0 {
			neuf = prixRefArmure
		}
	}
	m := durabiliteMax(o)
	if m == 0 {
		return 0
	}
	return max(neuf*min(o.Usure, m)/(m*diviseurReparer), 1)
}

// reparer remet à neuf la Reparations()[i], au marchand.
func (p *Partie) reparer(i int) {
	if !p.AuMagasin() {
		return
	}
	r := p.Reparations()
	if i < 0 || i >= len(r) {
		return
	}
	p.Joueur.Or -= r[i].Prix
	r[i].Objet.Usure = 0
	p.recalculerCA()
}

// poserMarchand : avec l'usure, un marchand aux niveaux 5 et 10 (après tout le décor).
func (p *Partie) poserMarchand(e *Etage, n int) {
	if p.usure && (n == marchandBas || n == marchandFond) {
		e.Carte.Poser(e.PositionLibre(p.g, nil), Magasin)
	}
}
