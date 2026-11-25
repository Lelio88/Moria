package jeu

import "github.com/Lelio88/moria/internal/langue"

// TypeEcriture dit ce que fait une écriture sur la ligne de messages.
type TypeEcriture uint8

// Écritures possibles, dans l'ordre où l'original les fait sur la ligne 1 (regles/05 §3.1).
const (
	// EcrEfface vide la ligne de messages (EffaceLigneMsg, 0x40) ; les préfixes « Faim » et
	// « Soif » suivent en écritures de texte.
	EcrEfface TypeEcriture = iota
	// EcrTexte écrit le texte de Cle à la suite.
	EcrTexte
	// EcrNombre écrit Nombre à la suite.
	EcrNombre
	// EcrEncore affiche « -- encore -- » et attend Espace (Encore, 0x1448).
	EcrEncore
)

// Ecriture est une opération sur la ligne de messages. Le cœur ne produit jamais de texte :
// l'affichage résout Cle par internal/langue.
type Ecriture struct {
	Type   TypeEcriture
	Cle    langue.Cle
	Nombre int
	Brut   string
}

// Clés des textes que l'original écrit en dur dans l'exécutable (internal/langue/fr.txt).
const (
	cleFaim  langue.Cle = "prefixe.faim"
	cleSoif  langue.Cle = "prefixe.soif"
	clePlouf langue.Cle = "eau.plouf"
)

// Seuils des préfixes de la ligne de messages (0x40).
const (
	seuilPrefixeFaim = 100
	seuilPrefixeSoif = 400
)

// Ecritures renvoie les écritures produites depuis la dernière commande, puis les oublie.
func (p *Partie) Ecritures() []Ecriture {
	e := p.ecritures
	p.ecritures = nil
	return e
}

// effacerLigne reproduit 0x40 : ligne vidée, puis « Faim » et « Soif » si besoin.
func (p *Partie) effacerLigne() {
	p.ecritures = append(p.ecritures, Ecriture{Type: EcrEfface})
	if p.Joueur.Nourriture < seuilPrefixeFaim {
		p.texte(cleFaim)
	}
	if p.Joueur.Soif() < seuilPrefixeSoif {
		p.texte(cleSoif)
	}
}

func (p *Partie) texte(k langue.Cle) {
	p.ecritures = append(p.ecritures, Ecriture{Type: EcrTexte, Cle: k})
}

func (p *Partie) nombre(n int) {
	p.ecritures = append(p.ecritures, Ecriture{Type: EcrNombre, Nombre: n})
}

func (p *Partie) encore() {
	p.ecritures = append(p.ecritures, Ecriture{Type: EcrEncore})
}

// msg reproduit msg(n) (0x16A) : n < 0 efface la ligne avant et attend Espace après.
func (p *Partie) msg(n int) {
	if n < 0 {
		p.effacerLigne()
		p.texte(langue.Msg(-n))
		p.encore()
		return
	}
	p.texte(langue.Msg(n))
}

// Écritures propres au remaster, ajoutées après les précédentes.
const (
	// EcrLettre écrit la lettre de la ligne Nombre du sac : a..z puis A, B… (regles/03 §1.3).
	EcrLettre TypeEcriture = iota + EcrEncore + 1
	// EcrBrut écrit Brut tel quel (nom donné par le joueur).
	EcrBrut
	// EcrTitre écrit le titre du parchemin de type Nombre (syllabes tirées en début de partie).
	EcrTitre
)

// LettreDuSac renvoie la lettre de la ligne k (1-based) du sac.
func LettreDuSac(k int) rune {
	if k <= 26 {
		return rune('a' + k - 1)
	}
	return rune('A' + k - 27)
}

func (p *Partie) brut(s string) {
	p.ecritures = append(p.ecritures, Ecriture{Type: EcrBrut, Brut: s})
}
