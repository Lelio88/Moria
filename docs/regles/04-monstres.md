# 04 — Monstres

Règles du sous-système « monstres » de MORIA4.COM v4.1.1, extraites du code machine
(`_outils/desasm/principal.asm`). Chaque règle porte l'adresse qui la prouve et un niveau
de confiance : **sûr** (lu instruction par instruction), **probable** (lecture sûre, sens
déduit), **hypothèse**.

Conventions : `Random(n)` = 0..n−1 (unité System 0x1162) ; `Alea()` = réel dans [0,1[
(0x1178). Les constantes réelles Turbo Pascal (format 6 octets) sont données en décimal
(ex. `cx=0x9980 si=0x9999 di=0x1999` = 0,6). Coordonnées : `x` = ligne 2..22, `y` =
colonne 2..78 (`+0x1c` / `+0x1e`).

Variables globales repérées (ds) : `e52d` niveau du donjon ; `b86c/b86e` position du
joueur ; `b870/b872` PV / PV max ; `b874/b876` force / force max ; `b878` dextérité ;
`b87a` intelligence ; `b880` CA ; `b882` dégâts de l'arme ; `b886` points d'expérience ;
`b888` niveau d'expérience ; `b892` compteur de nourriture ; `b934+4k` anneaux portés
(k = 1..`b936`) ; `b898+4k` amulettes spéciales par sous-type k (k=2 « de monstres »,
7 « vulnérabilité », 8 « antimagie », 9 « expérience ») ; `b884` valeur (+9) de l'amulette
portée (**probable**). Sous-types d'anneau (0-based dans la liste des noms du .DON,
**sûr** par recoupement de 9 usages) : 1 protéger armure, 2 conserver force, 3 ralentir
digestion, 4 augmentation des dégâts, 6 invisibilité, 7 protection, 11 de monstres,
13 anti-feu, 15 résurrection, 18 lévitation, 19 faiblesse. Armes (1-based) : 2 dague,
9 épée elfique, 10 hache, 13 dague elfique, 14 épée de glace, 15 épée vampirique.

## 1. Table des types (ds:0xafe9 + i·0x2a, i = 1..35)

Disposition d'une fiche : nom (string[15]) à +0, symbole à +0x10, 11 entiers à
+0x11..+0x25, booléens à +0x27/+0x28/+0x29. Fréquences en ds:(−0x546d)+i·32+niv·2.

### 1.1 Sens des champs (prouvé)

La création d'un monstre vivant (0x2d29) recopie chaque champ dans l'enregistrement
vivant ; le sens vient des procédures qui lisent ensuite ces copies.

| Ordre .DON | Fiche | Vivant | Nom retenu | Preuve (lecture) | Confiance |
|---|---|---|---|---|---|
| 1 | +0x15 | +0x0a | **PV initiaux** (PV courants) | attaque joueur 0x8c7e `PV −= dégâts`, mort si PV < 1 (0x8ccc) ; XP 0x1dce lit la valeur de la fiche | sûr |
| 2 | +0x17 | +0x0c | **Défense** (esquive) | toucher du joueur 0x863f : `− mon.+0x0c` ; XP 0x1d8c | sûr |
| 3 | +0x13 | +0x08 | **Niveau** (attaque et défense) | toucher du monstre 0x7efa `+ mon.+0x08` ; toucher du joueur 0x8638 `− mon.+0x08` ; baguette d'absorption 0xaf81 | sûr |
| 4 | +0x19 | +0x0e | **Nombre de dés** de dégâts | boucle k = 1..+0x0e en 0x7fe3 | sûr |
| 5 | +0x1b | +0x10 | **Faces** des dés | `PV −= 1 + Random(+0x10)` en 0x7ffd | sûr |
| 6 | +0x11 | +0x06 | XP de la fiche — **jamais utilisée** : écrasée par la formule 0x1d47 à la mort | 0x1f7a | sûr |
| 7 | +0x1f | +0x14 | **Dé d'attaque** (bonus aléatoire de toucher) | `Random(+0x14)` en 0x7ee5 | sûr |
| 8 | +0x1d | +0x12 | **Creusement** des murs | `Random(+0x12 + 1) = 9` en 0xda66 | sûr |
| 9 | +0x21 | +0x16 | **Chance de porter un objet** (1 sur n) | `Random(+0x16) = 0` en 0x2f93 | sûr |
| 10 | +0x23 | +0x18 | **Catégorie de l'objet porté** | passée à 0x26cf (générateur d'objet) en 0x2fad | sûr |
| 11 | +0x25 | +0x1a | **Passe-muraille** | `Random(+0x1a + 1) = 6` en 0xd95b | sûr |
| b1 | +0x27 | +0x27 | **Invisible** | non dessiné (0xdd24, 0xdf17) | sûr |
| b2 | +0x28 | +0x28 | **Endormi** (immobile tant qu'on ne le réveille pas) | 0xe403 saute le tour ; baguette assoupissante le met à 1 (0xae47) ; un coup le remet à 0 (0x86be) | sûr |
| b3 | +0x29 | +0x29 | **Unique** | exclu des tirages aléatoires (0x329f, 0xab76, 0xaf2f), effets de baguette réduits | sûr |

Les hypothèses de `retro-ingenierie.md` sont donc corrigées : le champ 2 n'est pas le
niveau mais la défense ; le champ 3 n'est pas les dégâts mais le niveau ; les dégâts sont
`champ4 d champ5` ; il n'y a **pas de champ « vitesse »** ; le champ 6 (XP) est mort ;
le champ 8 n'est pas le sommeil mais le creusement ; 9/10 décrivent l'objet porté ;
le 11e champ (« magie ») est le passe-muraille ; le 2e booléen est « endormi », pas
« immobile ».

Seuils : creuser exige champ 8 ≥ 9 (probabilité 1/(f+1) à chaque tentative), traverser
un mur exige champ 11 ≥ 6 (1/(f+1)). Avec 0 la tentative échoue toujours.

### 1.2 Les 35 monstres

Catégories d'objet (octet `kind`) : 0 or, 1 nourriture (probable), 2 potion, 3 parchemin,
4 anneau, 5 baguette, 6 armure, 7 arme, 8 Silmaril. Entre parenthèses : valeur présente
mais inutilisée (chance nulle).

| # | Sym | Nom | PV (+0x0a) | Défense (+0x0c) | Niveau (+0x08) | Dégâts (nDf) | Dé d'attaque (+0x14) | XP DON (+0x06, écrasé) | Creuse (+0x12) | Objet 1/n (+0x16) | Type obj. (+0x18) | Passe-muraille (+0x1a) | Inv. | Endormi | Unique | Fréquences niv 1→15 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | `a` (0x61) | Air | 50 | 6 | 8 | 3d4 | 18 | 28 | — | — | — | 13 | oui |  |  | 0 0 0 0 0 0 2 4 5 5 2 0 0 0 0 |
| 2 | `A` (0x41) | Araignée | 5 | 2 | 1 | 1d2 | 12 | 1 | — | — | — | — |  |  |  | 20 18 12 8 4 0 0 0 0 0 0 0 0 0 0 |
| 3 | `B` (0x42) | Balrog | 140 | 9 | 11 | 8d5 | 18 | 40 | 60 | 3 | 7 | — |  |  |  | 0 0 0 0 0 0 0 0 0 0 0 2 4 4 6 |
| 4 | `C` (0x43) | Chauve Souris | 5 | 4 | 3 | 1d4 | 15 | 1 | — | — | — | — |  |  |  | 10 10 10 8 6 2 0 0 0 0 0 0 0 0 0 |
| 5 | `Γ` (0xe2) | Crébain | 15 | 4 | 5 | 3d3 | 17 | 3 | — | — | — | — |  |  |  | 0 3 9 12 5 0 0 0 0 0 0 0 0 0 0 |
| 6 | `D` (0x44) | Dragon | 90 | 9 | 9 | 10d3 | 13 | 25 | — | 6 | 3 | — |  |  |  | 0 0 0 0 0 0 1 1 2 4 2 0 0 0 0 |
| 7 | `Æ` (0x92) | Dragon Ailé | 100 | 9 | 10 | 8d4 | 16 | 30 | — | 10 | 5 | — |  |  |  | 0 0 0 0 0 0 0 0 0 2 2 4 4 5 5 |
| 8 | `E` (0x45) | oEil | 10 | 6 | 5 | 0d0 | 15 | 5 | — | 20 | 0 | — |  | oui |  | 2 2 4 6 7 4 4 4 4 4 4 4 4 0 0 |
| 9 | `F` (0x46) | Fée | 30 | 6 | 6 | 0d0 | 20 | 20 | — | — | — | — |  |  |  | 0 0 0 0 0 1 2 3 3 4 4 3 3 2 1 |
| 10 | `G` (0x47) | Galgal | 30 | 6 | 7 | 6d2 | 15 | 10 | — | 15 | 6 | — |  |  |  | 0 0 0 0 1 3 6 8 10 6 4 2 0 0 0 |
| 11 | `g` (0x67) | Gobelin | 12 | 3 | 4 | 4d2 | 12 | 3 | — | 10 | 1 | — |  |  |  | 2 4 8 17 14 12 6 2 0 0 0 0 0 0 0 |
| 12 | `H` (0x48) | Huorn | 50 | 7 | 8 | 10d2 | 18 | 15 | 80 | 4 | 2 | — |  | oui |  | 0 0 0 1 3 4 5 5 4 0 0 0 0 0 0 |
| 13 | `L` (0x4c) | Loup | 10 | 3 | 3 | 2d3 | 14 | 2 | — | — | — | — |  |  |  | 5 10 20 12 10 8 4 2 0 0 0 0 0 0 0 |
| 14 | `£` (0x9c) | Loup Garou | 40 | 6 | 8 | 3d4 | 18 | 10 | — | — | — | — |  |  |  | 0 0 0 0 0 2 4 4 2 2 0 0 0 0 0 |
| 15 | `M` (0x4d) | Mewlip | 20 | 6 | 7 | 1d5 | 13 | 4 | — | 10 | 5 | — |  |  |  | 0 0 0 1 1 2 4 8 9 8 8 8 5 4 4 |
| 16 | `µ` (0xe6) | Moricaud | 26 | 5 | 6 | 4d4 | 15 | 6 | — | — | — | — |  |  |  | 0 0 1 4 8 12 8 0 0 0 0 0 0 0 0 |
| 17 | `N` (0x4e) | Nazgûl | 110 | 6 | 10 | 6d5 | 18 | 35 | 60 | 3 | 6 | — |  |  |  | 0 0 0 0 0 0 0 1 2 4 6 4 3 2 2 |
| 18 | `₧` (0x9e) | Oliphant | 120 | 7 | 10 | 6d6 | 17 | 35 | 70 | 4 | 3 | — |  |  |  | 0 0 0 0 0 0 0 0 0 1 2 4 5 6 6 |
| 19 | `O` (0x4f) | Orc | 16 | 4 | 5 | 3d4 | 13 | 5 | — | — | — | — |  |  |  | 0 4 6 10 12 12 10 8 6 0 0 0 0 0 0 |
| 20 | `R` (0x52) | Rat | 17 | 1 | 5 | 1d2 | 15 | 1 | — | — | — | — |  |  |  | 10 10 10 10 10 10 10 10 10 10 10 10 10 10 10 |
| 21 | `S` (0x53) | Serpent | 10 | 2 | 2 | 1d3 | 12 | 2 | — | — | — | — |  |  |  | 15 20 15 15 10 8 6 4 0 0 0 0 0 0 0 |
| 22 | `s` (0x73) | Succube | 80 | 9 | 11 | 5d5 | 16 | 30 | — | 4 | 2 | — |  |  |  | 0 0 0 0 0 0 0 0 0 0 0 1 3 5 5 |
| 23 | `T` (0x54) | Troll | 50 | 7 | 7 | 10d2 | 13 | 10 | — | 7 | 2 | — |  |  |  | 0 0 0 0 2 3 5 7 5 2 2 2 0 0 0 |
| 24 | `U` (0x55) | Uruk-haï | 25 | 4 | 6 | 3d5 | 15 | 6 | — | — | — | — |  |  |  | 0 0 2 4 9 15 16 10 10 10 10 10 10 10 10 |
| 25 | `v` (0x76) | Variag | 23 | 4 | 5 | 2d8 | 14 | 6 | — | — | — | — |  |  |  | 0 1 2 6 10 7 0 0 0 0 0 0 0 0 0 |
| 26 | `V` (0x56) | Voleur | 30 | 6 | 6 | 0d0 | 20 | 20 | — | — | — | — |  |  |  | 0 0 0 0 0 3 4 5 5 6 6 5 5 4 3 |
| 27 | `W` (0x57) | Wharg | 30 | 5 | 7 | 2d7 | 14 | 7 | — | — | — | — |  |  |  | 0 0 1 3 9 11 13 10 8 4 2 0 0 0 0 |
| 28 | `w` (0x77) | Woose | 50 | 4 | 9 | 4d6 | 19 | 15 | — | — | — | — |  |  |  | 0 0 0 0 1 3 5 7 4 0 0 0 0 0 0 |
| 29 | `L` (0x4c) | Carcharoth | 120 | 9 | 10 | 9d3 | 19 | 30 | 40 | — | — | — |  |  | oui | — |
| 30 | `D` (0x44) | Glaurung | 150 | 10 | 13 | 15d3 | 22 | 70 | 35 | — | — | — |  |  | oui | — |
| 31 | `Φ` (0xe8) | Ungoliant | 195 | 11 | 15 | 10d7 | 27 | 150 | 30 | — | — | — |  |  | oui | — |
| 32 | `Σ` (0xe4) | Saroumane | 150 | 7 | 11 | 4d5 | 28 | 50 | — | — | — | 25 |  |  | oui | — |
| 33 | `X` (0x58) | Le Guetteur | 200 | 12 | 14 | 15d2 | 24 | 190 | — | — | — | — |  | oui | oui | — |
| 34 | `☺` (0x01) | Sauron | 180 | 11 | 12 | 10d6 | 25 | 100 | 50 | — | — | 20 |  |  | oui | — |
| 35 | `Ω` (0xea) | Morgoth | 210 | 12 | 17 | 10d10 | 30 | 200 | 40 | — | — | 15 |  |  | oui | — |

Remarques sur la table :
- Les fréquences sont des **pourcentages par passage de génération** (§3). Les sept
  uniques (29..35) et Le Guetteur ont des fréquences nulles : ils ne naissent que par le
  code d'initialisation (§3.3) — et Le Guetteur jamais (§6, bug B1).
- Carcharoth partage le symbole `L` du Loup et Glaurung le `D` du Dragon : toutes les
  règles codées sur le symbole s'appliquent à eux (Glaurung souffle, évapore l'eau, etc.).
- L'Œil (`E`) peut porter de l'or (1 chance sur 20).

## 2. Le monstre vivant

### 2.1 Enregistrement (0x36 = 54 octets, alloué par 0x556)

Pool : les enregistrements libérés vont dans une liste libre (ds:0xaba7) réutilisée par
0x556 ; sinon `GetMem(0x36)`. Initialisation en 0x2d29 (**sûr**) :

| Offset | Type | Contenu | Valeur initiale |
|---|---|---|---|
| +0x00 | char | symbole réel | fiche +0x10 |
| +0x01 | char | symbole **affiché** | = symbole réel (déguisement, hallucination, baguette d'illusion le changent) |
| +0x02 | int | type réel (1..35) | i |
| +0x04 | int | type **apparent** (nom affiché) | i |
| +0x06 | int | XP (recalculée à la mort) | champ 6 |
| +0x08 | int | niveau | champ 3 (+ correctif Balrog/Oliphant ci-dessous) |
| +0x0a | int | PV courants | champ 1 |
| +0x0c | int | défense | champ 2 |
| +0x0e | int | nombre de dés | champ 4 |
| +0x10 | int | faces | champ 5 |
| +0x12 | int | creusement | champ 8 |
| +0x14 | int | dé d'attaque | champ 7 (+ correctif) |
| +0x16 / +0x18 | int | chance / catégorie d'objet | champs 9 / 10 |
| +0x1a | int | passe-muraille | champ 11 |
| +0x1c / +0x1e | int | position x / y | 0x2363 (case libre) puis repositionnée par l'appelant |
| +0x20 | int | minuterie (accéléré/ralenti, fuite de Morgoth) | 0 ; Œil : −1 |
| +0x22 | bool | « fuite » ; pour `E`/`H` : « réveillé » | 0 |
| +0x23 | bool | était affiché au dernier déplacement (copie de ds:b8f8) | 0 |
| +0x24 | bool | accéléré | 0 ; Œil : 1 |
| +0x25 | bool | ralenti | 0 |
| +0x26 | bool | bascule une action sur deux | 0 |
| +0x27 / +0x28 / +0x29 | bool | invisible / endormi / unique | booléens de la fiche |
| +0x2a | int | paralysie (tours restants) | 0 |
| +0x2c | int | diviseur d'XP (1 + nombre de coups de baguette reçus) | 1 |
| +0x2e | ptr | objet porté | nil, ou objet généré si `Random(+0x16) = 0` (0x2f85) |
| +0x32 | ptr | suivant dans la liste du niveau | nil |

Correctif Balrog/Oliphant (0x2e25, **sûr**) : si le symbole est `B` ou `₧` et que
`niveau + déAttaque < nivXP + CA + 5`, alors `niveau += 1` et
`déAttaque = nivXP + CA + 6 − niveau` (garantit qu'ils peuvent toucher un joueur très
protégé). `nivXP` = ds:b888, `CA` = ds:b880, valeurs au moment de la création.

### 2.2 Listes, compteurs, carte

- Une liste chaînée par niveau : tête en ds:0xab67 + niv·4 (niv 1..15) (**sûr**).
- `nbMonstres[niv]` en ds:0x797d + 2·niv (**sûr**) ; `nbFixes[niv]` (Œils et Huorns) en
  ds:0x799b + 2·niv (**sûr**).
- Couche « monstres » de l'écran : tableau ds:(x·79 + y − 0x0c) qui contient le symbole
  affiché ; reconstruite à l'entrée dans un niveau (0x1a1a). La couche terrain du niveau
  est le tableau lointain pointé par ds:(4 + niv·4), indice `x·79 + y − 0x50`.
- Les niveaux sont **persistants** : en quittant un niveau (0x20dd), chaque monstre
  reprend son vrai symbole et son vrai type (fin des hallucinations), **sauf Sauron**
  qui garde son déguisement ; les monstres restent figés jusqu'au retour.

### 2.3 Nombre maximal

Il n'y a pas de plafond d'allocation ; seule la génération s'arrête quand
`nbMonstres[niv] ≥ 25` (0x355a). Les uniques sont posés hors de ce contrôle, la
création forcée par parchemin passe par la même génération (donc plafonnée).

## 3. Apparition des monstres

### 3.1 Passage de génération (0x3544, **sûr**)

```
pour i = 1 à 28 :                            // jamais les uniques 29..35
    si nbMonstres[niv] ≥ 25 : arrêter
    f = fréquence[i][niv] ; si f = 0 : suivant
    si anneau « de monstres » (11) porté : f = 2·f
    si Alea() < f/100 :                     // un seul exemplaire par type et par passage
        créer i ; position = 0x23da ; l'ajouter en tête de liste ; nbMonstres++
        si symbole ∈ {E, H} : nbFixes++
```

Position (0x23da) : `x = joueur.x ± (4 + Random(5))`, `y = joueur.y ± (4 + Random(5))`,
signes tirés indépendamment (`Alea() − 0,5` divisé par sa valeur absolue) ; recommencer
tant que la case n'est pas un sol vide (terrain ' ' et pas de monstre) ou sort de
x 2..22 / y 2..78. Ordre des tirages : signe x, Random(5) x, signe y, Random(5) y.

### 3.2 Fréquence (0xf65b, **sûr**)

À chaque tour du joueur, **avant** la digestion : si `nourriture mod 20 = 0`
(ds:b892), un passage ; et si l'anneau « de monstres » ou l'amulette « de monstres »
est porté, trois passages de plus. La nourriture baisse normalement de 1 par tour,
d'où « un passage tous les 20 tours » ; mais l'anneau « ralentir digestion » (le
compteur ne bouge pas 1 tour sur 4) répète la génération, et l'amulette « de faim »
(compteur arrondi au pair puis −2) la déclenche tous les 10 tours (voir B9).

Aucune génération n'a lieu en entrant dans un niveau : un niveau neuf n'a que ses
uniques, et se peuple au rythme ci-dessus tant que le joueur y est.

### 3.3 Uniques, posés à l'initialisation (0x48b7, **sûr**)

Ordre : Silmaril (objet catégorie 8) au niveau 15 ; puis

| Proc. | Monstre | Niveau | Particularité |
|---|---|---|---|
| 0x325e | Sauron (34) | 10 + Random(3) | déguisé (§5.2) ; reçoit l'Anneau |
| 0x3408 | Ungoliant (31) | 14 | |
| 0x3442 | Carcharoth (29) | 8 + Random(2) | |
| 0x3486 | Glaurung (30) | 12 + Random(2) | |
| 0x34ea | Saroumane (32) | 10 | |
| 0x33a1 | Morgoth (35) | 15 | porte un Silmaril (objet catégorie 8, sous-type 0) |

Le Guetteur (33) n'est créé nulle part (aucun appel de 0x2d29 avec 33 ; fréquences
nulles). Le manuel place le Silmaril au niveau 12 : dans la v4.1.1 il est au niveau 15
(au sol) et sur Morgoth.

### 3.4 Invocation (0x7923)

Parchemin « invoquer un monstre » et sort de Saroumane : un passage de génération, puis
le monstre en **tête** de liste est déplacé à côté du joueur (0x491d : premier sol libre
en glissant dans les directions 1..4, sinon case libre au hasard), en recommençant tant
que la case est occupée par un monstre. Voir B4.

## 4. Intelligence (boucle 0xe193, une fois par tour du joueur)

Le joueur ralenti (potion ralentissante) subit deux boucles par tour (0xf789). Parcours
de la liste du niveau courant, monstre par monstre :

1. Si `nbFixes[niv] > 9` au début de la boucle : tous les `E`/`H` du niveau se
   réveillent (+0x22 = 1, +0x28 = 0), gagnent 1 niveau, et `nbFixes = 4` (0x76a4).
2. **Régénération** des uniques (0xe1d5) :
   - Morgoth : `PV += 1` si PV < 500 ; `Random(65) = 0` → pose sous lui le glyphe
     ds:0x0003 (piège caché, **probable**).
   - Ungoliant : si PV < 350 et `Alea() > 0,2` → PV + 1.
   - Sauron : si PV < 150 et `Alea() > 0,97` → PV + 1.
   - Saroumane : si PV < 100 et `Alea() > 0,5` → PV + 1 ; `Random(70) = 0` → piège.
3. `+0x2a > 0` → décrémenter (paralysie).
4. **Joueur invisible** (anneau 6 ou potion d'invisibilité) : uniques, `N` et `E`
   agissent ; `F` et `a` agissent si `Alea() > 0,6` (40 %) ; `B`, `D`, `Æ` si
   `Alea() > 0,4` (60 %) ; tous les autres **perdent leur tour**. (Le test « B/D/Æ » ne
   s'applique qu'après l'échec du test F/a, d'où ces valeurs.)
5. Joueur gazéifié (potion) : aucun monstre n'agit.
6. Endormi (+0x28) et pas `H`/`X` → tour perdu. Paralysé (+0x2a ≠ 0) → tour perdu.
7. Ralenti : si +0x26 est vrai, le remettre à faux et passer (une action sur deux).
8. **Choix du pas** : `dx = signe(joueur.x − x)`, `dy = signe(joueur.y − y)`.
   - `C` (Chauve-souris) et `a` (Air) : si `Alea() > 0,5`, pas aléatoire
     `(Random(3)−1, Random(3)−1)`.
   - Morgoth en fuite : décrémente sa minuterie, **ne bouge pas** ; fin de fuite quand
     elle devient négative.
   - `E`/`H` : si `H` endormi, orthogonalement adjacent au joueur et que le joueur tient
     ou porte une hache (0x1cd1) → réveillé. Puis s'il est éveillé (+0x28 = 0) ou
     +0x22 → poursuite ; sinon rien.
   - autre monstre en fuite (+0x22) → pas opposé `(−dx, −dy)` ; sinon poursuite.
9. **Déplacement** (0xdc2b → 0xdb14) : l'axe où l'écart au joueur est le plus grand est
   essayé d'abord (à égalité : l'axe y), puis l'autre. Une case est accessible
   (0xd873) si : sol non-mur sans monstre ; ou mur et `Random(passe+1) = 6` ; ou c'est
   la case du joueur ; et dans x 2..22, y 2..78. Sinon, si c'est un mur et que
   `Random(creuse+1) = 9`, le mur est **détruit** (terrain ' ') et la case est prise.
   Si aucun axe ne marche et `Alea() > 0,3`, un pas aléatoire est retenté une fois.
10. Si la case visée est celle du joueur → **attaque** (§5.1). Lévitation (potion ou
    anneau 18) : `S`, `A`, `R`, `L`, `W`, `g` (ensemble ds:b80f) ne peuvent pas
    attaquer — donc Carcharoth non plus.
11. Après le pas : si le monstre n'a pas d'objet, est sur un objet (ensemble ds:b7cf
    `$ : ¡ = ⌂ ? ° / ☼`), a pour symbole `V F O g U T N D ☺ B` et `Alea() > 0,5` → il le
    ramasse.
12. Fin de tour du monstre : basculer +0x26 ; si accéléré ou ralenti, décrémenter
    +0x20 et annuler l'état à 0. **Eau** (`≈` sous lui) : `A`, `g`, `V` se noient
    (mort sans XP, objet perdu) ; `D`/`Æ` (et Glaurung) changent l'eau en sol ;
    `M`, `N`, `B`, Sauron, `s` souillent l'eau du niveau avec `Alea() > 0,1`
    (ds:0x796d[niv], effet sur la boisson du joueur, hors fiche).
13. Accéléré et +0x26 revenu à faux → le **même** monstre rejoue (deux actions par tour).

Vitesses : normale 1 action/tour ; accéléré 2 ; ralenti ½. L'Œil naît accéléré pour
65 535 tours (minuterie −1 qui décroît jusqu'à repasser par 0).

### 4.1 Immobiles

- **Œil (`E`)** : naît endormi et accéléré. Endormi, il est sauté entièrement (étape 6).
  Frappé, il se réveille et poursuit (2 pas par tour). Quand il touche, 4 fois sur 5 il
  paralyse le joueur et **se rendort** (§5.1).
- **Huorn (`H`)** : naît endormi ; se réveille si on le frappe, ou si le joueur passe à
  côté (4-voisinage) avec une hache. Quand il touche : « le Huorn vous tient »
  (ds:b919 = 1 ; le joueur ne peut plus se déplacer, 0xe96e msg 5) jusqu'à la mort du
  Huorn, une téléportation du joueur, ou la téléportation du Huorn par baguette.
- Parchemin « effrayer les monstres » : tous les monstres du niveau sauf Sauron fuient
  pour toujours (Morgoth : 5 + Random(6) tours) ; `E`/`H` sont réveillés (donc
  poursuivent) ; `nbFixes = 0` (0xc4a3).
- **Le Guetteur (`X`)** : code mort (B1). S'il existait : il ne se déplacerait que sur
  l'eau (`≈`, `~`) et ne s'éveillerait qu'au « niveau 0 » quand le joueur est dans l'eau.

### 4.2 Invisibles

L'Air naît invisible ; Sauron le devient (§5.2) ; la baguette d'invisibilité le rend
(0xab36). Un monstre invisible n'est jamais dessiné ; il attaque normalement ; il
reste dans la couche monstres (bloque le passage, se frappe en marchant dessus).

## 5. Combat et capacités spéciales

### 5.1 Attaque d'un monstre (0x7ebc, **sûr**)

```
t = Random(déAttaque) + niveau − nivXP − CA + 1
si parchemin de protection actif : t −= 8
t −= somme des bonus des anneaux de protection (0x84b(7))
si amulette de vulnérabilité : t += Random(5) + 1
si t ≤ 0 : « <nom> rate .. » ; fin
si Sauron déguisé : démasqué (§5.2)
« <nom> frappe.. » (« Ça » si aveugle)
répéter nbDés fois : PV −= 1 + Random(faces)
si PV < 1 :
    anneau de résurrection chargé (mains 1..4) ? sinon mort (cause = type réel)
    sinon PV = PVmax − 5 − Random(6) ; PVmax = PV ; force −2 ; force max −2 ;
          int −1 ; charge −1 ; fin
sinon effet du symbole :
```

| Symbole | Effet (après un coup réussi, joueur vivant) | Adresse |
|---|---|---|
| Ω Morgoth, Φ Ungoliant | annule l'accélération du joueur | 0x80e8 |
| M Mewlip | rouille de l'armure (0x7849 : sauf cuir, cuir renforcé, Mithril, ou si ds:b87c ≤ 1 ; armure protégée ou anneau 1 → rouille quand même si `Alea() > 0,85`) : CA −1, armure −1 | 0x80f4 |
| £ Loup Garou | `Alea() > 0,85` : dextérité −1, « Votre bras s'alourdit . » (sans plancher, B5) | 0x80fd |
| G Galgal | `Alea() ≤ 0,5` ; N Nazgûl : `Alea() ≤ 0,1` ; puis si anneau « conserver force », il faut encore `Alea() ≤ 0,1` : force −1, « Vous vous sentez affaibli. », mort si force < 0 (cause 101) | 0x8127 |
| ₧ Oliphant | `Alea() > 0,96` : int −1, « Vous vous sentez plus bête... », mort si int < 1 (cause 100) | 0x81b6 |
| s Succube | `Alea() > 0,7` : XP −(10 + Random(10)) ; si l'XP passe sous le palier du niveau, perte d'un niveau (0x77fe : niv −1 sauf au niveau 1, PVmax −(3 + Random(niv+6))) | 0x81f3 |
| E Œil | `r = Random(5)` ; si r ≤ 3 : l'Œil se rendort (+0x28 = 1, +0x22 = 0), joueur paralysé ; r = 3 : « Sauron a pris possession de votre volonté. », 100 + Random(50) tours ; r ≤ 2 : « L'Oeil de Sauron vous transperce l'ame. », 15 + Random(5) tours | 0x8241 |
| H Huorn | le joueur est tenu | 0x82a9 |
| F Fée | vol d'un objet (ci-dessous) | 0x82b5 |
| V Voleur | vol d'or (ci-dessous) | 0x8479 |

Aucun effet spécial pour : Air, Araignée, Balrog, Chauve-souris, Crébain, Dragon,
Dragon Ailé, Gobelin, Loup, Moricaud, Orc, Rat, Serpent, Troll, Uruk-haï, Variag,
Wharg, Woose, Carcharoth, Glaurung, Saroumane, Sauron, Le Guetteur (au corps à corps).

**Fée** (si l'inventaire n'est pas vide) : si une armure de Mithril est portée, avec
son drapeau +0x14 nul (probablement « non maudite »), et `Alea() > 0,65`, elle la prend ; sinon jusqu'à 10 essais : rang
`Random(nbObjets) + 1` compté en **quantités** (une pile de 13 flèches pèse 13), objet
retenu s'il est retirable (0x8bd). Succès : « Elle vous a volé <objet> ! » ; si c'est le
Silmaril, le joueur ne le possède plus. L'objet est **détruit** (0x15d3), la Fée
**disparaît** sans donner d'XP. Échec (10 essais) : rien, elle reste. Il n'y a ni
« bonne » ni « mauvaise » fée dans le code. Tuée : elle laisse un objet de catégorie
`1 + Random(5)` du niveau courant, posé près du joueur (0x4a27(0)).

**Voleur** : `somme = (15 + Random(11)) × niv` plafonnée à l'or du joueur ; or −= somme ;
si somme ≠ 0 : « Il vous a taxé votre or ! » (« On vous taxe votre or ! » si aveugle),
et le Voleur disparaît sans XP (l'or volé disparaît avec lui). Sans or, il reste et
continue. Tué : il laisse un tas d'or généré par 0x26cf(catégorie 0) au niveau courant,
près du joueur (0x4a27(1)).

### 5.2 Uniques

**Sauron** (☺, niveaux 10–12)
- Déguisé à la création : apparence = un type tiré parmi 1..35, non unique, symbole
  hors de `a E H` (0x3288).
- Démasqué dès qu'il frappe ou qu'on le frappe (0x7d66) : « Eh! Mais c'est Sauron ! »
  et **intelligence −5** — sauf si le joueur est aveugle ou hallucine (démasqué sans
  message ni pénalité).
- Porte l'Anneau (anneau 6 « invisibilité », charges 50 + Random(50), mémorisé en
  ds:0xabaf). Frappé quand PV < 40 avec l'Anneau : devient **invisible** et se
  téléporte au hasard sur le niveau (0x8880).
- Arme d'enchantement < 3 : chaque coup ne fait que 1.
- Régénère, souille l'eau, ramasse les objets, ignore « effrayer » et la baguette de
  téléportation (ensemble ds:b82f = {Ω, ☺}).
- Le manuel (« le regarder fait perdre des PV », « ressuscite ») ne correspond à rien :
  aucun code de résurrection ni de dégâts au regard. La perte réelle est l'intelligence.

**Morgoth** (Ω, niveau 15) : régénère jusqu'à 500 PV, pose des pièges, annule
l'accélération du joueur (qu'il frappe ou soit frappé), arme < +5 → coups à 2.
Silmaril : s'il est en fuite (seul le parchemin « effrayer » le permet) et frappé avec
une dague ou une dague elfique, il lâche le Silmaril aux pieds du joueur ; sinon il le
laisse à sa mort (objet porté). Frappé sans mourir : minuterie de fuite = 1.

**Saroumane** (Σ, niveau 10) : régénère jusqu'à 100, pose des pièges. Frappé :
`p = 0,3 − (b884 + antimagie)/20` ; si `Alea() < p` : son 200 ; si PV < 25, invoque
4 monstres (0x7923 ×4) et se téléporte ; sinon `Random(5)` : 0 confusion
(5 + Random(11) tours), 1 ralentissement (5 + Random(6)), 2 désorientation
(10 + Random(10), écran effacé), 3 cécité (5 + Random(6)), 4 amnésie (12 + Random(12),
carte du niveau oubliée). Arme < +4 → coups à 1.

**Ungoliant** (Φ, niveau 14) : régénère jusqu'à 350, annule l'accélération, arme < +5
→ coups à 2.

**Glaurung** (D, niveaux 12–13) : se comporte en Dragon (souffle, épée de glace,
eau, XP ×1,5). **Carcharoth** (L, niveaux 8–9) : aucune règle propre ; ne peut pas
attaquer un joueur en lévitation.

### 5.3 Défense des monstres frappés par le joueur (0x8574 « moi_tape_mstr »)

```
dex = Dex (1 si 0) ; gantelets de dextérité +2 ; de maladresse −4 (min 1)
t = Random(dex) + nivXP [+ enchant. arme] − niveau − défense + 1
    (+3 avec épée elfique ou dague elfique)
si t ≤ 0 : « Vous ratez/loupez … » ; fin
mon.+0x28 = 0 (réveil) ; Sauron déguisé → démasqué
force = min(For, 25) (+2 gantelets de force)
dégâts = 1 + Random(dégâtsArme + 1 + nivXP·force div 10)   (0 si dégâtsArme < 0)
dégâts += anneaux « augmentation des dégâts » ; si < 0 : 1
```

Puis : Huorn frappé à la hache, `B`/`D`/`Æ` frappés à l'épée de glace → dégâts
doublés. **Souffle** (`D`, `Æ`, Glaurung) : après un coup du joueur, si
`Alea() > (b884 + antimagie)/20 + 0,7`, le dragon souffle : dégâts = `nbDés d faces`
(mêmes dés qu'au corps à corps), anneau anti-feu → `dégâts div 3 + 1`, mort possible
(cause = type), puis chaque potion ou parchemin de l'inventaire brûle avec 1 chance
sur 20 (0x7dab). Les dragons ne soufflent **jamais** de leur propre initiative.
Épée vampirique : 1 fois sur 4, le joueur regagne `dégâts div 2` (plafonné).
Mort si PV < 1 (`E`/`H` : nbFixes −1). Survivant : `E`/`H` réveillés,
Ungoliant/Morgoth minuterie = 1.

### 5.4 Mort d'un monstre et XP (0x79ea, 0x1d47, **sûr**)

Tué par le joueur : « Vous avez tué <nom apparent> » ; l'objet porté tombe près du
joueur ; Voleur → or, Fée → objet, Huorn → le joueur est libéré ; tableau de chasse
`ds:0xb9f5[type réel] += 1`. Mort sans XP (noyade, disparition) : l'objet porté est
perdu. Dans tous les cas : retiré de la liste, `nbMonstres −1`.

Formule d'XP (0x1d47 ; `niv` = nivXP ; entiers en `div`) :

```
A = (niv + 2) div 2
B = (mon.niveau + mon.défense) / (niv + 1 + Dex)
C = 2·PVfiche / (niv·For div 10 + 8)
D = ((niv − 1) div 2 + niv) / (mon.niveau + 1 + mon.déAttaque)
E = nbDés·(faces + 1)/2 ; si E < 1 : E = 70
F = 7,5·(niv − 1) + 12
L = ln A + 3·B·ln C − D·ln(F / E) ; si L > 10 : L = 10
xp = round(exp L) ; si 0 : 1
+10 si creusement > 9 ; +10 si passe-muraille > 6
+10 si symbole ∈ {G, H, £, M, N, ₧, s}
Fée, Voleur : xp = 20 ; D, Æ (et Glaurung) : xp += xp div 2 ; Œil : xp = 5
xp = xp div mon.+0x2c ; si 0 : 1
```

Puis (0x7b62) : amulette d'expérience → un cumul réel `ds:b88a += xp/5` ; `xp += trunc(cumul)` ;
plafond `xp ≤ (palier[niv] − palier[niv−1]) / 2` ; `exp += xp + trunc(cumul)` ;
`cumul −= trunc(cumul)` ; exp < 0 → 0 ; `exp ≥ palier[niv]` → niveau +1 (une fois).
Le champ XP du .DON et les valeurs du manuel sont sans effet.

### 5.5 Tableau de chasse (^T, 0x6a56)

Pour i = 1..35 dont le symbole n'est pas dans {Ω, ☺} et dont le compteur est > 0 : le
nombre puis le nom, au pluriel (« s » ajouté sauf `C` et `E` ; l'Œil s'écrit « Yeux »
s'il y en a plus d'un). Deux colonnes de 21 lignes (x = 1 puis 40). Sauron et Morgoth
sont traités à part en fin de procédure (chaînes « Sauron », « Morgoth » ; **probable**,
non lu en détail).

### 5.6 Baguettes sur un monstre (0xaa1d, pour mémoire)

Chaque coup de baguette fait `+0x2c += 1` (moins d'XP). 1 téléportation (sauf Ω/☺,
libère du Huorn) ; 16 invisibilité : téléporte **et** rend invisible ; 2 transmorphie
(non unique) ; 5 ralentissement (annule l'accélération sinon ralentit
10 + Random(10) tours, uniques 5 + Random(5)) ; 6 accélération (symétrique,
10 + Random(10)) ; 7 affaiblissement (PV div 5 + 1, uniques `trunc(PV·0,7) + 1` ;
coûte au joueur la moitié de ses PV) ; 8 effrayer (non unique : fuite) ; 12 combat
(PV −(10 + Random(nivXP + niv)), uniques −Random(11)) ; 14 assoupissante (non unique :
endormi) ; 15 paralysante (10 + Random(7) tours, uniques 2 + Random(3)) ;
18 renforcement (monstre +PV/2+1, joueur PV/2+1) ; 19 capricieuse ; 20 illusion ;
22 absorption (niveau −d, PV −d·(1 + Random(10)), d = 1 + Random(3), uniques 1).

## 6. Monstres du manuel absents

Le sphinx et le « naIn elfique » n'existent pas dans la v4.1.1 : aucune fiche dans
MORIA4.DON, aucun texte dans les 255 messages (« elfique » n'apparaît que dans les noms
d'armes), aucune comparaison de symbole hors de ceux de la table. **Sûr.**
Le Guetteur a une fiche mais aucune création (B1).

## 7. Bugs

**Corrigés dans le remaster** : B2, B3, B4, B5, B6, B7, B10, B12, B13, B14, B17, B18 (détail et tests dans [`bugs-corriges.md`](../bugs-corriges.md)).

| # | Gravité | Bug | Preuve | Correction proposée |
|---|---|---|---|---|
| B1 | MOYEN | **Le Guetteur n'apparaît jamais** : aucun appel de création, fréquences nulles ; son code de déplacement aquatique teste le niveau 0, qui n'existe pas. | appels de 0x2d29 ; 0xe565 | Le poser à l'initialisation (au bord d'une eau) et tester son niveau réel. |
| B2 | ÉLEVÉ | Dextérité négative (Loup Garou sans plancher) → `Random(Dex)` reçoit un mot négatif lu comme ~65 000 : le joueur touche presque toujours. | 0x80fd, 0x85c4 | Plancher dextérité à 1. |
| B3 | MOYEN | Seuils de mort incohérents : la mêlée tue à PV < 1, les baguettes de combat et d'absorption à PV < 0 ; un monstre à 0 PV survit. | 0x8ccc, 0xae1f, 0xafcc | Mort à PV ≤ 0 partout. |
| B4 | MOYEN | Invocation : si la génération n'ajoute rien (25 atteint, tirages ratés), c'est le monstre de tête **existant** qui est téléporté près du joueur. | 0x7923 | Ne déplacer que le monstre créé ; ne rien faire sinon. |
| B5 | BAS | Loup Garou, Succube : dextérité et XP peuvent devenir négatives sans contrôle immédiat. | 0x8116, 0x821b | Plancher à 0. |
| B6 | BAS | `nbFixes` n'est décrémenté que pour les morts en mêlée (pas baguettes, noyade, transmorphie) puis remis arbitrairement à 4 : l'éveil collectif des Œils/Huorns (> 9) se déclenche à tort. | 0x8cf9, 0x7724 | Recompter les `E`/`H` vivants. |
| B7 | BAS | Transmorphie incomplète : ne recopie ni creusement, dé d'attaque, objet, passe-muraille, ni les booléens invisible/unique, ni l'état accéléré de l'Œil. | 0xab56 | Recopier toute la fiche et réinitialiser les états. |
| B8 | BAS | Baguette d'invisibilité : téléporte aussi le monstre (partage la branche de la téléportation). | 0xaa8f | Séparer les deux effets (si non voulu). |
| B9 | BAS | Génération liée au compteur de nourriture : rythme faussé par l'anneau de digestion (répétitions) et l'amulette de faim (tous les 10 tours) ; manger décale la phase. | 0xf65b | Compteur de tours dédié. |
| B10 | BAS | Épée de glace contre Sauron : branche morte (Sauron est traité avant). | 0x8b58 | Fusionner. |
| B11 | BAS | Après la disparition d'une Fée ou d'un Voleur, la fin de tour (bascule +0x26, minuteries, test de l'eau) s'applique au monstre **suivant**, qui est ensuite traité normalement : une action de plus ou de moins pour un monstre accéléré/ralenti. | 0x7e29, 0xe64c | Sortir du traitement après une disparition. |
| B12 | BAS | Résurrection : les mains 1..4 sont lues sans test de pointeur nil (lecture, et écriture de la charge, à 0000:0009 si un octet de la table d'interruptions vaut 15). | 0x802f | Tester nil. |
| B13 | BAS | Position d'apparition : `(Alea() − 0,5) / |Alea() − 0,5|` divise par zéro si `Alea() = 0,5` exactement (erreur d'exécution 200, très improbable). | 0x23da | Tirer le signe avec `Random(2)`. |
| B14 | BAS | Morgoth « en fuite » reste immobile au lieu de fuir. | 0xe51b | Le faire fuir (pas opposé). |
| B15 | BAS | La Fée écrit le rang de l'objet tiré dans son champ « type apparent » (+0x04). Sans effet visible (elle disparaît aussitôt). | 0x8338 | Variable locale. |
| B17 | BAS | Amulette d'expérience comptée deux fois : `trunc(cumul)` est ajouté à l'XP du monstre puis de nouveau à l'XP du joueur. | 0x7bac, 0x7c3c | N'ajouter qu'une fois. |
| B18 | ÉLEVÉ | Morgoth et Saroumane posent un piège caché sous eux quelle que soit la case : un escalier peut disparaître sous Morgoth (niveau 15, plus de remontée). | 0xe1d5 | Ne poser le piège que sur du sol. |
| B16 | INFO | Perte de niveau (Succube) affichée « Vous vous sentez très maladroit. » (msg 50). | 0x7801 | Message dédié. |

## 8. À vérifier en jeu (DOSBox)

1. Un Rat tué au niveau d'XP 1 (For 16, Dex 14) donne bien 4 XP (formule §5.4).
2. Fréquence : sur un niveau donné, une vague tous les 20 tours de nourriture ; avec
   l'anneau « de monstres », vagues ×4 et fréquences doublées.
3. Sauron apparaît sous l'aspect d'un monstre ordinaire aux niveaux 10–12 ; le premier
   échange de coups affiche « Eh! Mais c'est Sauron ! » et retire 5 d'intelligence.
4. L'Œil ne bouge pas tant qu'on ne le frappe pas, puis poursuit à double vitesse et se
   rendort après avoir paralysé.
5. Huorn : réveil en passant à côté avec une hache dans le sac.
6. Les dragons ne soufflent qu'en réponse à un coup.
7. Joueur invisible : un Orc ne bouge plus du tout ; un Balrog agit ~60 % du temps.
8. Lévitation : un Loup adjacent n'attaque plus.
9. Glyphe posé par Morgoth/Saroumane (ds:0x0003) : vérifier que c'est un piège caché.
10. Confirmer le sens de ds:b884 (valeur de l'amulette portée) dans la probabilité de
    souffle et de sort de Saroumane.
