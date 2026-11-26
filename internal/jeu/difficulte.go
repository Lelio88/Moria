package jeu

// Difficulte regroupe les leviers de difficulté du remaster, en pourcentage de la valeur
// d'origine. Ce ne sont que des paramètres : aucune règle n'est réécrite, et à 100 partout
// (PreReglageOrigine) chaque formule rend exactement la valeur d'origine sans tirer un
// nombre de plus ni de moins — la partie est celle de l'original, graine pour graine.
//
// Leviers :
//   - Apparitions : chance d'apparition de chaque espèce ordinaire (0x3544, regles/04 §3) ;
//   - Degats : dégâts reçus des coups des monstres, du souffle du dragon et des pièges ;
//   - Nourriture : ce que rapportent rations, fontaines et potions nourrissantes ou
//     désaltérantes. On ne touche pas au rythme de la faim : dans l'original, les
//     apparitions sont rythmées par le compteur de nourriture (regles/04 §3), et le
//     ralentir ralentirait aussi les monstres ;
//   - Regeneration : vitesse de la régénération des PV (la période entre deux PV regagnés
//     est divisée par Regeneration/100).
//
// Invariant : chaque levier est entre DifficulteMin et DifficulteMax (Bornee).
type Difficulte struct {
	Apparitions  int `json:"apparitions"`
	Degats       int `json:"degats"`
	Nourriture   int `json:"nourriture"`
	Regeneration int `json:"regeneration"`
}

// Bornes et pas d'un levier (menu « Personnalisé »).
const (
	DifficulteMin = 25
	DifficulteMax = 300
	DifficultePas = 25
	cent          = 100
)

// Préréglages de difficulté.
var (
	PreReglageFacile    = Difficulte{Apparitions: 50, Degats: 75, Nourriture: 150, Regeneration: 200}
	PreReglageOrigine   = Difficulte{Apparitions: cent, Degats: cent, Nourriture: cent, Regeneration: cent}
	PreReglageDifficile = Difficulte{Apparitions: 150, Degats: 125, Nourriture: 75, Regeneration: 50}
)

// Bornee ramène chaque levier entre DifficulteMin et DifficulteMax ; un levier nul (valeur
// zéro du type, réglage absent) vaut 100.
func (d Difficulte) Bornee() Difficulte {
	borner := func(v int) int {
		switch {
		case v == 0:
			return cent
		case v < DifficulteMin:
			return DifficulteMin
		case v > DifficulteMax:
			return DifficulteMax
		}
		return v
	}
	return Difficulte{
		Apparitions:  borner(d.Apparitions),
		Degats:       borner(d.Degats),
		Nourriture:   borner(d.Nourriture),
		Regeneration: borner(d.Regeneration),
	}
}

// chanceApparition : f % d'origine, multiplié par le levier (f·a/10 000 est exactement
// f/100 quand a = 100).
func (d Difficulte) chanceApparition(f int) float64 {
	return float64(f*d.Apparitions) / (cent * cent)
}

// degats : dégâts reçus mis à l'échelle ; un coup qui portait coûte toujours au moins 1 PV.
func (d Difficulte) degats(n int) int {
	if d.Degats == cent || n <= 0 {
		return n
	}
	return max(n*d.Degats/cent, 1)
}

// apport : nourriture ou hydratation gagnée, mise à l'échelle.
func (d Difficulte) apport(n int) int {
	if d.Nourriture == cent {
		return n
	}
	return n * d.Nourriture / cent
}

// attenteRegen : tours d'attente entre deux PV regagnés. Le levier divise la période
// (attente + 1 tours), pour agir aussi là où l'original n'attend pas (niveaux 14 et 15).
func (d Difficulte) attenteRegen(n int) int {
	if d.Regeneration == cent {
		return n
	}
	return max((n+1)*cent/d.Regeneration-1, 0)
}
