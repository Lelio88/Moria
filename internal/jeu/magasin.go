package jeu

// Le marchand (commande h, non documentée, 0x95EE ; regles/03 §4.9) : seulement sur la case ¢
// du niveau 1. On y achète des armures et des armes neuves, à +0, non identifiées ; l'achat
// ne coûte pas de tour.

// CmdAcheter achète l'article Article de la catégorie Lettre ('1' armures, '2' armes).
const CmdAcheter TypeCommande = CmdRepondre + 1

// Article est un objet en vente.
type Article struct {
	Categorie Categorie
	Type      int
	Prix      int
}

// AuMagasin dit si le joueur se tient sur la case du marchand.
func (p *Partie) AuMagasin() bool {
	return p.Etage().Carte.A(p.Joueur.Position) == Magasin
}

// Articles renvoie ce que le marchand propose dans la catégorie : les prix non nuls et
// strictement inférieurs à l'or du joueur.
func (p *Partie) Articles(c Categorie) []Article {
	prix := prixArmure[:]
	if c == CatArme {
		prix = prixArme[:]
	}
	var out []Article
	for t := 1; t < len(prix); t++ {
		if prix[t] > 0 && prix[t] < p.Joueur.Or {
			out = append(out, Article{Categorie: c, Type: t, Prix: prix[t]})
		}
	}
	return out
}

// acheter pose l'objet acheté aux pieds du joueur (ou sur la case libre la plus proche).
func (p *Partie) acheter(c Categorie, t int) {
	if !p.AuMagasin() {
		return
	}
	for _, a := range p.Articles(c) {
		if a.Type != t {
			continue
		}
		p.Joueur.Or -= a.Prix
		o := &Objet{Categorie: c, Type: t, Quantite: 1, Poids: poidsObjet(c, t)}
		if c == CatArme && t == ArmeFleche {
			p.lots++
			o.Lot = p.lots
		}
		p.lacherUne(o, p.Joueur.Position)
		return
	}
}
