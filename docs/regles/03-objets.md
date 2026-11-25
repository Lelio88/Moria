# 03 — Objets (MORIA4.COM v4.1.1)

Fiche de rétro-ingénierie du sous-système **objets** : représentation, génération, apparences,
identification, effets exacts, commandes. Toutes les adresses sont celles de
`_outils/desasm/principal.asm` (segment 0) ou de `unite_f98.asm` (chargeur, 0xFE06…). Niveau de
confiance : **sûr** (lu instruction par instruction), **probable** (lecture claire mais une
routine du runtime ou un champ reste interprété), **hypothèse**.

Conventions : `R(n)` = `Random(n)` de Turbo Pascal (0..n-1) ; `Rr` = `Random` réel (0 ≤ x < 1).
Les constantes réelles 6 octets ont été décodées (0x7E…/0x4CCC = 0,2 ; 0x80/0x4000 = 0,75 ;
0x84/0x7000 = 15 ; etc.). Les opérations réelles du runtime : `0xca3` = +, `0xca9` = −,
`0xcb5` = ×, `0xcbb` = ÷, `0xcc5` = comparaison, `0xcc9` = entier→réel, `0xccd` = réel→entier
(troncature **probable**).

> Écart avec la commande : il y a **24 parchemins et 19 anneaux** (et non 23 / 20). Le
> compteur lu dans MORIA4.DON (ligne décodée 257) vaut `24, 24, 19, 22, 11, 15, 10` et les noms
> se répartissent ainsi ; « d'intelligence » est le 24ᵉ parchemin. **Il n'y a pas de cube de
> force** dans la v4.1.1 (le manuel le cite, mais aucune catégorie ni glyphe `æ` n'existe).

---

## 1. Représentation en mémoire

### 1.1 Catégories (octet `+0` de l'objet) — sûr

| Cat. | Objet | Glyphe (table ds:0xB9C6, init 0x10A91) | Poids (0x260C) |
|---|---|---|---|
| 0 | or (`$`), jamais dans le sac | `$` | 0 |
| 1 | nourriture (« ration alimentaire ») | `:` | 2 |
| 2 | potion | `¡` (0xAD) | 1 |
| 3 | parchemin | `?` | 1 |
| 4 | anneau | `°` (0xF8) | 1 |
| 5 | baguette | `/` | 2 |
| 6 | armure / heaume / cape / gantelets | `⌂` (0x7F) | types 1..6 : `type div 2 + 4` (4,5,5,6,6,7) ; 7..11 : 2 |
| 7 | arme | `=` | types 1,2,11,12,13 : 2 ; 3..7, 9, 14, 15 : 4 ; 8, 10 : 5 |
| 8 | amulette (gemme) ; **type 0 = Silmaril** | `☼` (0x0F) | 2 |

Le glyphe affiché est `table[cat+1]` (0x479). Les entrées 10 et 11 de la même chaîne (`∩` 0xEF,
`≈` 0xF7) servent aux escaliers / à l'eau, pas aux objets.

### 1.2 Enregistrement objet, 26 octets (New(0x1A) à 0x5EB) — sûr sauf mention

| Off. | Type | Sens |
|---|---|---|
| +0 | byte | catégorie |
| +1 | word | type (1..n ; 0 = Silmaril si cat 8) |
| +3 | word | quantité (piles : potions/parchemins de même type, rations, flèches de même lot) |
| +5 / +7 | word | ligne / colonne sur la carte |
| +9 | word | **valeur polyvalente** : +N (armes, armures, anneaux), charges (baguettes), montant (or), compte à rebours (amulette d'annulation, Anneau unique, lévitation…), « usage unique » (anneaux d'identification / résurrection = 1) |
| +0xB | word | poids (encombrement) |
| +0xD | longint | valeur marchande en pièces d'or (amulettes) |
| +0x11 | word | n° de lot (flèches) ; indice de gemme 1..10 (amulettes) |
| +0x13 | byte | « connu » : +N / charges / pouvoir de l'amulette visibles |
| +0x14 | byte | **maléfice** (ne peut s'ôter) ; pour une amulette : « valeur inconnue » |
| +0x15 | byte | armure protégée contre la rouille |
| +0x16 | far ptr | suivant (sac, sol d'un niveau, ou liste libre 0xABAB) |

Allocation 0x5D6 : réutilise la liste libre 0xABAB sinon `New` ; remet `suivant = nil` et
`quantité = 1`, **rien d'autre** (les autres champs gardent les valeurs de l'objet recyclé).
Libération 0x63C : chaînage en tête de la liste libre.

### 1.3 Sac, équipement, compteurs (globaux ds:) — sûr

| Adresse | Sens |
|---|---|
| 0xB91E | tête de la liste du sac, **triée par catégorie croissante** (insertion 0x9412) |
| 0xB8C2 | nombre de **lignes** du sac (lettres) |
| 0xB8C0 | nombre d'**objets** (unités, hors flèches d'un même lot) |
| 0xB8C8 + cat·4 (longint) | compteur par catégorie ; **cat 0 = or possédé** |
| 0xB8C4 | charge totale (somme des poids) |
| 0xB8C6 | capacité = `6 + 2·Force`, minimum 15 (0xD7C9) ; 38 au départ |
| 0xB922 | arme en main |
| 0xB926 / 0xB92A / 0xB92E / 0xB932 | armure de corps / heaume / gantelets / cape |
| 0xB934 + k·4, k = 1..nb_doigts | anneaux enfilés (doigt k) |
| 0xB936 | **nombre de doigts utilisables = 4** au départ (0x46A8) |
| 0xB894 + t·4, t = 0..10 | amulette de type t **portée dans le sac** (t = 0 : Silmaril) — les amulettes agissent dès qu'on les transporte |
| 0xB918 | « possède le Silmaril » |
| 0xB87C / 0xB87E | CA de l'armure / CA du heaume ; **CA affichée 0xB880 = B87C + B87E** |
| 0xB882 | bonus de dégâts de l'arme ; 0xB884 = +N de la cape |
| 0xABAF | pointeur sur l'Anneau unique (anneau d'invisibilité), un seul par partie |

Lettres : ligne k → `a`..`z` pour k ≤ 26, puis `A`, `B`… (`'@' + k − 26`). Saisie (0xD57D) :
touche > `` ` `` → `k = touche − 0x60`, sinon `k = touche − 0x40 + 26`. **Aucune limite de
nombre de lignes** : seule la charge limite le sac (« ... mais vous n'avez plus de place. »).

### 1.4 Tables d'identification (par type) — sûr

| Adresse | Sens |
|---|---|
| ds:0x9A5E + cat·24 + type | type identifié (cat 2..5) |
| ds:0x9ABE + cat·24 + type | type renommé par le joueur |
| ds:0x8A22 + cat·0x2B8 + type·29 | nom donné (string[28]) |
| ds:0x75FA + cat·0x2B8 + type·29 | vrai nom (MORIA4.DON) |
| ds:0xA337 + type·16 | couleur attribuée à la potion `type` |
| ds:0xA5E7 + type·16 | matière attribuée à l'anneau `type` |
| ds:0xA877 + type·16 | bois attribué à la baguette `type` |
| ds:0xAA77 + g·16 | gemme attribuée à l'indice g (amulettes) |
| ds:0x9EF2 + type·29 | titre (syllabes) du parchemin `type` |

### 1.5 Équipement de départ (0x477E) — sûr

1 ration ; **arc** (+0, connu, poids 2) ; **flèches** : lot n° 1, quantité `7 + R(14)` (7..20, et
non 13 fixe), +0, connues. Compteurs initialisés : lignes = 3, objets = 3, charge = 6,
nourriture = 1, **armures = 1, armes = 3** (voir Bug B6). Le compteur de lots 0xE533 part de 1.

---

## 2. Données de MORIA4.DON (chargeur 0xFE06…)

Ordre des blocs utiles ici (lignes du fichier décodé, numérotées depuis 0) :

- l.257 : 7 compteurs (cat 2..8), puis `T1[a][d]` (a = 1..3, d = 0..8) → ds:0x79D5 + d·0x30 + a·2.
- l.369–493 : 125 noms (`cat 2..8`).
- l.494 : 125 poids de génération → ds:0x9AED + cat·0x30 + type·2.
- l.495 (109 entiers) → table `P[cat][type] = (a, b)` à ds:0x9BDB + cat·0x60 + type·4 :
  `P[3].a` (24 parchemins), `P[5..7].a` (baguettes, armures, armes), `P[5].b` (baguettes),
  puis 15 entiers des armes rangés à ds:0x9EDD + type·4 (soit `P[8][type].b`).
- l.496 / l.497 : prix `x·100 + y` → ds:0x8E2D + cat·0x30 + type·2 (armures puis armes).
- l.498 : paliers d'expérience (hors sujet).

### 2.1 Génération d'un niveau (0x40C0, appelé avec le niveau) — sûr

1. Catégorie « favorisée » : `r = Rr` ; `r < 0,2` → armes (7) ; `< 0,4` → armures (6) ;
   `< 0,6` → parchemins (3) ; `< 0,7` → potions (2) ; `< 0,9` → anneaux (4) ; sinon baguettes (5).
2. Pour chaque catégorie d = 0..8 : `n = T1[1][d]` ; si `T1[2][d] > 0` : `n += R(T1[2][d])` ;
   si d est la favorisée : `n += R(T1[3][d]) + 1`. Crée n objets (0x26CF) posés au hasard (0x2574).

| d | catégorie | base | + R(…) | bonus si favorisée |
|---|---|---|---|---|
| 0 | or | 5 | R(5) | — |
| 1 | nourriture | 1 | R(4) | — |
| 2 | potions | 3 | R(5) | R(3)+1 |
| 3 | parchemins | 3 | R(4) | R(3)+1 |
| 4 | anneaux | 1 | R(2) | R(2)+1 |
| 5 | baguettes | 1 | R(3) | R(2)+1 |
| 6 | armures | 1 | R(2) | R(3)+1 |
| 7 | armes | 1 | R(1)=0 | R(3)+1 |
| 8 | amulettes | 0 | R(2) | — |

Les monstres peuvent aussi porter un objet (0x2D29 : chance 1/f, catégorie fixée par l'espèce,
voir fiche monstres) ; Morgoth porte le Silmaril (0x33A2). La baguette d'invocation d'objet en
crée aussi.

### 2.2 Création d'un objet (0x26CF, paramètres : catégorie, niveau) — sûr

Initialisation : `+0x13 = +0x14 = +0x15 = 0`, quantité 1, `+9 = 0`.

- **Or** : `+9 = 7·niv + 25·R(niv+1) + R(5)`.
- **Choix du type** (cat 2, 3, 5, 6, 7, 8) : `r = R(100)+1` ; cumul des poids dans l'ordre des
  types jusqu'à `cumul ≥ r`. Chaque catégorie somme à **100** (tables §5).
- **Anneaux** : même tirage, mais si l'Anneau unique (type 6) existe déjà (0xABAF ≠ nil) et que
  le tirage redonne 6, on recommence (un nouveau `r` est tiré à chaque fois).
- Arme type 7 (épée) : 1 chance sur 20 de devenir type 15 (épée vampirique).
- **Armures** : enchantée si `Rr < (niv+3)/15` ; **armes** : si `Rr < (niv+2)/15`. Valeur
  `niv div 5 + R(3)`, rendue négative si `Rr > 0,5`. Gantelets (9..11) : `+9 = 0`, sauf
  maladresse (10) : `−1`.
- **Baguettes** : charges `+9 = P[5].a div 2 + R(P[5].a div 2) + 1`.
- **Flèches** : nouveau lot (`0xE533 += 1`, `+0x11` = n° de lot), quantité `5 + R(10)`.
- **Maléfice** : `+0x14 = (+9 < 0)` pour toutes ces catégories.
- **Amulettes** : type 4 (annulation) : `+9 = 10 + R(15)`. Valeur `+0xD` : partir de 0, puis
  répéter `{ v += 60 + R(200) ; si R(10)=0 : v += 100 } tant que Rr ≤ 0,75` ; ensuite
  `×2` si R(20)=0, `×3` si R(50)=0, `×5` si R(100)=0, `×10` si R(500)=0 (cumulables).
  Gemme `+0x11 = R(10)+1` (**indépendante du type**) ; `+0x14 = 1` (valeur inconnue).
- **Anneaux** (+9 et maléfice) :

| Type | +9 à la création |
|---|---|
| 4 dégâts | `(niv+2) div 5 + R(2)`, négatif si `Rr > 0,5` |
| 7 protection, 9 régénération | `(niv+3) div 6 + R(2)`, négatif si `Rr > 0,5` |
| 6 invisibilité (Anneau unique) | `40 + R(40)` (tours de vie restants) |
| 8 identification, 15 résurrection | 1 (usage unique) |
| 10 détection de trappes | `4 + R(4)` (charges) |
| 11 monstres | −1 si `Rr < 0,2`, sinon +1 (sans effet connu) |
| 18 lévitation | `20 + R(40) + R(40)` (tours) |
| 19 faiblesse | `4 + R(4)` (charges) |
| autres | 0 |

  Maléfice anneau : `+9 < 0` **ou** type 5 (téléportation) **ou** 19 (faiblesse).
- Poids `+0xB` = table §1.1 (0x260C). **La nourriture n'a aucun type** (`+1` non initialisé).

---

## 3. Apparences, identification, renommage

### 3.1 Tirage des apparences (0x30EC, 0x2FE0 ; appelés en début de partie 0x48DD) — sûr

Permutation `perm[1..n]` (0x3086) : pour k = 1..n : `p = R(n)+1` ; tant que `perm[p] ≠ 0` :
`p = p mod n + 1` ; `perm[p] = k` (sondage linéaire, permutation **non uniforme**). Puis
`apparence[i] = base[perm[i]]` pour les 24 couleurs, 19 matières, 22 bois, 10 gemmes.

Titres de parchemins : pour chaque type 1..24, `nb = R(6) + 4` syllabes (4..9), chacune
`syllabe[R(20)+1]` (chaînes de 3 caractères, espaces compris, l.333 du fichier), concaténées
et tronquées à 28 caractères. Deux parchemins peuvent avoir le même titre.

Les amulettes montrent la gemme `+0x11`, tirée par objet : la gemme ne révèle donc **rien** du
pouvoir.

### 3.2 Affichage (0x557C) — sûr

- Potion : « une potion » [+ vrai nom si identifié] [+ « renommée nom »] + « (couleur) ».
- Parchemin : « un parchemin » + vrai nom / « renommé nom » / « intitulé TITRE ».
- Anneau : « un anneau » + nom si identifié (+N visible pour les types 4, 7, 9 si `+0x13`) +
  « (matière) » ; s'il est enfilé : « (k) », numéro du doigt.
- Baguette : « une baguette » + nom + « (N charges) » si `+0x13` (valeur absolue) + « (bois) ».
- Armure / arme : vrai nom (gantelets non connus : « des gantelets »), « + N » si `+0x13`,
  quantité devant les flèches, « (en service) » si équipé.
- Amulette : gemme + nom si `+0x13` ; « ( N po) » si `+0x14 = 0`. Silmaril : « Un Silmaril ».

### 3.3 Identifier un objet (0x9CA1) — sûr

Cat 2..5 : le **type** devient identifié. Amulette : 1ʳᵉ identification efface `+0x14` (valeur
en po révélée), 2ᵉ identification met `+0x13` (pouvoir révélé). Autres : `+0x13 = 1`. Une
ration seule affiche « Un peu de nourriture. ».

Autres sources d'identification :
- revêtir une armure ou un heaume / une cape met `+0x13` (les gantelets ne s'identifient pas en
  les mettant) ; brandir une arme **n'identifie pas** ;
- potions identifiées en les buvant : types 5, 6, 8, 9, 10, 12, 17, 18, 21, 22 (0xD1D5) ;
- parchemins : 5 (identification) et 15 (sommeil) ;
- anneau d'identification (§4.3) ; en fin de partie tout est montré (drapeau d'affichage).

### 3.4 Après usage d'un objet non identifié (0xBAFC) — sûr

Si le type n'est ni identifié ni renommé, et sauf parchemins 15/16 et potion 7 : « Comment la
renommez-vous ? » (potion) ou « Comment le nommez-vous ? » (parchemin), lecture d'une ligne de
28 caractères ; `renommé = (nom ≠ '')`. Les baguettes et anneaux ne le proposent pas.

### 3.5 Commande R renommer (0x9A91) — sûr

Refus « Vous ne pouvez pas renommer cela. » pour nourriture, armes, armures, amulettes ;
« C'est déjà identifié. » si le type l'est. Sinon « C'est / Ce sont » + description, puis
« Comment la (potion, baguette) / le (parchemin, anneau) / les (si quantité > 1) renommer ? ».
Réponse vide = annule le renommage.

---

## 4. Effets exacts

Variables joueur : PV 0xB870, PVmax 0xB872, Force 0xB874, MaxForce 0xB876, Dex 0xB878,
Int 0xB87A, niveau d'expérience `nx` 0xB888, XP 0xB886, satiété 0xB892, hydratation 0xB909,
niveau du donjon 0xE52D. Effets temporaires : drapeau 0xB8EC+i et compteur 0xB8F9+2i (i = 0..12),
décrémentés à chaque tour (0xF691), message de fin 0xEF1D.

| i | effet | fin |
|---|---|---|
| 0 | accéléré (action supplémentaire) | « Vous vous sentez plus calme, maintenant. » |
| 1 | aveugle | « Vous y voyez un peu plus clair. » |
| 2 | amnésique | « Mais qu'est ce que je fous là ???! » |
| 3 | confus | « Vous commencez à recupérer votre sens de l'orientation » |
| 4 | halluciné | « Mon Dieu que le monde est laid ! » |
| 5 | lévitation | « Vous prenez une bûche. » |
| 6 | désorienté | (aucun) |
| 7 | passe-muraille | (aucun) |
| 8 | hydratation (toujours active ; à 0 : mort de soif) | mort |
| 9 | invisible · 10 gazeux · 11 protégé · 12 extralucide | (aucun) |

### 4.1 Potions (0xC8DD) — sûr

Toute potion : `hydratation += 200 + R(100)`, puis effet, puis (§4.1 fin) consommation.
Sous hallucination les messages changent (2ᵉ colonne).

| # | Nom | Effet | Messages (normal / halluciné) |
|---|---|---|---|
| 1 | guérison | si PV = PVmax : `PVmax += 1 + R(6)`, PV = PVmax ; sinon `PV += 2·nx + R(3·nx)`, plafonné ; guérit l'amnésie | « Vous vous sentez bien mieux. » / « Ca, c'est un chouette trip ! » |
| 2 | extra-guérison | si PV = PVmax : `PVmax += 1 + R(15)` ; PV = PVmax ; guérit amnésie et cécité | « Vous vous sentez vraiment en pleine forme ! » / « … bien mieux. » |
| 3 | constitution | `Force += 1 + R(4) div 3` (+2 une fois sur 4) ; `MaxForce += 1`, puis MaxForce ≥ Force | « Vous vous sentez plus fort. Whaoo! Quels muscles!.. » / « Hey, bonjour Superman! » |
| 4 | force | si Force < MaxForce : Force = MaxForce ; sinon `Force += 2 + R(2)`, MaxForce = Force | « Oh! Quelle puissance ! » / « Waah, super, je plane.. » |
| 5 | confusion | confus `100 + R(50)` tours | « Hein , quoi ,où vais-je ? » / « Bad trip ! » |
| 6 | empoisonnée | `Force −= 1 + R(3)`, sauf anneau 2 et `Rr ≤ 0,7` ; Force < 0 → mort | « Argh... ça va vraiment très mal. » / « Dur, dur, je flippe... » |
| 7 | amnésiante | écran effacé ; amnésie `50 + R(75)` ; oublie tous les types identifiés et renommés (cat 2..5), `+0x13 = 0` pour armes et armures du sac, oublie les cartes des 15 niveaux, **retire couleurs, matières, bois, gemmes et titres** | « Mais ... qui suis-je ? Où suis-je » |
| 8 | paralysante | paralysé `20 + R(10)` | « Vous ne pouvez plus bouger d'un poil. » / « Waah ! Laissez moi partir ! » |
| 9 | accélérante | si ralenti : l'annule (« Vous respirez mieux. ») ; sinon accéléré `10 + R(5)` | « Votre coeur bat comme un fou. » |
| 10 | ralentissante | si accéléré : l'annule (« L'air semble soudain plus dense. ») ; sinon ralenti `30 + R(5)` (les monstres jouent deux fois) | « Vous avez des difficultés à respirer. » |
| 11 | hallucinogène | halluciné `350 + R(50)` ; `Int −= 1` ; Int < 1 → mort | « Wao, quel trip, les mecs. C'est le super pied, ce bled .. » |
| 12 | aveuglante | aveugle `200 + R(100)` | « Un lourd voile de ténèbres s'abat sur vous. » |
| 13 | nourrissante | `satiété += 500 + R(100)` | « Miam, en voilà une bonne potion ! » |
| 14 | expérience | gagne un niveau (0x772E) ; `XP = palier[nx−1] + R(palier[nx] − palier[nx−1]) div 2` | « Vous vous sentez plus habile. » |
| 15 | perte de niveau | perd un niveau (0x77FE) ; si nx > 1 : `XP = palier[nx] − R(palier[nx] − palier[nx−1])`, sinon 0 ; jamais < 0 | « Vous vous sentez très maladroit. » |
| 16 | extralucidité | montre les monstres (0x53C9) ; extralucide `300 + R(100)` | — |
| 17 | désorientation | écran effacé ; désorienté `150 + R(100)` ; annule l'extralucidité | — |
| 18 | passe-muraille | `15 + R(10)` | — |
| 19 | lévitation | `100 + R(50)` | « Votre tête heurte le plafond, et ça fait mal. » |
| 20 | désaltérante | `hydratation += 400 + R(200)` (en plus du +200..299) | « Hips ! Oh , pardon ... » si hydratation < 400, sinon « Ahh! Ça fait vraiment du bien! » |
| 21 | invisibilité | invisible `25 + R(15)` | — |
| 22 | gazéifiante | gazeux `25 + R(15)` ; **détruit** tout objet du sac non équipé, unité par unité (piles de flèches entières), sauf les potions gazéifiantes ; vide la table des amulettes 1..10 | — |
| 23 | dextérité | `Dex += 1` | « Vous vous sentez beaucoup plus adroit. » |
| 24 | régénération | si nb_doigts < 4 **et** amulette de régénération portée **et** anneau de régénération enfilé : charge de l'anneau −1, l'amulette est détruite, `nb_doigts += 1` (« Un de vos doigts repousse. ») ; sinon « Surprenant !... » | — |

Après toute potion : si Force > 28 et armure de corps portée → l'armure est **détruite**,
« Votre armure explose !.(gnarf gnarf gnarf) », CA = CA du heaume. Consommation : une unité
(0xBCD0), puis proposition de renommage (§3.4).

### 4.2 Parchemins (0xBD2D) — sûr

**Lecture ratée** : échec si `nx div 2 + Int < R(21)` ; si l'amulette de type 3 est portée, un
second tirage `R(25)` doit aussi échouer. Échec : « Quel charabia ce parchemin ! », parchemin
consommé, aucun effet. Commande `l` sans effet ni message sous cécité (0xF342).

**Consommation** (0xBCD0) : le parchemin est **conservé** si `R(P[3][type].a) = 0`. Valeurs : 1 :
1/5 ; 3 : 1/5 ; 5 : 1/3 ; 17 : 1/4 ; 24 : 1/200 ; autres (octet 0 → −40 → `R(65496)`) :
pratiquement toujours consommé.

| # | Nom | Effet | Message |
|---|---|---|---|
| 1 | enchanter les armures | armure de corps si +N < 5 : +N += 1, CA += 1, maléfice levé ; sinon heaume si +N < 5 (CA heaume recalculée, sans message) ; sinon cape si +N < 5 (sans message). Gantelets jamais | « Votre armure brille d'un eclat argenté pendant un instant. » |
| 2 | protéger les armures | armure de corps : `+0x15 = 1` (anti-rouille) | « Votre armure semble couverte d'un voile doré. » |
| 3 | enchanter son arme | arme en main : +N += 1 (**sans limite, ni levée du maléfice**), bonus de dégâts +1 plafonné (0x227B) | « Votre arme vibre pendant un moment. » |
| 4 | topographique | sauf amnésie : niveau marqué cartographié, murs et escaliers révélés | « Tiens, mais il y a une carte, sur ce parchemin! » |
| 5 | identification | identifie le type 5, demande un objet (`I`), l'identifie (§3.3) ; **coût** : `or = trunc(or·0,95 − 50)` ; si < 0 : or = 0, PVmax −1, `PV = PV div 2 + 1` | « C'est un parchemin d'identification » |
| 6 | téléportation | position aléatoire sur le niveau | — |
| 7 | hyper téléportation | **monte** de 1 + R(2) niveaux (minimum 1), niveau régénéré | — |
| 8 | invoquer un monstre | crée un monstre (0x7923) | — |
| 9 | protection | protégé `70 + R(50)` | « Vous brillez de mille feux. » |
| 10 | détecter la magie | montre potions, parchemins, anneaux, baguettes, armures, armes du niveau | — |
| 11 | détecter la nourriture · 13 détecter l'or | montre les rations / l'or | — |
| 12 | repérer les monstres | montre les monstres | — |
| 14 | ensorcellement | maléfice sur toutes les armures et tous les anneaux portés ; armure de corps déprotégée ; arme en main −1 | (aucun) |
| 15 | sommeil | paralysé `30 + R(20)` ; Force +1 si < MaxForce ; type identifié | — |
| 16 | vierge | 1 chance sur 8 : « Pouf!  le parchemin disparait dans un nuage de fumée... » ; sinon `msg(13 + R(7))` : « Il n'y a rien d'écrit sur ce parchemin. », « Ah! Ah! Ah! Vous êtes bien eu, non ? », « Eh oui, le parchemin fou a encore frappé !!! », « Bouh ! », « Zut à celui qui m'a lu. », « Dommage. », « C'est un parchemin recyclé, offert par MORIA Ltd. » | |
| 17 | enlever les sorts | lève le maléfice des 4 pièces d'armure et des anneaux enfilés (pas de l'arme) | (aucun) |
| 18 | démolition | si le joueur est sur une case paire/paire : abat les 4 murs voisins (sauf bords) | — |
| 19 | destruction | abat tous les murs de la ligne et de la colonne du joueur | — |
| 20 | effrayer les monstres | tous les monstres du niveau effrayés (`+0x22`), Ω reçoit `5 + R(6)` tours, Œil et Huorn réveillés | « Une musique céleste vous assourdit. » |
| 21 | éparpillement | chaque objet du sac (sauf ce parchemin), avec 1 chance sur 2, s'il peut être déséquipé : chaque unité part sur une case aléatoire du niveau | « Une tornade s'abat soudainement sur vous. » |
| 22 | enchanter les anneaux | anneaux enfilés de type 4, 7, 9 : +N += 1 si < 4 | « Vos doigts s'engourdissent... » |
| 23 | dégradation d'anneaux | mêmes anneaux : +N −= 1 (sans plancher) | « Vos doigts s'engourdissent... » |
| 24 | intelligence | `Int += 1` | « Oh! Comme tout devient clair maintenant! » |

### 4.3 Anneaux (passifs, tant qu'ils sont enfilés) — sûr sauf mention

« Porté » = test 0x6D5 (pour 18 et 19, il faut aussi `+9 > 0`) ; « somme » = 0x84B (somme des +N).

| # | Nom | Effet |
|---|---|---|
| 1 | protéger son armure | rouille évitée si `Rr ≤ 0,85` (« ... mais la rouille disparait instantanément. ») |
| 2 | conserver sa force | poison : sauvé si `Rr ≤ 0,7` ; drains de force des monstres : seulement 10 % passent ; eau empoisonnée : sauvé si `Rr ≤ 0,7` ; anneau d'identification : −3 au lieu de −5 |
| 3 | ralentir sa digestion | 1 tour sur 4 sans faim (sauf avec l'amulette de faim) |
| 4 | augmentation des dégâts | + somme des +N aux dégâts de mêlée (minimum 1) |
| 5 | téléportation | 1 chance sur 15 par tour d'être téléporté (sauf gazeux) ; **maudit** |
| 6 | invisibilité (Anneau unique) | invisible pour les monstres ; **+9 −= 1 par tour** ; à 0 : « Vous êtes devenu esclave de l'Anneau » (mort) |
| 7 | protection | dégâts reçus −somme des +N |
| 8 | identification | à l'enfilage (ou s'il s'enfile seul) si +9 = 1 : tout le sac est identifié (0x8E03) ; puis `PV = PV div 10 + 1`, `PVmax = trunc(PVmax·0,9) + 1`, Force et MaxForce −5 (−3 avec l'anneau 2), Force ≥ 0 ; « Hmpfff ! » ; +9 = 0 |
| 9 | régénération | s = somme ; si s ≠ 0 et `R(|s|+3) > 2` : `PV += signe(s)·R(|s| div 2 + 2)`, plafonné ; PV ≤ 0 → mort (anneau négatif) |
| 10 | détection de trappes | révèle une trappe, une charge par trappe (0xD7B) — probable |
| 11 | monstres | double la fréquence d'apparition (0x3582) ; tous les 20 tours de satiété, 3 monstres de plus |
| 12 | coupe doigt | dès qu'il est enfilé : un doigt en moins, Dex −2, « Aaarrgh   !! » (voir Bug B2) |
| 13 | anti feu | dégâts de feu `div 3 + 1` |
| 14 | chute de plume | annule la perte `PV = trunc(PV·0,7) + 1` d'une chute |
| 15 | résurrection | à la mort sous les coups d'un monstre : `PVmax −= 5 + R(6)`, PV = PVmax, Force et MaxForce −2, Int −1, charge −1 ; **aucun message** (0x8020) |
| 16 | nage | empêche la noyade |
| 17 | rayon X | voit à 2 cases à travers les murs (0x10EA) — probable |
| 18 | lévitation | comme l'effet de lévitation (eau, trappes) ; **+9 −1 par tour** |
| 19 | faiblesse | 1 chance sur 200 par tour (si Force > 1) : Force −1, MaxForce = Force, charge −1 ; **maudit** |

**Enfiler (E, 0xA68A)** : « Enfin quoi ! Vous l'avez déjà enfilé ! » ; sinon premier doigt libre,
« Vous avez enfilé … ». **Au plus 4 anneaux** (un par doigt, 4 doigts au départ), sans
distinction de main. Préalable (0xD390) : aucun anneau → « Vous n'avez aucun anneau a
enfiler. » ; tous les doigts pris → « Et où voulez-vous le mettre ? ». Sur un non-anneau :
« Vous allez souffrir, si vous essayez d'enfiler ça! ».

**L'anneau qui s'enfile seul (ramassage 0x9131)** : tout anneau sauf l'Anneau unique, si
`Rr > 0,91` (9 %) : « L'anneau se met en place de lui même. » ; il devient **maudit**
(`+0x14 = 1`, 0x8F7E) ; doigt libre, sinon il prend la place du premier anneau à +0 (qui reste
dans le sac, même s'il était maudit) ; ramassé même si le sac est trop lourd.

**Enlever (N, 0xA74B)** : aucun → « Mais! Vous ne portez aucun anneau ! » ; « Lequel ? » (touche
`1`..nb_doigts, redemandée sinon) ; doigt vide → « Vous n'avez pas d'anneau à cette main. » ;
maudit → « Impossible, cet anneau porte un maléfice. » ; sinon « Vous aviez … ». Un anneau de
téléportation ou de faiblesse **redevient maudit** une fois retiré.

### 4.4 Baguettes (L, 0xB032 / 0xAA1D) — sûr

« Avec quelle baguette ? », puis **direction demandée avant tout contrôle** (0xA85C : `2 4 6 8`
ou flèches ; toute autre touche → redemande). Charges = 0 → « Il ne se passe pas grand chose
d'intéressant. » (pas de décompte). Sinon effet, puis **charges −1 dans tous les cas** (même
sans cible). Sur un non-baguette : « Il faut être un très bon magicien, pour lancer un sort
avec ça. ».

Rayon (0xA91F) : avance case par case depuis le joueur jusqu'à `portée = P[5][type].b` pas, un
mur, ou un monstre ; s'il s'arrête sans monstre, il recule d'une case. Pas de monstre en bout
de rayon → aucun effet. Le monstre touché gagne `+0x2C += 1` (alerte).

| # | Nom | Charges a | Portée b | Effet |
|---|---|---|---|---|
| 1 | téléportation | 8 | 11 | monstre téléporté (sauf espèces de l'ensemble 0xB82F) |
| 2 | transmorphie | 4 | 8 | non unique : devient une espèce non unique `R(35)+1` (caractéristiques recopiées) |
| 3 | destruction | 11 | 1 | case adjacente : abat le mur (si coordonnée paire) |
| 4 | créer des murs | 11 | 1 | case adjacente (sauf escalier) : crée un mur ; un monstre non unique pris dedans meurt (sans XP) |
| 5 | ralentissement de monstre | 7 | 4 | annule l'accélération, sinon ralenti `10 + R(10)` (unique : `5 + R(5)`) |
| 6 | accélération de monstre | 10 | 4 | annule le ralentissement, sinon accéléré `10 + R(10)` |
| 7 | affaiblissement | 4 | 2 | PV du monstre `div 5 + 1` (unique : `trunc(·0,7) + 1`) ; **le joueur : `PV = PV div 2 + 1`** |
| 8 | effrayer | 6 | 10 | non unique : effrayé |
| 9 | sourcier | 3 | 1 | case adjacente libre : devient de l'eau (`≈`) |
| 10 | invocation de monstre | 5 | 4 | crée un monstre sur la case adjacente libre |
| 11 | invocation d'objet | 4 | 7 | crée un objet de catégorie `R(5)+1` (nourriture…baguette) sur la case adjacente |
| 12 | combat | 9 | 8 | PV −(`10 + R(nx + niveau)`) ; unique : `−R(11)` ; tue avec XP |
| 13 | combler les trappes | 4 | 1 | trappe adjacente effacée |
| 14 | assoupissante | 6 | 5 | non unique : endormi |
| 15 | paralysante | 6 | 3 | paralysé `10 + R(7)` (unique : `2 + R(3)`) |
| 16 | invisibilité | 9 | 5 | monstre rendu invisible **et téléporté** (Bug B9) |
| 17 | création de trappes | 5 | 1 | case adjacente vide → trappe |
| 18 | renforcement | 5 | 4 | PV du monstre += `PV div 2 + 1` ; le joueur : `PV = PV div 2 + 1` |
| 19 | capricieuse | 10 | 5 | 1 fois sur 2 : (non unique) PV monstre = 1 et `PV = R(PVmax) + 1` ; sinon PV du monstre restaurés et **PV du joueur = 1** |
| 20 | illusion | 5 | 4 | le monstre prend l'apparence d'une espèce non unique au hasard |
| 21 | purification | 5 | 1 | eau adjacente : le niveau n'est plus empoisonné |
| 22 | absorption d'énergie | 6 | 3 | n = 1 (unique) ou `R(3)+1` ; niveau du monstre −n, PV −n·(R(10)+1) ; mort si niveau ≤ 0 ou PV < 0 ; contre un unique la baguette tombe à 0 charge ; le joueur gagne `n·(R(10)+1)` PV |

Charges à la création : `a div 2 + 1 .. 2·(a div 2)`.

### 4.5 Armures, heaume, cape, gantelets — sûr

CA de base `P[6].a` = cuir 1, cuir renforcé 2, cotte de mailles 3, fer 4, acier 5, mithril 6,
heaume 1, cape 0, gantelets 0.

- Armure de corps : `CA_armure = base + N`.
- Heaume : `CA_heaume = (signe(N) + N) div 2` — **la base 1 de la table n'est pas utilisée**
  (heaume +0 : CA 0 ; +1 : 1 ; +3 : 2 ; −1 : −1).
- Cape elfique : `0xB884 = N` (sert au combat, probablement la discrétion), pas de CA.
- Gantelets : dextérité +2 et maladresse −4 au toucher de mêlée (minimum 1) ; force : +2 au
  calcul des dégâts (0x8724). Maladresse créée à −1 donc maudite.
- Rouille (0x7849) : armure de corps de type 3, 4 ou 5 (pas cuir, cuir renforcé ni mithril),
  si `CA_armure > 1` ; protégée (`+0x15` ou anneau 1) : rouille seulement si `Rr > 0,85`. Effet :
  CA_armure −1, N −1, CA −1, « Votre armure rouille ! ». Déclenchée par un monstre `M` et par
  l'eau (« Plouf! »).

### 4.6 Armes — sûr

| # | Arme | Bonus mêlée a | Dégâts lancée b (voulus) | Prix |
|---|---|---|---|---|
| 1 | poignard | 1 | 6 | 100 |
| 2 | dague | 1 | 4 | 100 |
| 3 | lance | 2 | 10 | 500 |
| 4 | massue | 3 | 7 | 500 |
| 5 | sabre | 4 | 8 | 1000 |
| 6 | cimeterre | 5 | 8 | 2000 |
| 7 | épée | 5 | 15 | 2500 |
| 8 | épée à deux mains | 6 | 18 | 4000 |
| 9 | épée elfique | 7 | 21 | 8000 |
| 10 | hache | 6 | 20 | 5000 |
| 11 | arc | 1 | 1 | 200 |
| 12 | flèche | 0 | 3 | — |
| 13 | dague elfique | 4 | 13 | 2600 |
| 14 | épée de glace | 5 | 19 | — |
| 15 | épée vampirique | 5 | 19 | — |

Brandir : `0xB882 = a + N`, plafonné à 13 pour les types 9..13, à 10 sinon (0x227B). Dégâts de
mêlée (fiche combat) : `R(nx·F/10 + 0xB882 + 1) + 1 + somme(anneaux 4)`. Effets propres :
hache contre Huorn, glace contre Balrog / Dragons, vampirique (1 fois sur 4 : PV += dégâts/2),
certaines espèces exigent N ≥ 3 ou N ≥ 4 (0x8935, 0x8B7B).

**Maléfice des armes** : le drapeau existe (N < 0) mais n'est **jamais testé** : une arme
négative se lâche, se lance et se remplace librement.

### 4.7 Amulettes (portées dans le sac) — sûr sauf mention

| # | Nom | Effet |
|---|---|---|
| 1 | de chance | mauvaise nourriture et poison de l'eau : seconde chance (`Rr ≤ 0,7` sauve) ; noyade évitée si `Rr ≤ 0,7` |
| 2 | de dessèchement | hydratation arrondie au pair chaque tour (soif ≈ ×2) |
| 3 | de monstres | 3 monstres de plus tous les 20 tours **et** seconde chance de lecture des parchemins |
| 4 | d'annulation | +9 = 10 + R(15) tours ; à 0 : **détruit un objet non équipé au hasard** (0x1885), puis −1 (une fois) |
| 5 | de faim | satiété `(S div 2)·2 − 2` par tour (≈ ×2) ; annule l'anneau 3 |
| 6 | de force | **aucun effet** (aucune référence à 0xB8AC) |
| 7 | de régénération | ne sert qu'à la potion de régénération (détruite) |
| 8 | de vulnérabilité | dégâts reçus `+ 1 + R(5)` |
| 9 | d'antimagie | protège des sorts des monstres (0x85AF) — probable |
| 10 | d'expérience | XP d'un monstre tué `+ XP/5` (accumulateur réel 0xB88A) — probable |
| 0 | Silmaril | porté par Morgoth ; le posséder fait apparaître la sortie (`∩`) au niveau 1 (0x1A1A) |

### 4.8 Nourriture et or

**Manger (m, 0xA45B)** : aucune ration → « Vous n'avez absolument rien à manger. ». Mange la
**première ligne du sac** (les rations sont toujours en tête). Avariée si `Rr < 0,08` (avec
l'amulette de chance, en plus `Rr > 0,7`) : « Pouâh! Quelle horreur! », Force −1, rien d'autre.
Sinon `q = 800 + 100·R(4)` ; `satiété += q` ; message `msg(q div 100 + 48)` :
800 « Beuh.. ça a vraiment un goût abominable. », 900 « Bof ! Pas terrible, mais enfin... »,
1000 « Mmm...  Pas mauvais du tout. », 1100 « Ah bravo !  Mes compliments au Chef ! ». Une
ration consommée. Satiété > 4000 en fin de tour → « mort de gourmandise ».

Faim par tour (0xA518) : satiété −1 ; < −200 → mort de faim ; < 0 : évanouissement si
`Rr > S/300 + 1` ; < 50 : Force −1 quand `S mod 25 = 0` ; à 50 « Vous commencez à être
affaibli. » (Force −1) ; à 100 « Vous commencez à avoir faim ... ». Soif : messages à 400
et 100.

**Or** : ramassé directement dans `or` (0xB8C8), objet libéré.

### 4.9 Le marchand (commande h, non documentée, 0x95EE) — sûr

Seulement sur une case `¢` (0x9B). « 1   armure / 2   arme » ; liste des objets dont le prix
est non nul et **strictement inférieur** à l'or ; navigation `2`/`8`/flèches, Entrée achète :
`or −= prix`, objet neuf +0, non maudit, **non identifié**, posé au sol. Prix armures : cuir 100,
cuir renforcé 200, cotte 500, fer 1200, acier 4000, mithril 7000, heaume 500, cape 1000 ;
gantelets non vendus. Armes : colonne « Prix » du §4.6.

---

## 5. Commandes : préconditions et messages

Sélection commune (0xD2BB) : contrôle de présence, invite, « ( * pour la liste ) », `*` →
liste (complète pour T, I, R, a ; filtrée par catégorie pour l, b, L, E, B, r), puis lettre.
Lettre hors limites : « Il n'y a pas d'objet de ce nom dans votre chargement. » ; pour
`l, b, T, I, R`, **la question est reposée sans fin** (récursion, Échap ne sort pas).

| Cmd | Contrôle préalable (message) | Invite | Mauvais objet |
|---|---|---|---|
| a abandonner | sac vide : « Vous n'avez même plus un seul objet à abandonner. » ; case occupée : « Il y a déjà quelque chose à cet endroit. » | « Quel objet voulez-vous abandonner ? » | — ; équipé maudit : « Un sort vous en empêche ! » / « Impossible, cet anneau porte un maléfice. » ; sinon « Vous laissez … » (une unité, une pile de flèches entière) |
| b boire | « Et où voulez-vous que je trouve une potion ? » | « Quelle potion voulez-vous boire ? » | « Expliquez-moi donc comment boire ça ! » ; ration : « Désolé, ça ne se boit pas ... » |
| l lire | « Je ne vois pas de parchemins dans votre sac. » ; aveugle : rien | « Quel parchemin voulez-vous lire ? » | « Il n'y a rien de spécialement intéressant à lire là dessus. » ; ration : « Lire de la nourriture !? Ca ne va pas ? » |
| m manger | « Vous n'avez absolument rien à manger. » | (aucune) | — |
| r revêtir | « Trouvez d'abord une armure à mettre. » ; 4 pièces portées : « Vous avez déjà tous ce qu'il vous faut !. » | « Quelle armure voulez-vous revêtir ? » | « Jamais vous ne réussirez à enfiler ça. » ; Force > 28 : « Elle est trop petite ! » ; emplacement pris : « Auriez vous deux têtes ??? » (heaume) / « Ah non ! Pas plus d'une ! » ; sinon « Vous portez maintenant … » |
| e enlever | aucune pièce : « Mais ! Vous ne portez pas d'armure ! » | « Que voulez vous enlever? (a - h - c - g) » (sautée si une seule pièce) | maudit : armure / cape « Impossible. Il semble que votre armure soit ensorcellée. », heaume « Vous ne réussissez qu'à vous tordre le cou ! », gantelets « Un sort vous en empêche ! » ; sinon « Vous portiez … » |
| B brandir | « Vous n'avez rien a brandir. » | « Quelle arme voulez-vous brandir ? » | « Je ne considère pas cela comme une arme. » ; déjà en main : « Vous l'avez déjà à la main. » ; sinon « Vous avez maintenant … en main. » |
| E enfiler | voir §4.3 | « Quel anneau enfiler ? » | « Vous allez souffrir, si vous essayez d'enfiler ça! » |
| N enlever anneau | voir §4.3 | « Lequel ? » | — |
| R renommer | sac vide (msg 75) | « Quel objet voulez-vous renommer ? » | §3.5 |
| L lancer un sort | « Il vous faudrait pour cela une baguette.... » | « Avec quelle baguette ? » | « Il faut être un très bon magicien, pour lancer un sort avec ça. » |
| T lancer un objet | sac vide (msg 75) | « Quel objet voulez-vous lancer? » | voir ci-dessous |
| i, * | — | inventaire (pages de 24 lignes, « -- encore -- ») | sac vide : voir Bug B7 |

**Lancer (T, 0xB8C7)** :
1. Déséquipe l'objet (0x8BD) ; maudit → refus avec le message du maléfice.
2. Portée `Force div 4 + R(Force div 4 + 1) + 1` ; direction ; rayon (§4.4).
3. Pas de monstre : si le point d'arrivée est le joueur → « Vous ne pouvez rien lancer dans
   cette direction » ; sinon une unité tombe au point d'arrivée (case libre voisine si occupée).
4. Monstre à distance ≤ 1, éveillé, hors ensemble 0xB80F → « Le monstre vous gêne ! » (objet
   gardé, mais **resté déséquipé**).
5. Sinon touche si `Rr < (nx + Dex − niveau_monstre − distance)/50 + 0,4`. Touché : le monstre
   se réveille, « Vous avez atteint le … » (aveugle : voir Bug B7), **l'unité lancée est
   détruite**, dégâts : flèche avec arc en main `6 + R(7) + N_flèche + N_arc` ; autre arme :
   table b (Bug B1) ; armure : `N + CA_base` ; autre objet : 1. PV ≤ 0 → tué avec XP. Raté :
   « Vous manquez le … » / « Vous loupez le monstre. » (aveugle), l'objet tombe près du monstre.

Encombrement (0xD7C9, en fin de tour) : charge > capacité → « Vous êtes trop chargé, vous devez
laisser du matériel. » et commande `a` imposée.

---

## 6. Bugs

**Corrigés dans le remaster** : B1, B2, B3, B4, B5, B7, B9, B11, B12, B13, B15, B16, B17 (détail et tests dans [`bugs-corriges.md`](../bugs-corriges.md)).

| # | Adresse | Bug | Correction proposée | Confiance |
|---|---|---|---|---|
| B1 | 0xB8B2 / 0x1086E | Table des dégâts lancés écrite au pas de 4 et lue au pas de 2 (`shl` unique) : type pair t → `b[t/2]`, type impair → 0. Dégâts réels : dague 6, massue 4, cimeterre 10, deux mains 7, hache 8, flèche sans arc 8, glace 15 ; poignard, lance, sabre, épée, elfique, arc, dague elfique, vampirique : 0 | lire `b[type]` (table du §4.6) | sûr |
| B2 | 0x8D6D | Coupe-doigt : vide le **dernier** doigt (pas celui de l'anneau), puis décale seulement jusqu'au nouveau nombre de doigts : un anneau est dupliqué sur deux doigts (effets comptés deux fois), celui du dernier doigt se retrouve ôté ; si le coupe-doigt était sur l'avant-dernier doigt il reste enfilé. Le pointeur resté au-delà réapparaît si un doigt repousse | retirer le doigt de l'anneau, décaler k = s+1..ancien_nb, vider `slot[ancien_nb]` | sûr |
| B3 | 0xD734 | Après `E`, le test « anneau d'identification à +9 = 1 » ne vérifie pas la catégorie : enfiler (refusé) une épée à deux mains +1 ou une cape elfique +1 identifie tout le sac, coûte PV / Force et remet l'objet à +0 | tester `cat = 4` | sûr |
| B4 | 0x8435 | Le vol de **n'importe quelle** amulette efface « possède le Silmaril » et la sortie du niveau 1, même si le Silmaril est toujours dans le sac | ne l'effacer que si l'objet volé est le Silmaril (comme 0x9A12) | sûr |
| B5 | 0xCF6D, 0xC544, 0x1885 | Potion gazéifiante, parchemin d'éparpillement, amulette d'annulation : le Silmaril peut quitter le sac sans que 0xB918 soit remis à 0 | recalculer le drapeau après toute sortie d'objet | probable (vérifier l'effet sur la victoire) |
| B6 | 0x4703 | Compteurs de départ : armures = 1 (aucune armure), armes = 3 (2 objets). `r` ne dit pas « Trouvez d'abord une armure à mettre. » et `B` se trompe quand les armes ont été lâchées | armures 0, armes 2 | sûr |
| B7 | 0x5FEC, 0xBA16 | Messages décalés : sac vide à l'inventaire → « Vous avez atteint » (msg 189) au lieu de « Vous n'avez rien ! » (187) ; jet réussi en aveugle → « Vous n'avez rien ! » (187) au lieu de « Vous avez atteint un monstre. » (186) | 187 et 186 | probable |
| B8 | 0x9E33 | Heaume : `(signe(N)+N) div 2`, la CA de base 1 de la table est ignorée (heaume +0 inutile) | `CA_base + N`, ou garder la formule si voulue | hypothèse |
| B9 | 0xAA8F | La baguette d'invisibilité passe par la branche de la téléportation : le monstre est aussi téléporté | séparer les cas 1 et 16 | probable |
| B10 | — | Amulette de force : aucun effet | lui donner un effet (bonus de Force ?) ou la retirer | sûr |
| B11 | 0x8BD | Le maléfice des armes n'est jamais vérifié | tester `+0x14` pour l'arme en main | sûr |
| B12 | 0xB8D7 / 0xB97B | « Le monstre vous gêne ! » : l'objet a déjà été déséquipé avant le refus | contrôler avant de déséquiper | sûr |
| B13 | 0xD5F6, 0xA85C, 0xA769 | Invites de lettre (l, b, T, I, R), de direction et de doigt impossibles à annuler | Échap annule | sûr |
| B14 | 0x8020 | Résurrection : parcourt les doigts 1..4 en dur (ignore `nb_doigts`, donc les pointeurs restés après B2) et lit un pointeur nil sans test (lecture en 0000:0001) | parcourir 1..nb_doigts, tester nil | sûr |
| B15 | 0x33D8 | Silmaril créé sans poids ni drapeaux : `+0xB` hérite de l'objet recyclé (peut empêcher de le ramasser) | initialiser poids 2, `+0x13 = +0x14 = 0` | probable |
| B16 | 0x9000 | L'anneau qui s'enfile seul peut remplacer un anneau +0 **maudit** (téléportation) sans test du maléfice | sauter les anneaux maudits | sûr |
| B17 | 0xBDAC | Parchemin d'enchantement des armures : seul le cas de l'armure de corps affiche un message, ni heaume ni cape ; parchemin perdu sans effet si tout est à +5 | message commun | sûr (mineur) |

Remarques qui ne sont pas des bugs (à garder) : l'amulette de monstres aide à lire les
parchemins ; l'anneau qui s'enfile seul est maudit ; le parchemin d'identification coûte de
l'or ; un objet lancé qui touche est détruit ; l'hyper-téléportation fait monter.

---

## 7. À vérifier en jeu (DOSBox)

1. Dégâts d'une épée lancée (devrait faire 0 dégât, B1) comparés à une dague (6).
2. Coupe-doigt enfilé avec 2 anneaux déjà portés : affichage des numéros de doigt (B2).
3. `E` sur une épée à deux mains +1 connue : identification générale et retour à +0 (B3).
4. Inventaire vide avec `i` : texte affiché (B7).
5. Heaume +0 : CA affichée inchangée (B8).
6. Baguette d'invisibilité : le monstre disparaît-il ailleurs (B9) ?
7. Silmaril : ramassable ? sortie au niveau 1 après un vol d'amulette (B4) ou un éparpillement (B5).
8. Arrondi de `0xccd` (troncature ou arrondi) avec le coût du parchemin d'identification
   (`or·0,95 − 50`).
9. Rôle exact de la cape (0xB884) et de l'amulette d'antimagie dans le combat.
10. Proportion de parchemins conservés après lecture (enchantement 1/5, identification 1/3).
