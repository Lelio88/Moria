package jeu

// Question est ce que la partie attend du joueur en plus d'une commande : une lettre du
// sac, une direction, un doigt, un nom… L'original posait ces questions au milieu de ses
// procédures (ReadKey, ReadLn) ; ici la partie s'arrête sur la question et la réponse
// arrive par une commande CmdRepondre.
type Question uint8

// Questions possibles.
const (
	AucuneQuestion Question = iota
	// QuestionAbandonForce : trop chargé, il faut abandonner un objet (0xD7C9).
	QuestionAbandonForce
)

// Question renvoie la question en attente, ou AucuneQuestion.
func (p *Partie) Question() Question { return p.attente }
