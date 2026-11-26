# 07 — Races, classes et talents (règles du remaster)

Le jeu d'origine n'a ni race ni classe : ce sont des règles **propres au remaster**, actives
avec le réglage « Règles : Remaster » (par défaut). Le réglage « Règles : Origine 1986 »
rejoue l'original exact : ni race, ni classe, arc rangé dans le sac (regles/02 §2), sans un
tirage au hasard de plus. Code : `internal/jeu/races.go`.

## 1. Création

1. Nom (regles/05), puis **race**, puis **classe** (choix 1 à 4).
2. Répartition d'origine : personnage standard (Force 16, Dextérité 14, Intelligence 14) ou
   44 points (regles/02 §2).
3. Modificateurs de race, puis de classe, ajoutés ; chaque caractéristique bornée à 3..18,
   PV de départ (12) au moins à 1 ; Force max = Force.
4. Kit d'origine (ration, arc, flèches), complété par la classe ; l'arme de la classe est
   **en main** dès le départ.

## 2. Races

| Race | Force | Dex | Int | PV | Talent |
|---|---|---|---|---|---|
| Humain | | | | | **Ambitieux** : +15 % de l'expérience gagnée, les centièmes gardés d'un gain à l'autre (avant le plafond par gain de regles/02). |
| Nain | +2 | −2 | | +3 | **Œil de mineur** : à chaque découverte (0xE28), les trappes et pièges cachés des 8 cases voisines se révèlent, sans anneau de détection. |
| Elfe | −2 | +2 | +1 | −2 | **Nyctalope** : portée de vue = niveau + 5 + **3** dans les quatre directions. |
| Hobbit | −3 | +3 | | | **Chance des Hobbits** : le jet de chance de l'amulette de chance (eau empoisonnée, noyade : sauvé si Reel ≤ 0,8) lui est acquis sans amulette. |

## 3. Classes

| Classe | Force | Dex | Int | PV | Départ | Talent |
|---|---|---|---|---|---|---|
| Guerrier | +2 | | | | épée (+0) en main, armure de cuir revêtue | **Bras solide** : +1 aux dégâts du corps à corps. |
| Rôdeur | | +2 | | | arc en main, +10 flèches | **Tir précis** : +0,15 à la chance de toucher d'un objet lancé (regles/02, lancer). |
| Mage | | | +3 | −2 | arc en main, baguette de combat (6 charges), type identifié | **Économie de la magie** : à chaque sort, une chance sur 3 de ne pas user de charge. |
| Voleur | | +2 | | | dague en main, 50 pièces d'or | **Discrétion** : un monstre à plus de 6 cases (distance de Tchebychev) qui devrait foncer sur lui erre une fois sur deux (pas tiré au hasard, comme la chauve-souris). |

## 4. Scores

Chaque règle a ses tables : `scores.json` (Origine, difficulté normale) et ses variantes par
difficulté, `scores-remaster.json`, `scores-remaster-facile.json`… Une entrée Remaster garde
la race et la classe ; la ligne de la table les affiche (« Nain Guerrier »).

## 5. À équilibrer en jeu

Les chiffres sont des constantes de `races.go` (`bonusVueElfe`, `pourcentXPHumain`,
`bonusTirRodeur`, `economieMage`, `distanceDiscretion`…) : à ajuster après des parties.
