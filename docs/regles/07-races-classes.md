# 07 — Races, classes, talents et usure (règles du remaster)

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

## 5. Usure de l'équipement

Règle du remaster, active par défaut, coupée par le réglage « Usure de l'équipement » (menu
des difficultés) ; absente des règles Origine 1986. Code : `internal/jeu/usure.go`.

- **Ce qui use** : chaque coup porté qui touche use l'arme en main de 1 ; chaque flèche tirée
  à l'arc qui touche use l'arc de 1 ; chaque coup reçu use de 1 chaque pièce d'armure portée
  (armure, heaume, gantelets, cape) ; la rouille d'origine (regles/03 §4.5) ajoute 20
  d'usure à l'armure qu'elle ronge. Les flèches ne s'usent pas. Aucun tirage au hasard.
- **Durabilité** (en coups), allongée de 15 % par point d'enchantement positif :

  | Armes | | Armures | |
  |---|---|---|---|
  | poignard, dague | 120 | cuir | 120 |
  | lance | 130 | cuir renforcé | 160 |
  | sabre | 140 | cotte de mailles | 200 |
  | cimeterre, épée | 150 | fer | 230 |
  | massue, hache | 170 | acier | 260 |
  | épée à deux mains | 180 | mithril | 400 |
  | arc | 200 | heaume, gantelets | 150 |
  | épées de glace et vampirique | 210 | cape | 120 |
  | dague elfique | 230 | | |
  | épée elfique | 260 | | |

- **État** : la désignation de l'objet entamé porte ce qui reste, « [73 %] » (arrondi au
  pour cent supérieur), et « [hors d'usage] » à zéro. Un message prévient quand l'objet passe
  sous 20 % (« Attention : … va bientôt lâcher. ») et quand il lâche (« Hélas ! … est hors
  d'usage. »).
- **Hors d'usage** : l'objet reste au sac et en main ou sur le dos, mais ne sert plus : une
  arme brisée frappe comme le poing (ni enchantement, ni type, ni classe d'arme), un arc brisé
  ne donne plus son bonus aux flèches, une armure, un heaume ou une cape brisés ne comptent
  plus dans la CA, des gantelets brisés n'agissent plus.
- **Réparation** : chez le marchand (choix 3), sans coûter de tour, contre la part usée de la
  moitié du prix neuf (au moins 1 po ; prix de référence 5000 po pour une arme et 800 pour
  une armure que le marchand ne vend pas). Seuls les objets que le joueur peut payer sont
  proposés.
- **Marchands** : avec l'usure, un marchand s'ajoute aux niveaux 5 et 10, posé sur une case
  libre après tout le décor du niveau.
- **Rediffusions** : la création du héros garde le réglage (`Heros.Usure`) ; une rediffusion
  plus ancienne, sans ce champ, se rejoue sans usure, comme elle a été jouée. Le défi du jour
  se joue avec l'usure.

## 6. À équilibrer en jeu

Les chiffres sont des constantes de `races.go` (`bonusVueElfe`, `pourcentXPHumain`,
`bonusTirRodeur`, `economieMage`, `distanceDiscretion`…) et de `usure.go` (durabilités,
`usureRouille`, `gainEnchantement`, `diviseurReparer`) : à ajuster après des parties.
