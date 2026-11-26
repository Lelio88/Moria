package reglages

import (
	"unicode"
	"unicode/utf8"
)

// Action est une commande de partie dont la touche se règle. Nom est la clé du réglage
// (et, préfixé de « action. », celle de son libellé dans internal/langue) ; Origine est la
// touche par défaut : celle de MORIA4.COM (regles/05 §4.2) en Origine 1986, celle du
// Remaster (ZQSD) en Remaster.
type Action struct {
	Nom     string
	Origine rune
}

// Actions : les commandes remappables, dans l'ordre du menu. Les flèches, les commandes
// Ctrl (^S, ^V, ^G, ^P, ^H, ^T, ^F), « * » dans une question et les réponses aux questions
// ne se remappent pas.
var Actions = []Action{
	{"bas", '2'}, {"gauche", '4'}, {"droite", '6'}, {"haut", '8'},
	{"attendre", '.'}, {"descendre", '<'}, {"monter", '>'},
	{"inventaire", 'i'}, {"manger", 'm'}, {"boire", 'b'}, {"lire", 'l'}, {"laisser", 'a'},
	{"brandir", 'B'}, {"revetir", 'r'}, {"enlever", 'e'}, {"enfiler", 'E'},
	{"oter_anneau", 'N'}, {"renommer", 'R'}, {"baguette", 'L'}, {"lancer", 'T'},
	{"magasin", 'h'}, {"fiche", 'c'}, {"scores", 's'}, {"aide", '?'}, {"abandonner", 'Q'},
}

// ActionsRemaster : les commandes remappables du Remaster, joué en première personne. Le
// déplacement est relatif au regard (avancer, reculer, pas de côté ; les flèches ← → tournent
// et ne se remappent pas) ; « agir » prend l'escalier ou entre au magasin de la case ; les
// objets s'utilisent depuis l'inventaire. Un pavé ZQSD par défaut (claviers AZERTY).
var ActionsRemaster = []Action{
	{"avancer", 'z'}, {"reculer", 's'}, {"pas_gauche", 'q'}, {"pas_droite", 'd'},
	{"agir", 'e'}, {"inventaire", 'i'}, {"carte", 'm'}, {"lancer", 't'}, {"baguette", 'f'},
	{"attendre", 'r'}, {"fiche", 'c'}, {"aide", 'h'},
}

// ActionsDuJeu : les actions remappables des règles en cours.
func (r Reglages) ActionsDuJeu() []Action {
	if r.Remaster() {
		return ActionsRemaster
	}
	return Actions
}

// touchesDuJeu : les touches changées des règles en cours.
func (r Reglages) touchesDuJeu() map[string]string {
	if r.Remaster() {
		return r.TouchesRemaster
	}
	return r.Touches
}

// Touche renvoie la touche de l'action (celle par défaut si elle n'a pas été changée).
func (r Reglages) Touche(action string) rune {
	if s, ok := r.touchesDuJeu()[action]; ok {
		k, _ := utf8.DecodeRuneInString(s)
		return k
	}
	return parDefaut(r.ActionsDuJeu(), action)
}

// ActionDe renvoie l'action liée à la touche. En Remaster, les lettres valent en majuscule
// comme en minuscule (verrouillage des majuscules).
func (r Reglages) ActionDe(k rune) (string, bool) {
	for _, a := range r.ActionsDuJeu() {
		if t := r.Touche(a.Nom); t == k || r.Remaster() && unicode.ToLower(t) == unicode.ToLower(k) {
			return a.Nom, true
		}
	}
	return "", false
}

// ToucheLibre dit si k peut être donnée à une action : imprimable, autre qu'espace et « * »
// (réservés aux questions), et prise par aucune autre action.
func (r Reglages) ToucheLibre(action string, k rune) bool {
	if !autorisee(k) {
		return false
	}
	autre, prise := r.ActionDe(k)
	return !prise || autre == action
}

// AvecTouche renvoie les réglages où l'action a la touche k, et faux si k n'est pas libre.
// Les réglages reçus ne sont pas modifiés.
func (r Reglages) AvecTouche(action string, k rune) (Reglages, bool) {
	if !r.ToucheLibre(action, k) {
		return r, false
	}
	actuelles := r.touchesDuJeu()
	t := make(map[string]string, len(actuelles)+1)
	for a, s := range actuelles {
		t[a] = s
	}
	if k == parDefaut(r.ActionsDuJeu(), action) {
		delete(t, action)
	} else {
		t[action] = string(k)
	}
	if len(t) == 0 {
		t = nil
	}
	return r.avecTouchesDuJeu(t), true
}

// SansTouchesChangees renvoie les réglages où les touches des règles en cours reviennent à
// celles par défaut (celles de l'autre règle ne bougent pas).
func (r Reglages) SansTouchesChangees() Reglages { return r.avecTouchesDuJeu(nil) }

func (r Reglages) avecTouchesDuJeu(t map[string]string) Reglages {
	if r.Remaster() {
		r.TouchesRemaster = t
	} else {
		r.Touches = t
	}
	return r
}

// autorisee : caractère ASCII imprimable, hors espace et « * » (réservés aux questions).
func autorisee(k rune) bool { return k > ' ' && k <= '~' && k != '*' }

// TouchesDOrigine dit si toutes les touches des règles en cours sont celles par défaut.
func (r Reglages) TouchesDOrigine() bool { return len(r.touchesDuJeu()) == 0 }

func parDefaut(actions []Action, action string) rune {
	for _, a := range actions {
		if a.Nom == action {
			return a.Origine
		}
	}
	return 0
}

// touchesValides ne garde que les touches des actions connues, d'un seul caractère
// autorisé ; quand deux actions finissent sur la même touche (fichier écrit à la main), les
// touches changées en cause retombent sur celle par défaut. insensible : les lettres se
// comparent sans la casse (Remaster).
func touchesValides(actions []Action, touches map[string]string, insensible bool) map[string]string {
	t := map[string]string{}
	for _, a := range actions {
		s, ok := touches[a.Nom]
		k, _ := utf8.DecodeRuneInString(s)
		if ok && utf8.RuneCountInString(s) == 1 && k != a.Origine && autorisee(k) {
			t[a.Nom] = s
		}
	}
	touche := func(a Action) rune {
		k := a.Origine
		if s, ok := t[a.Nom]; ok {
			k, _ = utf8.DecodeRuneInString(s)
		}
		if insensible {
			return unicode.ToLower(k)
		}
		return k
	}
	for {
		par := map[rune][]string{}
		for _, a := range actions {
			k := touche(a)
			par[k] = append(par[k], a.Nom)
		}
		retire := false
		for _, noms := range par {
			if len(noms) < 2 {
				continue
			}
			for _, n := range noms {
				if _, ok := t[n]; ok {
					delete(t, n)
					retire = true
				}
			}
		}
		if !retire {
			break
		}
	}
	if len(t) == 0 {
		return nil
	}
	return t
}
