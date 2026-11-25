# 05 — Interface, déroulé d'une partie et scores

Sous-système : menu d'accueil, création du héros (côté saisie), boucle de tour et distribution
des commandes, mise en page de l'écran, fin de partie, table des scores (`MORIA4.SCR`).
Adresses = offsets du segment principal (`principal.asm`) sauf mention « f98: » (unité 0xF98).
Confiance : **sûr** (lu dans le code), **probable** (déduit avec une petite part
d'interprétation), **hypothèse**.

## 0. Repères

| Élément | Adresse | Rôle |
|---|---|---|
| `msg(n)` | 0x16A | affiche un texte de `MORIA4.DON` (voir §3.1) |
| `EffaceLigneMsg` | 0x40 | GotoXY(1,1), ClrEol, puis « Faim » / « Soif » |
| `Encore` | 0x1448 | « -- encore -- », attend Espace |
| `BarreEtat` | 0x296 | ligne 25 |
| `Redessine(n)` | 0x11FC | efface les lignes 1..n+1, redessine la carte (lignes 1..n) puis la barre d'état |
| `CarteEntiere` | 0x6887 | dessine toutes les cases non vides du niveau (debug « A ») |
| `Manuel` | 0x6921 | affiche MORIA.TXT |
| `TableauChasse` | 0x6A56 | Ctrl+T |
| `ChargeScores` | 0x6C94 | lit MORIA4.SCR |
| `AfficheScores` | 0x6F02 | dessine la table |
| `EcritScores` | 0x71A1 | réécrit MORIA4.SCR |
| `FinDePartie(cause)` | 0x7364 | écran final, insertion, sauvegarde |
| `Confirme(c)` | 0x763D | « Vous désirez vraiment en finir ? / terminer ? » |
| `TexteCause(cause, mode)` | 0x22C8 | libellé d'une cause de fin |
| `NomMonstre(i, defini)` | 0x499 | article + nom du monstre i |
| `SaisieNom` | 0x425E | accueil + nom |
| `Creation` | 0x447B | caractéristiques, état initial |
| `NouvellePartie` | 0x48B7 | Randomize, nom, création, niveau 1, objets de départ |
| `BoucleJeu` | 0xF5F2 | boucle des tours |
| `LitCommande` | 0xF020 | lecture d'une touche + distribution |
| `Menu` | 0xF841 | menu d'accueil |
| `Fin` | 0x1B91 | libère les listes chaînées, deux bips |

Variables globales utiles : niveau de donjon `ds:E52D` ; joueur y `B86C`, x `B86E` ; PV `B870`,
PV max `B872` ; Force `B874`, Force max `B876`, Dextérité `B878`, Intelligence `B87A` ; CA
`B880` ; points d'XP `B886`, niveau d'XP `B888` ; or (longint) `B8C8` ; nourriture `B892`
(départ 1000) ; soif `B909` (départ 3000) ; nom `B84F` (string[28]) ; son `E539` ; debug `B917` ;
tués par espèce `B9F5 + 2·i` (i = 1..35) ; table des scores `BA25 + 24·i` (i = 1..15).

## 1. Programme principal et menu d'accueil

Programme (0xF94C, **sûr**) : init des unités, f98:1107, f98:042E (chargement de MORIA4.DON),
`Randomize`, `TextColor(15)` (blanc vif), puis `Menu`.

`Menu` (0xF841, **sûr**) :

```
répéter
  ClrScr
  GotoXY(1,1)   msg(329)  « MORIA (TM) Version 1.9.8.7 Copyright AJM86 » (texte tel quel)
  GotoXY(30,10) msg(124)  « Vous désirez : »
  pour i = 0..3 : GotoXY(20, 15+2i) msg(52+i)     (E explications, S scores, J jouer, F finir)
  GotoXY(50,23) msg(125)  « votre choix  : » ; GotoXY(70,23)
  c = ReadKey                                     (pas d'écho)
  'e','E' : Manuel
  's','S' : ClrScr ; ChargeScores ; AfficheScores ; GotoXY(60,25) ; Encore
  'j','J' : ClrScr ; f98:137A ; f98:14B7 ; f98:1155   (réinitialisations de l'unité, cf. fiche données)
            ChargeScores ; NouvellePartie ; ClrScr ; BoucleJeu ; Fin
  autre   : rien (réaffiche le menu)
jusqu'à c ∈ {'f','F'}                              → fin du programme
```

La version affichée en tête de menu est « 1.9.8.7 » ; « Version 4.1.1 » n'apparaît qu'avec
Ctrl+V en jeu.

## 2. Nouvelle partie

### 2.1 Accueil et saisie du nom (0x425E, sûr)

```
ClrScr
pour i = 0..3 : GotoXY(10, 9+2i) msg(42+i)
   « Salut, téméraire aventurier .... » / « Vous allez entrer dans le labyrinthe de la Moria. » /
   « ... mais auparavant, veuillez me donner votre nom, » / « il me sera utile pour inscrire sur votre tombe ... »
boucle
  ReadLn(s)                        s : string[16] (16 caractères max, saisie DOS avec écho)
  GotoXY(5,17) ClrEol ; GotoXY(60,18)
  i = premier indice 1..15 tel que score[i].nom = s (comparaison exacte, casse et espaces compris)
  si aucun : nom := s ; sortir
  sinon :
    GotoXY(5,17) msg(153) « Voilà qui m'étonnerait, car » ' ' score[i].nom
                 TexteCause(score[i].cause, 35)        (3e personne : « a été tué par », « est mort de faim »…)
                 si cause ∈ 1..35 : NomMonstre(cause, indéfini)   (« un Orc », « Morgoth »)
                 si cause ≠ 'g' : « au niveau » N « . »
    ClrEol ; GotoXY(20,18) msg(38) « Donnez-moi quelque chose de plausible : » ClrEol
```

Seule validation : **le nom ne doit pas figurer dans la table des scores**. Aucune longueur
minimale. Conséquences :

- les cases vides de la table ont un nom vide et la cause 0x20 : un nom vide est refusé tant
  que la table n'est pas pleine, avec le message absurde « Voilà qui m'étonnerait, car  a été
  tué par Saroumane au niveau 0. » (cause 0x20 = 32 = Saroumane). Table pleine : nom vide accepté.
- **msg(40) « Ca ne peut pas être votre nom ! » n'est jamais affiché** : aucune référence dans le
  code (recherche des immédiats 0x28 / −0x28 devant `call 0x16A`). Idem msg(37) « Wait a little
  minute, while I dig the Moria... » et msg(176) « Pepito := Ducon » (textes morts, sûr).

### 2.2 Création (0x447B, résumé ; règles détaillées dans la fiche personnage)

« personage standart ? (o/n) » : `UpCase(ReadKey) = 'O'` → For 16 (et Force max 16), Dex 14,
Int 14. Sinon : « Vous avez 44 point(s) à répartir » en ligne 1, libellés en (5,4) (5,5) (5,6),
saisie `ReadLn` d'entiers en (21,4) puis (21,5) ; le reste affiché en (11,1) ; Int = le reste.
**Aucun contrôle** des valeurs (voir Bugs). PV 12/12, nourriture 1000, soif 3000, debug := faux.
Départ : niveau 1, position y = 2·(Random(11)+1), x = 2·(Random(39)+1) (0xEED5).

## 3. Écran

Mode texte 80×25 (unité Crt, fenêtre pleine) :

| Lignes | Contenu |
|---|---|
| 1 | ligne de messages (débordement possible sur la ligne 2) |
| 2..24 | carte : case (y, x) en colonne x, ligne y+1 ; y = 1..23, x = 1..79 |
| 25 | barre d'état |

La carte de chaque niveau est un tableau 23×79 en tas (`ptr[ds:4 + 4·niveau]`, indice
(y−1)·79 + (x−1)) ; les cases vues sont dans `ds:070D + niveau·0x719 + y·79 + x`.

### 3.1 Messages (sûr)

`msg(n)` : avec m = |n| :
- m > 400 → MSG15[m−400] (`ds:E38D + 16·(m−400)`)
- m > 300 → MSG72[m−300] (`ds:BB5C + 73·(m−300)`)
- m > 100 → MSG30[m−100] (`ds:D64B + 31·(m−100)`)
- sinon → MSG50[m] (`ds:C449 + 51·m`)

`Write` à la position courante, sans retour à la ligne. Si n < 0 : `EffaceLigneMsg` **avant**,
puis `Encore` **après** (message bloquant).

`EffaceLigneMsg` (0x40) : GotoXY(1,1), ClrEol, puis écrit « Faim » si nourriture < 100,
« Soif » si soif < 400 (chacun suivi d'un espace). Appelé au début de chaque commande
(`LitCommande`, après la lecture de la touche) : le message d'un tour reste affiché jusqu'à la
touche suivante, et les messages du tour s'écrivent **à la suite** de « Faim Soif ».

`Encore` (0x1448) : écrit msg(192) « -- encore -- » à la suite, ClrEol, **attend Espace**
(toute autre touche est ignorée), puis si `WhereY = 2` (le message avait débordé sur la ligne 2)
`Redessine(1)`, sinon `EffaceLigneMsg`.

### 3.2 Barre d'état (0x296, sûr)

Sauve la position du curseur, GotoXY(1,25), écrit (largeurs Pascal = minimum, alignées à droite) :

```
"Niv " niveau:2 " Or" or:6 "   PV" pv:4 "/" pvmax:3 "   Int" int:3 "   Dex" dex:3
"   For" force:3 "   CA" (ca > 0 ? " +" : " ") ca:1 "   Exp " nivxp:2 "/" xp:4
```

puis ClrEol et restaure le curseur. Personnage standard :

```
Niv  1 Or     0   PV  12/ 12   Int 14   Dex 14   For 16   CA 0   Exp  1/   0
```

Colonnes (valeurs à leur largeur nominale) : « Niv » 1-4, niveau 5-6, « Or » 8-9, or 10-15,
« PV » 19-20, PV 21-24, « / » 25, max 26-28, « Int » 32-34, valeur 35-37, « Dex » 41-43, 44-46,
« For » 50-52, 53-55, « CA » 59-60, signe en 61 (espace ou « + » en 62), CA à partir de 62
(63 si positive), puis « Exp » et « niv/xp ». Tout champ qui dépasse sa largeur décale la suite.
« Niv » est le niveau du **donjon** ; « Exp a/b » = niveau d'expérience / points d'expérience.
Une CA négative s'écrit « CA -3 » (espace puis signe moins). Ordre affiché : Int, Dex, For.

### 3.3 Fiche de personnage `c` (0x4C49, sûr)

ClrScr, cadre double de la colonne 18 à 62 :

```
ligne 1  ╔═══ (43 ═) ═══╗
lignes 2-4 ║ fond vert (TextBackground 2) ║ ; nom centré en (40 − long(nom) div 2, 3), fond vert
ligne 5  ╠═ (21) ═╤═ (21) ═╣
ligne 6  ║ Niveau      :       │ Expérience  :       ║     valeurs en col 34 et 56
ligne 7  ╟─────┼─────╢
ligne 8  ║ Pts de vie  :       │ Maxvie      :       ║
ligne 10 ║ Force       :       │ Maxforce    :       ║
ligne 12 ║ Dextérité   :       │ Intelligence:       ║
ligne 14 ║ Or          :       │ C A         :       ║
ligne 15 ╚═ (21) ═╧═ (21) ═╝       (lignes 9, 11, 13 : séparateurs ╟─┼─╢)
```

Valeurs écrites sans largeur : (34,6) niveau d'XP, (56,6) points d'XP, (34,8) PV, (56,8) PV max,
(34,10) Force, (56,10) Force max, (34,12) Dex, (56,12) Int, (34,14) or, (56,14) CA.
Puis GotoXY(65,25), `Encore`, `Redessine(23)`. Aucune touche autre qu'Espace ne ferme la fiche.

### 3.4 Inventaire `i` / `*` (0x5FD2, sûr)

Inventaire vide : msg(189) (voir Bugs). Sinon, pour chaque objet k = 1, 2, … (ordre de la liste
chaînée `ds:B91E`) : GotoXY(1,k), ClrEol, lettre écrite sur 2 colonnes (« ␣a » … « ␣z » pour
k ≤ 26, « ␣A »… au-delà : chr(k + 0x40 − 26)), puis « /␣␣ » et la désignation (0x557C, voir fiche
objets), WriteLn. Exemple : ` a/  une ration alimentaire`. Après 24 et 48 lignes, s'il reste des
objets : GotoXY(65,25), `Encore`, ClrScr. Fin : GotoXY(1,25) ClrEol, GotoXY(65,25) `Encore`,
`Redessine(min(k, 23))`. La liste filtrée des invites « ( * pour la liste ) » (0x610B) a le même
format avec « /␣ ».

### 3.5 Liste des commandes `?` (0x6249, sûr)

ClrScr, msg(308) à msg(326) (MSG72[8..26]) une par ligne, avec une ligne vide avant 318
(mouvements) et avant 324 (touches Ctrl) ; GotoXY(65,25), `Encore`, `Redessine(23)`.

### 3.6 Manuel MORIA.TXT (E du menu, Ctrl+H en jeu ; 0x6921, sûr)

```
Assign(f,'moria.txt') ; Reset(f)            ($I−, répertoire courant)
si IOResult ≠ 0 : ClrScr ; msg(330) « Désolé: le fichier MORIA.TXT n'est pas sur votre disquette. » ; Encore ; fin
suite = vrai
tant que suite et non Eof(f) :
  ClrScr ; 24 fois : si non Eof : ReadLn(f, ligne: string[80]) ; WriteLn(ligne)
  GotoXY(40,25) msg(82) « tapez espace pour la suite, f pour finir »
  répéter c = ReadKey jusqu'à c ∈ {' ','f','F'} ; suite = (c = ' ')
```

Pages de 24 lignes, lignes tronquées à 80 caractères. **Le fichier n'est jamais fermé** (Bugs).
En jeu, Ctrl+H est suivi de `Redessine(23)`.

### 3.7 Tableau de chasse Ctrl+T (0x6A56, sûr)

```
ClrScr ; msg(182) « Tableau de chasse de » ' ' nom ; WriteLn ; WriteLn
x = 1, y = 3
pour i = 1..35, si symbole[i] ∉ {Ω (0xEA), ☺ (0x01)} et tués[i] > 0 :
  GotoXY(x,y)
  si article[i] ≠ '' (monstre non unique) : tués[i]:4 ' '
  si tués[i] > 1 et symbole = 'E' : « Yeux » sinon nom[i]          (les noms commencent par un espace)
  si tués[i] > 1 et symbole ∉ {'C','E'} : 's'
  WriteLn ; y++ ; si y > 23 : x += 39, y = 3
GotoXY(x,y) : « ␣␣Sauron » si tués[34] ≠ 0 ; y++ ; GotoXY(x,y) : « ␣␣Morgoth » si tués[35] ≠ 0
GotoXY(65,25) ; Encore ; Redessine(23)
```

Sauron et Morgoth (symboles Ω et ☺, ensemble `ds:B82F` posé en f98:FB07) sont exclus de la
boucle et listés à part, sans compte. Les uniques 29..35 ont un article vide (f98:105F6) : pas de
compte non plus. Exemple : `   3  Orcs`, ` Carcharoth`.

### 3.8 Son

- Ctrl+G inverse `ds:E539` (vrai au départ, f98:10E55). **Ce drapeau ne commande qu'un seul
  bip** : celui qui accompagne « Vous avez tué … » (0x7A02). Sûr.
- Bips toujours émis : 2 × BEL à la fin de chaque partie (`Fin`, 0x1B91), 4 × BEL à la victoire.
- Effet 0x54D2(f) (appelé par les attaques de monstres, f = 200 en 0x8995 et 80 en 0x8BF9) :
  8 fois, alterne ☺ / ☻ sur la case du joueur et appelle `Sound(i·f)` 500 fois (boucle d'attente),
  puis `NoSound`. Non coupé par Ctrl+G, durée dépendante du processeur (Bugs).

## 4. Boucle de jeu et commandes

### 4.1 Boucle des tours (0xF5F2, sûr pour l'ordre, détails des effets dans les autres fiches)

```
init (0xEED5) : position, niveau 1 (0x1A1A), barre d'état, enJeu = vrai
tant que enJeu :
  0xE28 (monstres / affichage)
  tour = vrai
  si nourriture > 4000 : FinDePartie('b')
  si non paralysé : LitCommande(→ tour)
  sinon : compteur de paralysie −1 ; à 0 : msg(177) « Vous pouvez bouger de nouveau. » + Encore
  si tour :
     faim/soif, minuteries d'effets (13 drapeaux B8EC + compteurs B8F9), lumière…
     si effet 0 actif (B8EC) : LitCommande + 0xE28 une 2e fois (tour supplémentaire)
     régénération, monstres (0xE193, deux fois si B916), anneaux…
  si non B8F0 : 0xD26A
```

### 4.2 Lecture et distribution d'une commande (0xF020, sûr)

```
si B914 (repos automatique après un escalier) : c = '.' ; B914 = faux   sinon c = ReadKey
EffaceLigneMsg
pasAgi = vrai                     (variable −5 du cadre de BoucleJeu)
si Int < 1 : FinDePartie('d')
si non enJeu : → fin (barre d'état seule)
distribution (table ci-dessous)
tour := (pasAgi = faux) ou c ∈ {'.','l','a','B','b','e','m','r','E','N','L','T','>','<'}
BarreEtat
```

Un déplacement (0xE96E) reçoit l'adresse de `pasAgi` et la remet à faux quand il agit. Les autres
touches hors de l'ensemble ne coûtent **aucun tour** (c, i, s, ?, R, h, Ctrl+…). Les touches de
l'ensemble coûtent un tour **même si l'action échoue** (« Vous n'avez rien à manger », `<` hors
escalier…). Touche inconnue : rien, pas de tour.

| Touche | Action | Procédure |
|---|---|---|
| `2` `4` `6` `8` | déplacement, direction (c − '0') div 2 = 1 bas, 2 gauche, 3 droite, 4 haut | 0xE96E |
| flèches (0, puis 'P' 'K' 'M' 'H') | idem : P→1, K→2, M→3, H→4 | 0xE96E |
| `.` | rester sur place (aucune procédure, coûte un tour) | — |
| `<` | descendre (voir 4.3) | 0xE7DA |
| `>` | monter ; au niveau 1 → **victoire** | 0x20DD, 0x1A1A |
| `Q` | abandon : « Vous désirez vraiment terminer ? » | 0x763D('Q') |
| Ctrl+S (0x13) | suicide : « Vous désirez vraiment en finir ? » | 0x763D('s') |
| Ctrl+P (0x10) | rafraîchir, sauf si aveugle (B8ED) ou B8EE | Redessine(23) |
| Ctrl+V (0x16) | EffaceLigneMsg + msg(418) « Version 4.1.1 » | 0x4B52 |
| Ctrl+G (0x07) | son oui/non | E539 |
| Ctrl+H (0x08) | manuel MORIA.TXT puis Redessine(23) | 0x6921 |
| Ctrl+T (0x14) | tableau de chasse | 0x6A56 |
| `?` | liste des commandes | 0x6249 |
| `l` | lire un parchemin, ignoré si aveugle (B8ED) | 0xD2BB('l') |
| `a` `B` `r` `E` `T` `L` `R` `b` | abandonner, brandir, revêtir, enfiler, lancer objet, lancer sort, renommer, boire | 0xD2BB(c) |
| `e` | enlever (« Que voulez vous enlever? (a - h - c - g) ») | 0x9F40 |
| `N` | enlever un anneau | 0xA74B |
| `m` | manger | 0xA45B |
| `h` | **non documentée** : marchand, seulement sur une case ¢ (0x9B) | 0x95EE |
| `i` `*` | inventaire | 0x5FD2 |
| `c` | fiche de personnage | 0x4C49 |
| `s` | ClrScr, AfficheScores (table en mémoire), GotoXY(65,25), Encore, Redessine(23) | 0x6F02 |

Touches de débogage (actives seulement si `B917` ≠ 0) :

| Touche | Effet |
|---|---|
| `I` | identifier (0xD2BB('I')) |
| `S` | éditeur d'état (0x65D3, ci-dessous) |
| `A` | dessine toute la carte du niveau (0x6887) |
| `O` | liste les objets du niveau : coordonnées, type, désignation, pagination (0x6431) |
| `%` | liste les monstres du niveau : symbole, 4 champs, objet porté, « x » « y », « dodo » s'il dort (0x62B7) |
| `5` | inverse le drapeau d'effet 7 (B8F3) |
| `µ` (0xE6) | inverse le drapeau d'effet 12 (B8F8) et met son compteur à 32767 |
| `C` | appelle 0xD81D, procédure vide |
| `<` `>` | prendre un escalier n'importe où (le test de case et de position est court-circuité) |

Éditeur `S` (0x65D3) : ClrScr, affiche « M/O » `E52F` `E531`, « N/E » nourriture et soif,
`B8C4`/`B8C6` et `B8C2`, puis le menu « v----->vie », « m----->max vie », « e----->niv
d'experience », « x----->pts d'experience », « f----->force », « s----->soif », « a----->armure »,
« d----->dexterite », « i----->intelligence », « o----->or » ; une touche, puis `ReadLn` d'un
entier dans le champ (`o` n'écrit que le mot bas de l'or), `Redessine(23)`.

**Activation du mode debug : aucune** (sûr). Les seuls accès à `ds:B917` dans tout l'exécutable
(recherche de l'octet d'adresse dans l'image) sont la mise à zéro de la création (0x4769) et
les 12 tests ci-dessus. Le mode n'est accessible qu'en modifiant la mémoire (débogueur de
l'auteur, probablement).

### 4.3 Escaliers (0xF141, 0xF1CA, sûr ; génération dans la fiche labyrinthe)

Les deux escaliers sont dessinés ∩ (0xEF). Positions : montant `ds:78ED + 4·niv` (y, x),
descendant `ds:792D + 4·niv` ; chaque niveau, y compris le 1, a les deux (0x3B34 ; pas de
descente au niveau 15).

- `<` : si case ≠ ∩ (ou drapeau B8F1, ou fonction 0x6D5(18) vraie) → rien, sans message. Sinon si
  position = escalier descendant → descente (0xE7DA(1)), repos automatique au tour suivant ;
  sinon msg(32) « Ce n'est pas un escalier de descente. »
- `>` : si case ≠ ∩ → rien. Si position = escalier montant : 0x20DD, niveau −1 ; si niveau > 0 :
  charge le niveau (0x1A1A), joueur posé sur **l'escalier descendant** du niveau supérieur,
  Redessine(23), repos automatique ; si niveau = 0 → `FinDePartie('g')` (victoire, niveau 0
  enregistré). Sinon msg(60) « Désolé, on ne peut pas remonter par là. »

**Aucun test du Silmaril** sur ce chemin : remonter l'escalier du niveau 1 suffit à « gagner »
(probable ; le Silmaril ne compte que par sa valeur en or, voir 5.1). À confirmer en jeu.

## 5. Fin de partie

### 5.1 Causes

`cause` est un entier : 1..35 = tué par le monstre n° cause, sinon un caractère. Le libellé vient
de `TexteCause(cause, mode)` (0x22C8) : mode 0 = table des scores, 10 = écran de fin (2e pers.),
35 = 3e personne (refus de nom). Pour un caractère, rang p = Pos(c, "fsezngrbaQ") (`ds:B9ED`,
f98:10AA9) et texte = msg(126 + mode + p) ; 'a' et 'd' sont traités à part.

| Cause | Origine (appelants) | Table (mode 0) | Écran de fin (mode 10) | 3e personne (mode 35) |
|---|---|---|---|---|
| 1..35 | coup d'un monstre (0x8074, 0x8C78) | tué par + monstre | Vous avez été tué par + monstre | a été tué par + monstre |
| `f` | faim (0xA586) | mort de faim | Vous êtes mort de faim | est mort de faim |
| `s` | Ctrl+S confirmé | mort de lassitude | Vous avez renoncé à la vie | est mort d'ennui |
| `e` | force ≤ 0 (0x81B0, 0xA52B, 0xA607, 0xA636, 0xCB60, 0xEC21) | mort d'épuisement | Vous êtes mort d'épuisement | est mort d'épuisement |
| `z` | soif (0xEFC7) | mort de soif | Vous êtes mort de soif | est mort de soif |
| `n` | noyade (0xEC97) | noyé | Vous vous êtes noyé | s'est noyé |
| `g` | sortie par le haut du niveau 1 | sorti de Moria | Vous avez gagné. | est sorti de Moria |
| `r` | PV ≤ 0 hors combat (0xF5E9) | mort stupidement | Vous êtes mort par imprudence | a manqué de points de vie |
| `b` | nourriture > 4000 (0xF61D) | mort de gourmandise | Vous êtes mort de boulimie | s'est fait éclater l'estomac |
| `a` | anneau de pouvoir (0xF7E5) | asservi par l'Anneau | msg(69) Vous êtes devenu esclave de l'Anneau | a été asservi par l'anneau |
| `d` | Int < 1 (0xF068, 0x81ED, 0xCD72) | devenu fou furieux | Vous êtes devenu fou | s'est mis à baver |
| `Q` | abandon (touche Q confirmée) | (jamais enregistré) | Vous avez abandonné | (msg 171 « Vous êtes évanoui. », jamais utilisé) |

Monstre (0x499 avec défini = faux) : article indéfini `ds:B67B + 5·i` (« une » pour les symboles
A C F s, « l' » pour 'a', « un » sinon, vide pour les uniques 29..35) puis le nom (qui commence
par un espace) : « tué par un Orc », « tué par Morgoth ».

### 5.2 Écran final (0x7364, sûr)

```
Delay(1000) ; ClrScr
pour chaque objet de l'inventaire de catégorie 8 avec champ +1 ≠ 0 : or += objet.valeur (+0x0D, longint)
GotoXY(20,2)
si cause = 'g' :
   ClrScr ; GotoXY(30,10) 4 × BEL, msg(142) « Vous avez gagné. » ; GotoXY(35,12) « Bravo. » WriteLn
sinon :
   GotoXY(15,3) TexteCause(cause,10) [monstre] « au niveau » niveau « avec » or msg(415) « pièces d'or »
   GotoXY(35,4) msg(419) « Quel Dommage ! » WriteLn
si cause ≠ 'Q' : ChargeScores, insertion (5.3)
AfficheScores (à partir de la ligne courante : 5 en cas de mort, 13 en cas de victoire)
si i < 16 et cause ≠ 0x20 : EcritScores
GotoXY(60,25) ; Encore ; enJeu := faux
```

Pas de pierre tombale ni d'épitaphe dessinée : la « tombe » promise par l'accueil se réduit à
cette ligne et à la table. L'écran de victoire n'affiche ni l'or ni le niveau. Ensuite `Fin`
(2 bips) et retour au menu.

## 6. Scores

### 6.1 En mémoire (sûr)

15 entrées `score[i]` à `ds:BA25 + 24·i`, i = 1..15 (l'entrée 0 est inutilisée) :

| Décalage | Type | Champ |
|---|---|---|
| +0x00 | string[15] (16 octets) | nom |
| +0x10 | integer | niveau du donjon |
| +0x12 | longint | or |
| +0x16 | integer | cause |

Case vide : nom '', or 0, cause 0x20.

### 6.2 Fichier MORIA4.SCR (sûr, vérifié sur l'exemple)

Fichier **texte** Turbo Pascal (`Text`), répertoire courant. Suite d'enregistrements de taille
variable, au plus 15, triés comme la table :

| Octet | Valeur |
|---|---|
| 0 | (or div 65536) mod 256 |
| 1 | (or mod 65536) div 256 |
| 2 | or mod 256 |
| 3 | 2·niveau + 50 |
| 4 | cause |
| 5 | contrôle = (long(nom) + ord(nom[1]) + cause + niveau + or) mod 256 |
| 6.. | nom (sans octet de longueur), puis CR LF |

Écriture (0x71A1) : `Rewrite`, puis pour i = 1..15 **tant que score[i].or ≠ 0** : 6 × `Write(f, chr)`,
`WriteLn(f, nom)` ; `Close`.

Lecture (0x6C94) :

```
Assign ; Reset ; si IOResult ≠ 0 → cases vides 1..15, Close
n = 1
tant que non Eof(f) et n ≠ 16 :
  Read(f, b0,b1,b2) ; or = b0·65536 + b1·256 + b2
  Read(f, b3) ; niveau = (b3 − 50) div 2        (idiv signé)
  Read(f, b4) ; cause = b4
  Read(f, b5)
  ReadLn(f, nom)                                 (string[15] : tronqué à 15)
  s = (or mod 65536) + niveau + cause + long(nom) + ord(nom[1])   en entier 16 bits signé
  si (s mod 256, reste signé de idiv) = b5 : n++    sinon l'entrée sera écrasée par la suivante
cases n..15 vidées ; Close
```

Exemple fourni (345 octets = 15 × 23, noms « Caliméro » complétés à 15 caractères) : contrôles
tous valides ; 6 victoires en tête (18827, 18397, 18230, 17791, 15467, 9206 pièces, niveau 0),
puis 9 morts par or décroissant : 18767 (`s`, niv 10), 17998 (`r`, niv 15), 16516 (Morgoth,
niv 15), 13091 (Ungoliant, 14), 11946 (Morgoth, 15), 8600 (Balrog, 13), 7923 (Sauron, 10),
5403 (Sauron, 11), 4146 (Nazgûl, 11). Le 5e nom est « ␣Caliméro » (espace devant), sans doute
pour contourner le refus des noms déjà présents.

### 6.3 Insertion (0x74D8, sûr)

```
i = 1
si cause = 'g' : tant que i < 16 et score[i].or > or et score[i].cause = 'g' : i++
sinon :          tant que i < 16 et score[i].cause = 'g' : i++
                 tant que i < 16 et score[i].or > or : i++
pour j = 15 jusqu'à i+1 : score[j] = score[j−1]          (la 15e est perdue)
si i < 16 : score[i] = {nom, niveau courant, or, cause}
```

Les victoires précèdent toujours les morts ; à or égal, la nouvelle entrée passe devant
(comparaison stricte). Comparaison longint signée.

### 6.4 Affichage (0x6F02, sûr)

À partir de la position courante :

```
'┌' 78 × '─' '┐'
'│' ; GotoXY(34, ligne) msg(123) « Table des scores » ; '│' sur 31 colonnes (donc en col 80)
'│' ; '│' sur 79 colonnes                                (ligne vide encadrée)
pour i = 1..15 tant que score[i].or > 0 :
  '│' nom ; GotoXY(20, ligne) TexteCause(cause, 0) [monstre]
  si cause ≠ 'g' : « au niveau » niveau
  « avec » or « pièce » + ('s' si or > 1) « d'or » ; ClrEol ; GotoXY(80, ligne) '│'
'└' 78 × '─' '┘'
```

Les caractères écrits en colonne 80 font passer le curseur à la ligne suivante (retour
automatique de Crt), ce qui enchaîne les lignes. Exemple : `│Caliméro       tué par Morgoth au
niveau 15 avec 16516 pièces d'or …│`.

## 7. Fichiers annexes

- **CHKLIST.CPS** (27 octets) : base de sommes de contrôle de Central Point Anti-Virus (CPAV),
  une seule entrée « MORIA4.COM ». Le jeu ne le lit pas : aucune chaîne « chklist » dans
  l'exécutable, seuls fichiers ouverts : `moria4.don`, `moria4.scr`, `moria.txt`. Sûr.
- **LABY.000 / .001 / .002** : morceaux de code Turbo Pascal d'une version antérieure (on y lit
  « moria2.don », « moria2.scr », « Le fichier des données ne m'est pas accessible », « fsezngrbaQ »,
  « dodo », « Yeux »). Aucune référence dans MORIA4.COM, et leur contenu ne s'y retrouve pas
  tel quel. Restes de développement, sans rôle. Sûr.

## Bugs

**Corrigés dans le remaster** : B1 à B10, B12, B14, B18, B19 (détail et tests dans [`bugs-corriges.md`](../bugs-corriges.md)).

1. **Ctrl+F annoncé, `Q` réel** (sûr). L'aide (MSG72[25]) dit « ^F abandonner la partie », mais
   0xF020 ne teste jamais 0x06 ; l'abandon est sur `Q` (non documenté), Ctrl+V et `h` aussi.
   **Corrigé** : Ctrl+F et `Q` abandonnent tous deux.
2. **Fichier de scores absent → écran muet** (probable). `ChargeScores` appelle `Close` même
   quand `Reset` a échoué : `Close` pose `InOutRes = 103`, et avec `$I−` toutes les écritures
   Pascal suivantes (le texte de l'écran passe par `Write`) sont ignorées jusqu'au prochain
   `IOResult`, que seul le manuel appelle. En fin de partie, `Rewrite` crée un fichier **vide**
   (ses `Write` sont ignorés aussi). **Corrigé** : nouveau format de scores (JSON), fichier absent = table vide.
3. **Victoire à 0 pièce d'or → table effacée** (probable). L'entrée est insérée devant toutes
   les morts ; affichage et écriture s'arrêtent à la première entrée dont l'or vaut 0 : le fichier
   réécrit ne garde que les victoires plus riches. Avec la victoire sans Silmaril (§4.3), on y
   arrive en remontant tout de suite. Correction : marquer les cases vides par le nom (ou un
   compteur), pas par l'or. **Corrigé** : une case vide est absente de la table.
4. **Mort par Saroumane non enregistrée** (sûr). `FinDePartie` n'écrit pas le fichier si
   cause = 0x20, valeur des cases vides, qui est aussi le n° 32 = Saroumane. Correction :
   utiliser une valeur de cause qui ne sert pas. **Corrigé** (nouveau format).
5. **Mort par le Voleur (cause 26 = 0x1A) : fichier tronqué** (probable). Le fichier est lu en
   mode texte : l'octet 0x1A (Ctrl+Z) est la fin de fichier de Turbo Pascal. Cet enregistrement
   et tous les suivants sont perdus au prochain chargement. Même risque pour tout octet d'or ou
   de contrôle égal à 0x1A (une chance sur 256 chacun). Correction : fichier binaire
   (`file of` / `BlockRead`) ou format texte lisible. **Corrigé** : JSON.
6. **Contrôle signé** (sûr). La somme de contrôle est faite en 16 bits signés et `idiv` rend un
   reste négatif dès que (or mod 65536) + … ≥ 32768 : l'entrée est rejetée au chargement (or
   entre environ 32 500 et 65 535 modulo 65 536). Correction : somme non signée, mod 256.
7. **Nom de 16 caractères** (sûr). On en saisit 16 mais le chargement les lit en string[15] :
   la longueur relue diffère, le contrôle échoue, l'entrée disparaît au chargement suivant.
   **Corrigé** : saisie limitée à 15.
8. **Or ≥ 16 777 216 tronqué** dans le fichier (3 octets) (sûr ; cas théorique).
9. **Manuel jamais fermé** (sûr). `Manuel` ne fait jamais `Close` : chaque consultation garde un
   handle DOS. Après une quinzaine (FILES=20), `Reset` échoue et l'on obtient « Désolé: le
   fichier MORIA.TXT n'est pas sur votre disquette. » **Corrigé** : le manuel est embarqué dans l'exécutable.
10. **Variable non initialisée après un abandon `Q`** (sûr). En 0x7613, `i` (−4) n'est pas
    initialisé quand cause = 'Q' : si la valeur résiduelle est < 16, la table (chargée au début
    de la partie) est réécrite. Effet bénin en pratique. **Corrigé** : rien n'est écrit pour 'Q'.
11. **Inventaire vide : « Vous avez atteint »** (sûr). 0x5FEC affiche msg(189) au lieu de
    msg(187) « Vous n'avez rien ! » (texte voisin). Correction : msg(187).
12. **Nom vide refusé avec un faux message sur Saroumane** tant que la table a une case vide,
    accepté sinon (sûr, §2.1). Le contrôle « Ca ne peut pas être votre nom ! » prévu par les textes
    n'est pas codé. **Corrigé** : le nom vide est refusé (msg 40).
13. **Création sans contrôle** (sûr). Force et Dex saisies ne sont pas bornées : Int = 44 − For −
    Dex peut être négative et le héros devient fou au premier tour (Int < 1 → 'd'). Une saisie
    non numérique pose `InOutRes = 106`, d'où le même effet d'écran muet que le bug 2 (probable).
    Correction : bornes et nouvelle saisie.
14. **Table de victoire qui défile** (probable). Après « Bravo. » la table commence ligne 13 :
    au-delà de 9 entrées elle dépasse la ligne 25 et fait défiler l'écran (le « Vous avez gagné »
    disparaît). **Corrigé** : la victoire s'affiche en lignes 2-3 et la table ligne 5.
15. **Barre d'état de 80 colonnes** (hypothèse) : la ligne fait 76 caractères à largeur nominale ;
    avec CA > 9, XP ≥ 10 000 et or ≥ 1 000 000, elle atteint la colonne 80 de la ligne 25 et fait
    défiler l'écran. Fiche `c` : un or de 7 chiffres ou plus déborde sur le séparateur │.
16. **Son** (sûr) : Ctrl+G ne coupe que le bip de mort d'un monstre ; l'effet 0x54D2 (bourdonnement
    et clignotement) n'est pas coupé et sa durée est une boucle de 500 appels à `Sound`, donc
    trop courte pour s'entendre sur une machine rapide. Correction : son soumis au drapeau, durée
    par `Delay`.
17. **Tours facturés aux échecs** (sûr, conception douteuse) : `<` hors escalier, `m` sans
    nourriture, etc. coûtent un tour car le coût dépend de la touche, pas du succès. À décider
    pour le remaster (garder pour la fidélité, ou ne compter que les actions réussies).
18. **Mort qui ne coupe pas le tour** (hypothèse). Après `FinDePartie('b')` (0xF614), la boucle
    appelle encore `LitCommande` (une touche est lue sans effet) ; si `tour` reste vrai, les
    traitements de fin de tour (faim, anneau 'a'…) peuvent tuer une seconde fois et produire un
    second écran de fin et une seconde insertion. **Corrigé** dans le remaster : la
    première fin compte et la partie ne bouge plus.

## À vérifier en jeu

- Supprimer (renommer) MORIA4.SCR, lancer, `S` puis `J` : écran muet (bug 2) ? Un MORIA4.SCR
  vide est-il créé en fin de partie ?
- Remonter l'escalier du niveau 1 sans Silmaril : « Vous avez gagné. » ? Avec 0 pièce d'or :
  la table est-elle vidée (bug 3) ?
- Saisir « Caliméro » avec la table d'exemple : refusé ou accepté ? Les noms y sont complétés à
  15 caractères, alors que le code lu n'en ajoute aucun : vérifier si le nom en mémoire est
  complété quelque part (affichage de la fiche, octets du fichier écrit).
- Nom vide avec une table incomplète : message « … a été tué par Saroumane au niveau 0. » ?
- Ctrl+F sans effet, `Q` qui abandonne ; Ctrl+V affiche « Version 4.1.1 » ; `h` sur ¢.
- Consulter le manuel (E) une vingtaine de fois : apparition du message « Désolé… » (bug 9).
- Inventaire vide (tout abandonner puis `i`) : « Vous avez atteint » (bug 11).
- Ctrl+G : seul le bip de mort d'un monstre disparaît ?
- Victoire avec une table pleine : défilement de l'écran (bug 14).
- Mort tuée par un Voleur : l'entrée et les suivantes disparaissent-elles au chargement suivant
  (bug 5) ?
19. **Flèches de l'aide inversées** (sûr) : MSG72[19] et [20] montrent « 4 ► gauche » et
    « 6 ◄ droite ». **Corrigé** dans `internal/langue/fr.txt`.
