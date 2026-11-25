package jeu

// Cause est la raison d'une fin de partie : 1..35 = tué par l'espèce de ce numéro, sinon
// une lettre de l'original (regles/05 §5.1).
type Cause int

// Causes de fin autres qu'un monstre.
const (
	CauseFaim        Cause = 'f'
	CauseLassitude   Cause = 's' // suicide confirmé
	CauseEpuisement  Cause = 'e' // Force à 0
	CauseSoif        Cause = 'z'
	CauseNoyade      Cause = 'n'
	CauseVictoire    Cause = 'g' // sorti de Moria par le haut du niveau 1
	CauseImprudence  Cause = 'r' // PV ≤ 0 hors combat
	CauseGourmandise Cause = 'b' // nourriture > 4000
	CauseAnneau      Cause = 'a' // asservi par l'Anneau unique
	CauseFolie       Cause = 'd' // Intelligence < 1
	CauseAbandon     Cause = 'Q' // jamais inscrite aux scores
)

// EstMonstre dit si la cause est un monstre (1..35).
func (c Cause) EstMonstre() bool { return c >= 1 && c <= NbEspeces }

// Fin décrit une partie terminée.
type Fin struct {
	Cause  Cause
	Niveau int // niveau du donjon (0 après une victoire)
	Or     int // or plus valeur des amulettes portées (regles/05 §5.2)
}

// Terminee dit si la partie est finie, et comment.
func (p *Partie) Terminee() (Fin, bool) {
	if p.fin == nil {
		return Fin{}, false
	}
	return *p.fin, true
}

// terminer reproduit l'effet de FinDePartie (0x7364) sur l'état : la première fin compte.
// Correction de regles/05 B18 : la boucle s'arrête dès la fin, sans second écran ni
// seconde inscription.
func (p *Partie) terminer(c Cause) {
	if p.fin != nil {
		return
	}
	niveau := p.Courant
	if c == CauseVictoire {
		niveau = 0
	}
	p.fin = &Fin{Cause: c, Niveau: niveau, Or: p.Joueur.Or + p.valeurAmulettes()}
}

// valeurAmulettes est la valeur des amulettes du sac ; complétée avec les objets.
func (p *Partie) valeurAmulettes() int { return 0 }
