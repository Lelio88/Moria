package reglages

import "unicode/utf8"

// Action est une commande de partie dont la touche se règle. Nom est la clé du réglage
// (et, préfixé de « action. », celle de son libellé dans internal/langue) ; Origine est la
// touche de MORIA4.COM (regles/05 §4.2).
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

// Touche renvoie la touche de l'action (celle d'origine si elle n'a pas été changée).
func (r Reglages) Touche(action string) rune {
	if s, ok := r.Touches[action]; ok {
		k, _ := utf8.DecodeRuneInString(s)
		return k
	}
	for _, a := range Actions {
		if a.Nom == action {
			return a.Origine
		}
	}
	return 0
}

// ActionDe renvoie l'action liée à la touche.
func (r Reglages) ActionDe(k rune) (string, bool) {
	for _, a := range Actions {
		if r.Touche(a.Nom) == k {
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
	t := make(map[string]string, len(r.Touches)+1)
	for a, s := range r.Touches {
		t[a] = s
	}
	if k == origine(action) {
		delete(t, action)
	} else {
		t[action] = string(k)
	}
	if len(t) == 0 {
		t = nil
	}
	r.Touches = t
	return r, true
}

// autorisee : caractère ASCII imprimable, hors espace et « * » (réservés aux questions).
func autorisee(k rune) bool { return k > ' ' && k <= '~' && k != '*' }

// TouchesDOrigine dit si toutes les touches sont celles d'origine.
func (r Reglages) TouchesDOrigine() bool { return len(r.Touches) == 0 }

func origine(action string) rune {
	for _, a := range Actions {
		if a.Nom == action {
			return a.Origine
		}
	}
	return 0
}

// touchesValides ne garde que les touches des actions connues, d'un seul caractère
// autorisé ; quand deux actions finissent sur la même touche (fichier écrit à la main), les
// touches changées en cause retombent sur l'origine.
func (r Reglages) touchesValides() map[string]string {
	t := map[string]string{}
	for _, a := range Actions {
		s, ok := r.Touches[a.Nom]
		k, _ := utf8.DecodeRuneInString(s)
		if ok && utf8.RuneCountInString(s) == 1 && k != a.Origine && autorisee(k) {
			t[a.Nom] = s
		}
	}
	for {
		par := map[rune][]string{}
		c := Reglages{Touches: t}
		for _, a := range Actions {
			k := c.Touche(a.Nom)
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
