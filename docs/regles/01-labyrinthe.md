# 01 — Génération des niveaux (labyrinthe, escaliers, peuplement)

Fiche de rétro-ingénierie de `MORIA4.COM` v4.1.1. Adresses = offsets du segment de code
(`principal.asm`, `unite_f98.asm`). `Random(n)` = `0x114c:0x1162`, résultat dans `0..n-1` ;
`RandomReel` = `0x114c:0x1178`, réel dans `[0,1)`. Confiance : **sûr** (lu instruction par
instruction), **probable** (sens déduit), **hypothèse**.

Constantes réelles (format Real48 de Turbo Pascal, décodées) : 0,2 / 0,4 / 0,6 / 0,7 / 0,8 / 0,9 / 10 / 15 / 100.

---

## 1. Structure de la carte en mémoire

### 1.1 Variables globales (ds)

| Adresse | Contenu | Confiance |
|---|---|---|
| `ds:0xE52D` (`-0x1ad3`) | `niv`, niveau courant (1..15) | sûr |
| `ds:0xB86C` / `ds:0xB86E` | ligne `y` / colonne `x` du joueur (1-based) | sûr |
| `ds:0x0004 + 4·n` | pointeur lointain vers la carte du niveau `n` (n = 0..15) | sûr |
| `ds:0x0044 + 79·(y−1) + (x−1)` | **carte des monstres** (une seule, celle du niveau courant) : symbole ou `' '` | sûr |
| `ds:0x070D + 0x719·n + 79·y + x` | carte « découvert » par niveau (octet ≠ 0 = vu), n = 0..15 | sûr |
| `ds:0x78ED + 4·n` / `+2` | escalier de **montée** du niveau n : (y, x) | sûr |
| `ds:0x792D + 4·n` / `+2` | escalier de **descente** du niveau n : (y, x) | sûr |
| `ds:0x796D + n` | eau du niveau n empoisonnée (posé en 0xE779, effacé en 0xB6E6) | probable |
| `ds:0x797D + 2·n` | nombre de monstres vivants du niveau n | sûr |
| `ds:0x799B + 2·n` | nombre d'Yeux `E` et de Huorns `H` du niveau n (n ≥ 1) | sûr |
| `ds:0xAB67 + 4·n` | tête de la liste chaînée des monstres du niveau n (lien à +0x32) | sûr |
| `ds:0xAB27 + 4·n` | tête de la liste chaînée des objets du niveau n (lien à +0x16) | sûr |
| `ds:0xB918` | le joueur porte un Silmaril (montre la sortie du niveau 1) | sûr |
| `ds:0xB8F3` | passe-muraille actif | sûr |
| `ds:0xB8F1` | lévitation active | probable |
| `ds:0xB917` | mode « sorcier » (debug) : saute les contrôles | probable |

Les tableaux sont serrés au plus juste : la carte « découvert » du niveau 15 finit
exactement en `ds:0x78EC`, juste avant les escaliers.

### 1.2 Carte d'un niveau

Allouée une fois pour toutes au démarrage (`unite_f98` 0x10C1A) : 16 blocs `New(0x727)`
(niveaux 0..15, le 0 est inutilisé), chacun initialisé par copie d'un **gabarit** de 0x719 octets.

```
carte[y][x]   y = 1..23, x = 1..79   adresse = base + 79·(y−1) + (x−1)   (sûr)
base+0x719    drapeau « carte révélée » (parchemin de carte)              (sûr)
base+0x71A    drapeau « niveau déjà généré »                              (sûr)
base+0x723..0x726  deux mots mis à 0 à l'allocation, rôle inconnu         (hypothèse)
```

Grille fine, au pas d'un caractère. La parité des coordonnées donne le rôle de chaque case :

| (y, x) | Rôle | Nombre |
|---|---|---|
| (pair, pair), y 2..22, x 2..78 | **salle** (case où l'on se tient) | 11 × 39 = 429 |
| (impair, pair) | mur horizontal entre deux salles, ou passage ouvert | 10 × 39 = 390 (internes) |
| (pair, impair) | mur vertical, ou passage ouvert | 11 × 38 = 418 (internes) |
| (impair, impair) | pilier `┼` | 10 × 38 (internes) |
| ligne 1, ligne 23, colonne 1, colonne 79 | bordure | — |

Gabarit (0x10AD5–0x10C16, sûr) : salles `' '` ; murs internes `─` (0xC4) et `│` (0xB3) ;
piliers `┼` (0xC5) ; bordure haute `─` / `┬`, basse `─` / `┴`, gauche `│` / `├`, droite `│` / `┤` ;
coins `┌ ┐ └ ┘`.

### 1.3 Codage des cases (carte principale)

| Car. | Code | Sens | Source |
|---|---|---|---|
| `' '` | 0x20 | sol libre | sûr |
| `─ ┴ ┬ ┼ │ ├ ┤` | | murs (ensemble **MUR**, `ds:0xB76F`) | sûr (0xFA29) |
| `┬ ┴ ├ ┤` | | piliers de bordure et de salle (ensemble `ds:0xB7AF`), infranchissables même en passe-muraille | sûr |
| `┌ ┐ └ ┘` | | coins (ensemble `ds:0xB78F`), hors de MUR | sûr |
| `∩` | 0xEF | escalier (montée ou descente : seules les coordonnées les distinguent) | sûr |
| `≈` | 0xF7 | eau | sûr |
| `¢` | 0x9B | magasin (niveau 1 seulement, commande `h`) | sûr |
| `1` | `ds:0x0001` | trappe **cachée** | sûr |
| `#` | `ds:0x0000` | trappe visible (le trou laissé après une chute) | sûr |
| `2` | `ds:0x0003` | piège à dégâts **caché** | sûr |
| `¥` | `ds:0x0002` | piège à dégâts visible (jamais posé par la génération) | probable |
| `$ : ¡ ? ° / ⌂ = ☼` | `ds:0xB9C6` | objets : or, nourriture, potion, parchemin, anneau, baguette, armure, arme, amulette (classes 0..8) | sûr (0x479, 0x10A91) |

Les monstres **ne sont pas** dans la carte principale : ils vivent dans la carte des monstres
(`ds:0x44`), reconstruite à chaque entrée dans un niveau. Le joueur n'est dans aucune des deux.

### 1.4 Affichage (0x11FC, sûr)

- La case (y, x) s'affiche à `GotoXY(x, y+1)` de Crt, soit la **ligne écran y** et la **colonne x−1**
  (lignes 1..23, colonnes 0..78) ; la ligne 0 est réservée aux messages, la ligne 24 à l'état.
- Une case est dessinée si elle est marquée « découvert » et ne vaut ni `' '`, ni `1`, ni `2`
  (les pièges cachés restent invisibles même découverts).
- Sinon, si le drapeau « carte révélée » est posé, sont dessinés en vert clair (couleur 10)
  les murs, coins, escaliers et l'eau : la carte montre la structure, pas les objets.
- La découverte autour du joueur (0xE28) éclaire les 3 × 3 voisins et lance des rayons le
  long des couloirs jusqu'au premier mur (probable : routine lue en partie seulement).
- Déplacement (0xE96E) : cible = joueur + vecteur de direction (`ds:0xB9B2`, lu dans
  MORIA4.DON) : 1 = bas (+1,0), 2 = gauche (0,−1), 3 = droite (0,+1), 4 = haut (−1,0).

### 1.5 Franchissabilité (0xE8AD, sûr)

```
franchissable(y,x) = ( car ∉ MUR  ou  passe_muraille ) et car ∉ {┬ ┴ ├ ┤}
                     ou  monstre présent en (y,x)          (on l'attaque)
```
Aucun contrôle de bornes : voir les bugs B3 et B4.

---

## 2. Génération d'un niveau

Appel : à la descente (0xE7DA), si `carte[niv]+0x71A = 0`, on enchaîne
`creuse_labyrinthe(niv)` (0x3A12), `place_decor(niv)` (0x3B34) puis `place_objets(niv)` (0x40C0).
Au démarrage (0x48B7), on génère le niveau 1 de la même façon.

### 2.1 Labyrinthe : Kruskal avec union-find (0x3A12, 0x36F8, 0x3691) — sûr

```
remettre murs internes et piliers (│ en (2i,2j+1), ─ en (2i+1,2j), ┼ en (2i+1,2j+1))
parent[k] := k pour k = 1..429              // salle (i,j) ↔ k = (i−1)·39 + j
ouverts := 0
phase arbre (refuser les cycles) : répéter casse_mur jusqu'à ouverts = 428
phase boucles (cycles permis)    : répéter casse_mur jusqu'à ouverts = 460   // 32 boucles

casse_mur :
  r := Random(808) + 1
  si r ≤ 390 :                            // mur horizontal
     L := (r−1) div 39 + 1 ; C := (r−1) mod 39 + 1
     case := (2L+1, 2C) ; a := r ; b := r + 39
  sinon :                                 // mur vertical
     r := r − 390
     L := (r−1) div 11 + 1 ; M := (r−1) mod 11 + 1
     case := (2M, 2L+1) ; a := (M−1)·39 + L ; b := a + 1
  si carte[case] ∉ MUR : rien (déjà ouvert, nouveau tirage)
  ra := trouve(a) ; rb := trouve(b)
  si ra = rb et phase arbre : rien
  carte[case] := ' ' ; ouverts += 1
  si ra < rb : parent[rb] := ra  sinon parent[ra] := rb
trouve(v) : tant que parent[v] ≠ v : t := v ; v := parent[v] ; parent[t] := parent[v]
```

Résultat : un arbre couvrant des 429 salles, plus 32 murs cassés au hasard.
**Le labyrinthe est toujours connexe.** Les 429 salles sont reliées par construction,
et rien dans la suite de la génération ne referme un passage (voir §2.2).

### 2.2 Décor (0x3B34) — sûr sauf mention

Ordre exact des tirages :

1. **Escalier de montée** : `y := Random(10)·2 + 2` (2..20), `x := Random(38)·2 + 2` (2..76),
   recommencer tant que `carte ≠ ' '` ; poser `∩`. La ligne 22 et la colonne 78 ne reçoivent
   jamais d'escalier.
2. **Escalier de descente** : même tirage. On le pose (`∩`) **sauf au niveau 15**, où les
   coordonnées sont tirées mais la case reste `' '` : pas de descente au-delà du 15.
3. **Grande salle** si `RandomReel > niv/15` et `niv ≠ 0` (probabilité 1 − niv/15 ; jamais au 15 ;
   sens du test probable) :
   ```
   W  := Random(16−niv)·2 + 8          // largeur paire, 8..38−2niv
   H  := Random((19−niv) div 3)·2 + 4  // hauteur paire
   X0 := Random(38 − W/2)·2 + 3        // impair : colonne de piliers
   Y0 := Random(9 − H/2)·2 + 3         // impair ; Y0+H ≤ 19, X0+W ≤ 77
   pour k = 1..W/2−1 : (Y0, X0+2k) := '┴' ; (Y0+1, X0+2k) := ' ' ; (Y0+H, X0+2k) := '┬'
   pour k = 1..H/2−1 : (Y0+2k, X0) := '┤' ; (Y0+2k, X0+1) := ' ' ; (Y0+2k, X0+W) := '├'
   pour i = 1..W/2−1, j = 1..H/2−1 :
       (Y0+2j, X0+2i) := ' ' ; (Y0+2j+1, X0+2i) := ' ' ; (Y0+2j, X0+2i+1) := ' '
   ```
   L'intérieur est entièrement ouvert, piliers compris. Les segments du **pourtour** gardent
   l'état du labyrinthe (murs ou passages) : la salle reste reliée par les ouvertures
   d'origine. Seuls les piliers du pourtour (hors coins) deviennent `┬ ┴ ├ ┤`. Aucune salle
   (case paire-paire) n'est écrasée, donc les escaliers déjà posés survivent.
4. **Eau** : si `Random(3) = 1`, un `≈` sur une position libre (§2.4).
5. **Magasin** : au niveau 1 seulement, un `¢` sur une position libre.
6. **Trappes cachées** : si `niv ≠ 15` et `Random(2) = 0` : `n := Random(3)`, poser `n+1`
   trappes `1` (1 à 3).
7. **Pièges à dégâts cachés** aux niveaux 10 et 15 seulement :
   `répéter n := Random(2)+1 jusqu'à Random(3) ≠ 0`, puis poser `n` pièges `2` (1 ou 2).
8. Drapeau « généré » := 1.

Effets (0xE96E, pour situer) : trappe `#`/`1` → chute au niveau suivant (sauf lévitation,
anneau n° 18 ou drapeau `ds:0xB8F6`) ; piège `2`/`¥` → PV −= 4 + 4 tirages de Random(5)
(4..20), deux fois au niveau 15, puis la case redevient `' '`.

### 2.3 Objets à la création (0x40C0) — sûr

Une classe « favorite » est tirée : `r := RandomReel` ; arme si r < 0,2 ; armure si < 0,4 ;
parchemin si < 0,6 ; potion si < 0,8 ; anneau si < 0,9 ; baguette sinon.
Puis pour chaque classe k = 0..8, dans l'ordre :

```
n_k := base_k + (rnd_k > 0 ? Random(rnd_k) : 0) + (k = favorite ? Random(bonus_k) + 1 : 0)
répéter n_k fois : creer_objet(k, niv) (0x26CF) ; poser_objet (0x2574)
```

Table lue dans MORIA4.DON (ligne de 34 entiers suivant les vecteurs de direction :
7 effectifs de classes puis 27 entiers base/rnd/bonus, chargés en `ds:0x79D7 + 0x30·k`) :

| k | Classe | base | rnd | bonus | Nombre créé |
|---|---|---|---|---|---|
| 0 | or `$` | 5 | 5 | 0 | 5..9 |
| 1 | nourriture `:` | 1 | 4 | 0 | 1..4 |
| 2 | potion `¡` | 3 | 5 | 3 | 3..7 (+1..3) |
| 3 | parchemin `?` | 3 | 4 | 3 | 3..6 (+1..3) |
| 4 | anneau `°` | 1 | 2 | 2 | 1..2 (+1..2) |
| 5 | baguette `/` | 1 | 3 | 2 | 1..3 (+1..2) |
| 6 | armure `⌂` | 1 | 2 | 3 | 1..2 (+1..3) |
| 7 | arme `=` | 1 | 1 | 3 | 1 (+1..3) |
| 8 | amulette `☼` | 0 | 2 | 0 | 0..1 |

- **Or** (0x2732) : `valeur := 7·niv + 25·Random(niv+1) + Random(5)`. Ordre d'évaluation :
  Random(5) d'abord, puis Random(niv+1).
- **Type** des classes 2, 3, 5, 6, 7, 8 (0x278C) : `r := Random(100)+1`, puis on cumule les
  poids de génération de la classe (les 125 poids de MORIA4.DON, `ds:0x9AED + 0x30·k + 2·t`)
  jusqu'à dépasser `r`. Les anneaux et la suite des attributs relèvent de la fiche des objets.
- **Pose** (0x2574) : position libre (§2.4) du niveau visé, symbole de la classe écrit dans la
  carte, objet ajouté en tête de la liste du niveau.

### 2.4 Positions libres

- `position_libre(niv)` (0x2363) : `y := Random(21)+2` (2..22), `x := Random(77)+2` (2..78),
  recommencer tant que `carte[niv][y][x] ≠ ' '` **ou** que la carte des monstres (celle du niveau
  **courant**, pas de `niv`) n'est pas vide en (y,x). N'importe quel caractère blanc convient :
  salle, mais aussi passage ouvert ou pilier évidé d'une salle. Les pièges et l'eau peuvent
  donc se trouver au milieu d'un couloir. (sûr)
- `case_libre_proche(y,x)` (0x491D) : pour d = 1..4 (bas, gauche, droite, haut), avancer dans
  la direction d en sautant tout ce qui n'est ni mur ni `' '` ; s'arrêter au premier `' '`
  (pris) ou au premier mur (direction suivante) ; à défaut, `position_libre`. Sert au butin des
  monstres tués, aux objets lancés, aux monstres convoqués. (sûr)

### 2.5 Joueur

- **Placement initial** (0xEED5) : `y := (Random(11)+1)·2`, `x := (Random(39)+1)·2`, une salle
  quelconque du niveau 1, **sans aucun test** : on peut démarrer sur un objet, l'eau, le magasin,
  une trappe cachée ou la sortie cachée. (sûr)
- **Descente par escalier** (`<`, 0xF148) : la case doit valoir `∩`, il faut ni lévitation ni
  anneau n° 18, et la position doit être celle de la descente. Arrivée sur l'escalier de montée
  du nouveau niveau. (sûr)
- **Montée** (`>`, 0xF1D1) : case `∩` et position = montée. Au niveau 1, `niv` passe à 0 :
  fin de partie (0x7364, code 0x67), donc victoire. Sinon arrivée sur l'escalier de descente du
  niveau du dessus. (sûr)
- **Chute par trappe** (0xE7DA avec faux) : la case quittée devient `#`, `niv += 1` (génération
  si besoin), **mêmes coordonnées (y, x)** sur le nouveau niveau. `PV := Trunc(PV × 0,7) + 1`,
  sauf avec l'objet n° 14. (sûr ; facteur 0,7 et Trunc probables)
- **Potion n° 7** (0xC0DB) : `niv := max(1, niv − 1 − Random(2))`, position libre aléatoire.
  **Téléportation** (potion ou parchemin n° 6, 0xC0B2, et l'objet n° 5 une fois sur 15 à chaque
  pas, 0xEA06) : position libre aléatoire sur le niveau courant. (sûr)

### 2.6 Mémorisation des niveaux — sûr

Oui : chaque niveau garde sa carte (bloc dédié et drapeau « généré »), sa carte « découvert »,
ses listes d'objets et de monstres, ses compteurs et ses escaliers. En revenant, on ne régénère
rien. `entrer_niveau(niv)` (0x1A1A) : (a) au niveau 1, la sortie est réécrite `∩` si l'on porte
un Silmaril, `' '` sinon ; (b) les symboles de tous les objets de la liste sont réécrits dans la
carte ; (c) la carte des monstres est vidée (lignes 2..22, colonnes 2..78), puis remplie avec
la liste du niveau. Avant de quitter un niveau, 0x20DD restaure le symbole réel de chaque monstre
(`+1 := +0`, `+4 := +2`) : un monstre déguisé perd son déguisement.

### 2.7 La sortie du niveau 1 et le Silmaril — sûr

- La montée du niveau 1 est la sortie. `entrer_niveau(1)` la remplace par `' '` tant que
  `ds:0xB918 = 0` : sans Silmaril elle est invisible et `>` y est refusé (« Désolé, on ne peut
  pas remonter par là. »).
- `ds:0xB918 := 1` au ramassage d'une amulette de type 0 (0x91EC) : c'est le Silmaril.
  Il retombe à 0 si on le pose (0x9A1B) ou si on se le fait voler (0x8435). Au niveau 1, la case
  de sortie redevient alors `' '` (adresse fixe `ds:0x78F1/0x78F3` = montée du niveau 1).
- Deux Silmarils existent (0x48E3, 0x33A1) : l'un est **posé au sol du niveau 15** dès le début
  de la partie (sur la carte-gabarit, qui n'a encore que des salles vides), l'autre est
  **porté par Morgoth**.

---

## 3. Peuplement en monstres

### 3.1 À la création d'un niveau : aucun monstre — sûr

`creuse_labyrinthe`, `place_decor` et `place_objets` ne créent aucun monstre. Un niveau neuf
n'est peuplé que par les uniques posés au début de la partie (§3.3), puis par les apparitions.

### 3.2 Apparitions en cours de partie (0x3544) — sûr

```
apparition :
  pour i = 1..28 (les 28 monstres ordinaires ; les uniques 29..35 sont exclus) :
     si nb_monstres[niv] ≥ 25 : passer
     f := freq[i][niv]            // ds:(−0x546d) + 32·i + 2·niv
     si f = 0 : passer
     si porte l'objet n° 11 : f := 2f
     si RandomReel < f/100 :      // sens du test probable
        creer_monstre(i)          // 0x2D29 ; tire au passage une position libre, écrasée ensuite
        position := pres_du_joueur()   // 0x23DA
        inscrire dans la carte des monstres, en tête de la liste du niveau
        nb_monstres[niv] += 1 ; si symbole ∈ {E, H} : nb_EH[niv] += 1
pres_du_joueur :
  répéter
     dy := signe(RandomReel − 0,5) · (Random(5)+4)    // ±4..8
     dx := signe(RandomReel − 0,5) · (Random(5)+4)    // ±4..8
  jusqu'à carte = ' ' et pas de monstre et y ∈ 2..22 et x ∈ 2..78
```
Chaque monstre apparaît donc à **4 à 8 cases sur chaque axe** du joueur, jamais à côté.

Déclenchement (boucle principale, 0xF65B) : un appel quand `tour mod 20 = 0`, plus **trois**
appels supplémentaires si l'on porte l'objet n° 11 ou si `ds:0xB8A0/B8A2 ≠ 0` (probable :
effet d'aggravation).

**Convocation** (0x7923, potion n° 8 et 0x89A5) : un appel à `apparition`, puis la **tête** de la
liste du niveau est déplacée sur la case libre la plus proche du joueur (`case_libre_proche`,
répétée tant qu'un monstre occupe la case trouvée).

Les fréquences (lues dans MORIA4.DON, % par tirage) donnent par exemple : Araignée 20/18/12/8/4
aux niveaux 1-5 ; Rat 10 % de 1 à 15 ; Balrog 2/4/4/6 aux niveaux 12-15 ; Air 2/4/5/5/2 aux
niveaux 7-11. Le tableau complet relève de la fiche des monstres.

### 3.3 Monstres uniques, posés au début de la partie (0x48B7) — sûr

Ordre : niveau 1, titres des parchemins (0x2FE0), couleurs (0x30EC), Silmaril du niveau 15,
puis :

| Proc. | Monstre (n°) | Niveau | Particularité |
|---|---|---|---|
| 0x325E | Sauron (34) | `Random(3)+10` → 10..12 | **déguisé** : symbole et identité affichés d'un monstre j tiré par `Random(35)+1` jusqu'à obtenir un monstre non unique et hors de {a, E, H} ; porte l'**anneau n° 6** (l'Anneau unique, `+9 := Random(50)+50`), sauf s'il existe déjà (`ds:0xABAF`). |
| 0x3408 | Ungoliant (31) | 14 | — |
| 0x3442 | Carcharoth (29) | `Random(2)+8` → 8..9 | — |
| 0x3486 | Glaurung (30) | `Random(2)+12` → 12..13 | ajouté en tête de liste |
| 0x34EA | Saroumane (32) | 10 | ajouté en tête de liste |
| 0x33A1 | Morgoth (35) | 15 | porte un Silmaril (amulette de type 0) |

Le Guetteur (33, immobile) n'est ni posé ici ni tiré par `apparition` (fréquences nulles, et
la boucle s'arrête à 28) : il n'apparaît que par une autre voie (0xD72D, hors de cette fiche).

**Position des uniques** : `creer_monstre` tire la position avec `position_libre(niveau
courant = 1)`. Les coordonnées d'un unique sont donc celles d'une case blanche du **niveau 1**,
réutilisées telles quelles sur son niveau, qui n'est pas encore généré (bug B2).

---

## 4. Carte et effets qui la modifient

| Effet | Adresse | Action sur la carte |
|---|---|---|
| Passe-muraille (potion n° 18) | 0xCED2 | `ds:0xB8F3 := 1` pendant `Random(10)+15` tours : tout caractère de MUR devient franchissable, sauf `┬ ┴ ├ ┤`. La carte reste inchangée. |
| Lévitation | 0xB8F1 / anneau 18 | Évite trappes, pièges, eau et ramassage ; interdit `<`. Carte inchangée. |
| Baguette de démolition (type 3) | 0xB06B | Case voisine dans la direction choisie : si c'est un mur et pas un pilier (impair, impair), `' '` (0x2138) ; si c'est un objet, il est **détruit** (0x2214). |
| Baguette de construction (type 4) | 0xB155 | Case voisine, si ce n'est pas `∩` : objet détruit ; puis mur créé (0x21B0) : `─` en (impair, pair), `│` si x est impair (y compris sur un pilier) ; rien sur une salle. Un monstre non unique pris dans le mur meurt (0x79EA). |
| Chute | 0xE7DA | La case quittée devient `#`. |
| Parchemin de carte | 0x0719 | Pose le drapeau « carte révélée » (affichage §1.4). |

---

## 5. PRIORITÉ — labyrinthes « infaisables »

### 5.1 Ce qui n'est pas en cause

L'algorithme de labyrinthe est **correct** : union-find exact, arbre couvrant des 429 salles
(phase arrêtée à 428 ouvertures), puis 32 boucles. La grande salle n'ouvre que des passages, et
ses écritures ne touchent jamais une salle. Les escaliers sont tirés sur des salles libres.
**Tout escalier est donc joignable depuis toute salle.** La cause est ailleurs : plusieurs
placements ignorent la **parité** de la grille ou les bornes, et peuvent mettre une entité
**dans un pilier** (impair, impair). Un pilier dont les quatre segments sont des murs forme une
cellule fermée d'où l'on ne peut sortir, faute de déplacement en diagonale. En simulant le
générateur sur 200 niveaux, **2,1 %** des piliers internes sont ainsi scellés.

### 5.2 Causes trouvées, de la plus probable à la plus rare

**B1 — La chute conserve (y, x)** (0xE7DA, sûr). Une trappe peut se trouver sur n'importe quel
caractère blanc (§2.4), notamment sur un pilier évidé de la grande salle du niveau n. Sur le
niveau n+1, cette position est un pilier `┼` ou un coin de salle : si ses quatre segments sont
des murs, **le joueur est emmuré**, sans aucune faute de sa part. Sur un segment de mur, il
peut au contraire toujours rejoindre l'une des deux salles voisines. Variante bénigne : on
atterrit sur un objet, l'eau ou un escalier.

**B2 — Les uniques sont placés avec les cases libres du niveau 1** (0x2D29 appelé depuis 0x325E…0x34EA,
sûr). Sur leur propre niveau, ils peuvent se trouver dans un mur ou un pilier scellé. Morgoth
(niveau 15, porteur du second Silmaril) ou Sauron (porteur de l'Anneau) peuvent ainsi être
**inaccessibles au corps à corps**. Si le Silmaril du sol a été perdu (vol, destruction par une
baguette de démolition ou de construction), la sortie ne peut plus apparaître : partie
infaisable.

**B3 — Passe-muraille sans bornes** (0xE8AD, 0xE96E, sûr). Les segments de bordure (`─` en
ligne 1 ou 23, `│` en colonne 1 ou 79) sont dans MUR, donc franchissables : le joueur peut
sortir de la carte (ligne 0, colonne 0…). Les index deviennent négatifs : on lit le bloc mémoire
précédent, et la carte des monstres déborde sur les pointeurs de cartes en `ds:0x04..0x43`.
À la fin de l'effet, le joueur peut aussi rester **sur un pilier scellé** ou hors de la carte.

**B4 — La baguette de démolition ouvre la bordure** (0xB06B, sûr) : mêmes conséquences que B3,
sans même avoir besoin du passe-muraille.

**B5 — La sortie cachée du niveau 1 est stockée comme sol libre** (0x1A60, sûr). Sans Silmaril,
la case de sortie vaut `' '` dans la carte : `case_libre_proche` et `position_libre` peuvent y
déposer le butin d'un monstre ou un objet lancé. Au retour avec le Silmaril, `entrer_niveau`
écrit `∩` puis réécrit l'objet par-dessus : la sortie ne se voit pas et `>` est refusé. Ramasser
l'objet remet `' '` : la sortie disparaît jusqu'à la prochaine entrée dans le niveau 1. Ce n'est
pas fatal, mais le joueur croit la partie bloquée.

### 5.3 Correction proposée (même style de labyrinthe)

Garder intact l'algorithme de Kruskal, les salles et les tirages. Ajouter :

1. **Invariant de génération, vérifié en test** : un parcours en largeur depuis l'escalier de
   montée atteint l'escalier de descente, et tout objet, piège et monstre posé. Il doit toujours
   passer. Le garder comme test de propriété sur 10 000 graines, avec une régénération défensive
   en cas d'échec.
2. **Atterrissage après une chute (B1)** : si (y, x) n'est pas une salle libre du nouveau niveau,
   prendre la salle libre la plus proche par parcours en largeur (à défaut, une
   `position_libre` restreinte aux salles). Optionnel : limiter le tirage des trappes aux salles
   (paire, paire) pour garder le « même endroit ».
3. **Uniques (B2)** : tirer leur position **à la génération de leur niveau**, avec
   `position_libre(leur niveau)` restreinte aux salles. Dans le remaster, `position_libre(n)`
   doit consulter la carte des monstres **du niveau n**.
4. **Passe-muraille (B3)** : refuser toute cible hors de 2..22 × 2..78 (la bordure reste
   infranchissable). À la fin de l'effet, si le joueur est sur un caractère de MUR, l'éjecter vers
   la salle libre la plus proche.
5. **Démolition (B4)** : refuser les cases de bordure (ligne 1 ou 23, colonne 1 ou 79).
6. **Sortie (B5)** : garder `∩` en permanence dans la carte et ne la masquer qu'à
   l'affichage. Exiger le Silmaril dans la commande `>` au niveau 1 (« on ne peut pas remonter
   par là » sinon). Plus aucun placement ne pourra la recouvrir.

---

## 6. Bugs (récapitulatif)

**Corrigés dans le remaster** : B1, B2, B3, B4, B5, B6, B8, B9, B10, B12 (détail et tests dans [`bugs-corriges.md`](../bugs-corriges.md)).

| N° | Gravité | Description | Correction |
|---|---|---|---|
| B1 | Haute | Chute à coordonnées identiques : on peut être emmuré dans un pilier. | **Corrigé** : atterrissage sur la salle libre la plus proche (§5.3-2). |
| B2 | Haute | Uniques positionnés sur la carte du niveau 1, donc parfois dans un mur de leur niveau. | §5.3-3 |
| B3 | Haute | Passe-muraille sans bornes : sortie de la carte, accès mémoire hors tableau, emmurement à la fin de l'effet. | §5.3-4 |
| B4 | Haute | La démolition ouvre la bordure extérieure. | §5.3-5 |
| B5 | Moyenne | La sortie cachée du niveau 1 peut être recouverte par un objet. | **Corrigé** : la carte ne porte que le terrain ; la sortie est masquée à l'affichage (§5.3-6). |
| B6 | Moyenne | Convocation (0x7923) : si `apparition` ne crée rien, c'est la tête de liste existante (éventuellement un unique lointain) qui est téléportée près du joueur. La boucle « tant qu'un monstre occupe la case » peut osciller sans fin entre deux cases occupées (hypothèse). | Ne déplacer que le monstre effectivement créé ; borner la recherche. |
| B7 | Basse | `position_libre(n)` teste la carte des monstres du niveau courant, pas celle de n. | Carte des monstres par niveau. |
| B8 | Basse | Les escaliers ne sont jamais tirés en ligne 22 ni en colonne 78 (`Random(10)`, `Random(38)` au lieu de 11 et 39). | **Corrigé** dans le remaster : `Random(11)`, `Random(39)`. |
| B9 | Basse | Placement initial du joueur sans aucun test (objet, eau, trappe, sortie). | **Corrigé** : nouveau tirage jusqu'à une salle de sol libre. |
| B10 | Basse | `pres_du_joueur` lit la carte avant de tester les bornes (lecture hors tableau, sans écriture). Elle boucle sans fin s'il n'y a aucune case libre dans l'anneau de 4 à 8 cases. | Tester les bornes d'abord ; essais bornés. |
| B11 | Basse | Mode sorcier : `<` au niveau 15 mène au niveau 16, hors des tableaux. | Borne `niv ≤ 15`. |
| B12 | Cosmétique | La construction écrit `│` sur un pilier. | `┼` sur (impair, impair). |

---

## 7. À vérifier en jeu (DOSBox)

1. Fréquence des grandes salles selon le niveau (attendu : environ 93 % au niveau 1, aucune au 15).
2. Au niveau 1, sans Silmaril, la case de sortie est invisible et `>` y est refusé.
3. Après une chute, la position écran est la même sur le niveau suivant (B1).
4. Un niveau tout juste atteint ne contient aucun monstre ordinaire, et les apparitions se font
   à au moins 4 cases sur chaque axe.
5. Avec le passe-muraille près de la bordure : peut-on sortir du cadre (B3) ?
6. Facteur de PV après une chute (0,7 avec Trunc, puis +1 ?).
7. Sens exact des tests `RandomReel < seuil` (salle : 1 − niv/15 ; apparition : f/100).
8. Sauron déguisé : il apparaît sous l'apparence d'un monstre ordinaire aux niveaux 10 à 12,
   et le message « Eh! Mais c'est Sauron ! » s'affiche à la révélation.
9. Présence d'un Silmaril au sol du niveau 15 en plus de celui de Morgoth.

## 8. Points ouverts

- Les fichiers `LABY.000`, `LABY.001` et `LABY.002` du dossier du jeu contiennent du code 8086
  qui ne figure pas dans `MORIA4.COM` (il dessine des traits `─ ┴ ┬ ┼ │ ├ ┤ ┌ ┐ └ ┘`). Ils ne sont ouverts
  nulle part dans le programme principal : ce sont probablement des restes de développement
  (hypothèse, non analysés).
- Le rôle des mots `+0x723/+0x725` du bloc de carte, et des objets n° 5, 11, 14 et 18 testés par
  0x6D5 (sens donné ci-dessus probable), relèvent de la fiche des objets.
