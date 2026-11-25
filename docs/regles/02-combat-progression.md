# Règles — combat et progression du personnage (MORIA4.COM v4.1.1)

Fiche de rétro-ingénierie du sous-système « combat et progression ». Chaque règle porte
l'adresse du code qui la prouve (segment 0 de `principal.asm`) et un niveau de confiance :
**sûr** (lu instruction par instruction), **probable** (lu, mais un détail repose sur une
interprétation), **hypothèse** (déduit sans lecture complète).

Conventions : `Random(n)` = 0..n−1 (unité System 0x1162) ; `RandomR` = réel dans [0;1[
(0x1178). Les réels Turbo Pascal (6 octets) passés en registres ont été décodés à la main
(valeur = 2^(exposant−129) × 1,mantisse). Opérations réelles : 0xCA3 addition, 0xCA9
soustraction, 0xCBB division, 0xCC5 comparaison, 0xCC9 entier→réel, 0xCCD troncature.
Le programme est compilé avec contrôle d'intervalle `{$R+}` (appels 0x114C:0x285).

## 1. Variables du personnage (segment de données)

| Adresse | Rôle | Valeur initiale |
|---|---|---|
| 0xB870 / 0xB872 | PV / PV max | 12 / 12 |
| 0xB874 / 0xB876 | Force / Force max | 16 / 16 (standard) |
| 0xB878 / 0xB87A | Dextérité / Intelligence | 14 / 14 (standard) |
| 0xB87C / 0xB87E | CA de l'armure de corps / CA du heaume | 0 / 0 |
| 0xB880 | CA totale (= 0xB87C + 0xB87E, affichée) | 0 |
| 0xB882 | Classe d'arme (base de l'arme + enchantement, plafonnée) | 0 |
| 0xB884 | Enchantement de la cape elfique portée | 0 |
| 0xB886 | Points d'expérience | 0 |
| 0xB888 | Niveau d'expérience | 1 |
| 0xB88A (réel) | Reste fractionnaire du bonus d'expérience (amulette) | 0 |
| 0xB890 | Compte à rebours de régénération | 5 |
| 0xB892 | Nourriture (« faim ») | 1000 |
| 0xB909 | Soif = minuteur d'effet n° 8 (0xB8F9 + 2×8) | 3000 |
| 0xB8C0 / 0xB8C2 | Nombre d'objets / nombre de lignes d'inventaire | 3 / 3 |
| 0xB8C4 / 0xB8C6 | Poids porté / capacité | 6 / 38 |
| 0xB8C8 (longint) | Or | 0 |
| 0xB898 + 4(k−1) | Amulette de type k portée (k = 1 chance … 10 expérience) | aucune |
| 0xB938 + 4i, i = 1..[0xB936] | Anneaux portés (un par doigt) ; 0xB936 = nombre de doigts | 4 doigts |
| 0xB922 | Pointeur de l'arme en main | arc +0 |
| 0xE52D | Niveau du donjon (« Niv » de la barre d'état) | 1 |

Amulettes (ordre du fichier, 1-based) : 1 chance, 2 dessèchement, 3 monstres, 4 annulation,
5 faim, 6 force, 7 régénération, 8 vulnérabilité, 9 antimagie, 10 expérience.
Anneaux (1-based, 19) : 1 protéger l'armure, 2 conserver sa force, 3 ralentir la digestion,
4 augmentation des dégâts, 5 téléportation, 6 invisibilité, 7 protection, 8 identification,
9 régénération, 10 détection des trappes, 11 monstres, 12 coupe-doigt, 13 anti-feu,
14 chute de plume, 15 résurrection, 16 nage, 17 rayon X, 18 lévitation, 19 faiblesse.
(Le fichier compte 24 parchemins et non 23 : « d'intelligence » est le 24e parchemin.)

Fonctions d'anneau : `porte(t)` = 0x6D5 (vrai si un doigt porte un anneau de type t ; pour
t = 18 et 19 il faut en plus un enchantement > 0 ; pour t = 0, vrai si **un** anneau
quelconque est porté) ; `somme_ench(t)` = 0x84B (somme des enchantements des anneaux de
type t).

## 2. Création du personnage (0x447B) — sûr

```
remettre à zéro or et compteurs (0xB8C8..0xB8EB) ; XP := 0 ; niveau := 1
PV := 12 ; PVmax := 12                     # identiques quel que soit le choix
afficher « personage standart ? (o/n) » ; c := UpCase(ReadKey)
si c = 'O' :
    Force := ForceMax := 16 ; Dex := 14 ; Int := 14
sinon :
    reste := 44 ; afficher « Vous avez 44 point(s) à répartir »
    lire ForceMax (ReadLn entier) ; Force := ForceMax ; reste := reste − ForceMax
    afficher reste ; lire Dex ; reste := reste − Dex ; afficher reste
    Int := reste                           # non demandée : le solde va à l'intelligence
nourriture := 1000 ; soif := 3000 (drapeau d'effet 8 armé) ; compte de régénération := 5
4 doigts ; CA := 0 ; classe d'arme := 0 ; or := 0
inventaire : ration (type 1, poids 2),
             arc (type 7, sous-type 11, +0, poids 2),
             flèches (type 7, sous-type 12, +0, quantité 7 + Random(14) = 7..20, poids 2)
poids porté := 6 ; capacité := 38
```

- **Aucune validation** des valeurs saisies (pas de bornes, pas de boucle) : voir Bugs.
- Les PV de départ ne dépendent pas des caractéristiques.
- L'arc n'est **pas** en main au départ dans ce code (aucune affectation de 0xB922 ici) :
  hypothèse, à vérifier en jeu. L'or initial vaut 0 (sûr).
- Quantité de flèches : Random(14)+7 (l'observation « 13 flèches » est un tirage) — sûr.

## 3. Attaque du joueur au corps à corps (« moi_tape_mstr », 0x8573)

Déclenchée quand le joueur se déplace sur la case d'un monstre (0xE96E → 0xEAD3).

Champs de l'instance de monstre (copiés de la table à la création, 0x2D4D) : +0x0A PV
(table f15), +0x08 attaque (f13), +0x0C défense (f17), +0x0E nombre de dés de dégâts (f19),
+0x10 faces du dé (f1b), +0x14 dé de toucher (f1f), +0x06 XP (f11), +0x28 endormi (b28).

### Toucher — sûr

```
dexE := Dex ; si dexE = 0 : dexE := 1
si gantelets portés : sous-type 9 (dextérité) → dexE += 2
                      sous-type 10 (maladresse) → dexE −= 4, min 1
si arme en main :
    t := Random(dexE) + niveau + arme.ench − m.attaque − m.défense + 1
    si arme.sous-type ∈ {9 épée elfique, 13 dague elfique} : t += 3
sinon :
    t := Random(dexE) + niveau − m.attaque − m.défense + 1
touché si t > 0
```

Le niveau du monstre n'intervient que via ses deux champs `attaque` (f13) et `défense`
(f17) : « plus votre niveau est élevé par rapport à celui du monstre, moins vous le
raterez » est donc exact.

### Dégâts — sûr

```
forceE := min(Force, 25) ; si gantelets de force (sous-type 11) : forceE += 2
d := 0
si classe_arme ≥ 0 : d := Random((niveau × forceE) div 10 + classe_arme + 1) + 1
d := d + somme_ench(4)              # anneaux d'augmentation des dégâts
si d < 0 : d := 1
```

`classe_arme` (0xB882) = base[sous-type] + enchantement, fixée quand on brandit (0x9DDA),
puis plafonnée par 0x227B : 13 pour les sous-types 9..13 (épée elfique, hache, arc, flèche,
dague elfique), 10 pour les autres. Sans arme : 0.

| Arme (sous-type) | Base (classe) | Dégâts lancée (§4) |
|---|---|---|
| 1 poignard | 1 | 6 |
| 2 dague | 1 | 4 |
| 3 lance | 2 | 10 |
| 4 massue | 3 | 7 |
| 5 sabre | 4 | 8 |
| 6 cimeterre | 5 | 8 |
| 7 épée | 5 | 15 |
| 8 épée à deux mains | 6 | 18 |
| 9 épée elfique | 7 | 21 |
| 10 hache | 6 | 20 |
| 11 arc | 1 | 1 |
| 12 flèche | 0 | 3 |
| 13 dague elfique | 4 | 13 |
| 14 épée de glace | 5 | 19 |
| 15 épée vampirique | 5 | 19 |

(Tables lues dans MORIA4.DON par le chargeur : base en ds:0x9E7B + 4×st, 0x107DE ;
dégâts lancés en ds:0x9EDD + 2×st, 0x1089E.) L'épée à deux mains n'a **aucune** règle
particulière au combat (seulement sa base 6) — sûr pour le combat.

### Cas particuliers selon le monstre (0x877D..0x8C7E) — sûr

| Monstre | Effet |
|---|---|
| Morgoth (0xEA), Ungoliant (0xE8) | annule l'accélération du joueur ; si arme.ench < 5 : d := 2 ; Morgoth « en rage » (+0x22) lâche l'objet qu'il porte si l'arme est une dague ou une dague elfique |
| Sauron (symbole 0x01) | si PV < 40 et porte l'objet (type 4, sous-type 6) : fuite/téléportation ; si arme.ench < 3 : d := 1 |
| Saroumane (0xE4) | si `RandomR < 0,3 − (cape + antimagie)/20` : s'il a moins de 25 PV il se téléporte (0x7923 ×4 puis repositionnement), sinon il lance un sort au hasard (Random(5) : désorientation 5..15 t, ralentissement 5..10 t, hallucination 10..19 t, cécité 5..10 t, amnésie 12..23 t) ; dans ce cas seulement, si arme.ench < 4 : d := 1 |
| Huorn (H) | hache : dégâts doublés |
| Balrog (B), Sauron | épée de glace : dégâts doublés |
| Succube (s) | si arme.ench < 4 : d := 1 |
| Dragon (D), Dragon ailé (0x92) | épée de glace : dégâts doublés ; puis riposte de feu si `RandomR > (cape + antimagie)/20 + 0,7` : Σ_{i=1..f19}(1 + Random(f1b)), divisé par 3 (+1) avec l'anneau anti-feu |

(`antimagie` = 1 si l'amulette d'antimagie est portée.) Ensuite `m.PV −= d`. Épée
vampirique : si Random(4) = 0, `PV := min(PV + d div 2, PVmax)`. Si `m.PV < 1` : mort du
monstre (§6). Sinon le Huorn et l'Œil se réveillent (+0x22 := 1).

### Messages

- Touché : « Vous frappez » + nom (msg 185) ; si aveugle : « Vous tapez sur quelque chose. »
- Raté : « Vous manquez » + nom (msg 188) ; si aveugle : « Vous loupez le monstre. »
  (le manuel cite « Vous ratez le monstre », texte d'une autre version).
- Un monstre touché est réveillé (+0x28 := 0).

### Le « bonus de dégâts » de « . » — sûr

La commande « . » (et la touche 5) ne fait que passer le tour (0xF020 : « . » appartient à
l'ensemble des commandes qui consomment un tour, sans autre effet). **Aucun bonus de
dégâts** n'est accordé à un monstre parce qu'on fonce dessus : se déplacer sur un monstre
déclenche simplement l'attaque du joueur décrite ci-dessus. La seule « riposte » liée à
l'attaque est le souffle des dragons. L'affirmation du manuel n'a pas d'équivalent dans
la v4.1.1.

## 4. Lancer un objet — commande T (0xB8C7) — sûr

```
portée := Random(Force div 4 + 1) + Force div 4 + 1       # Force 16 : 5..9
direction demandée (0xA85C)
trajet (0xA91F) : avancer case par case depuis le joueur tant que
    pas < portée, case de décor ∈ ensemble « praticable » (ds:0xB76F) et pas de monstre ;
    si la case d'arrêt n'a pas de monstre : reculer d'une case
d := |Δx| + |Δy| entre le joueur et la case d'arrêt
si pas de monstre :
    si case d'arrêt = case du joueur : « Vous ne pouvez rien lancer dans cette direction »
    sinon : l'objet est posé à la case d'arrêt (0xB711)
sinon :
    si d ≤ 1, monstre éveillé et symbole hors de l'ensemble ds:0xB80F :
        « Le monstre vous gêne ! » (rien n'est lancé)
    p := (niveau + Dex − m.attaque − d) / 50 + 0,4
    si RandomR < p :                                       # touché
        réveille le monstre ; « Vous avez atteint » + nom (ou msg 187 si aveugle)
        l'objet est retiré de l'inventaire (une unité d'une pile) et DÉTRUIT
        arme : si flèche ET arc en main :
                   m.PV −= 6 + Random(7) + flèche.ench + arc.ench
               sinon : m.PV −= dégâts_lancés[sous-type] (table §3)
        armure : m.PV −= armure.ench + CA_base[sous-type]
        autre objet : m.PV −= 1
        si m.PV ≤ 0 : mort du monstre avec XP (§6)
    sinon : « Vous manquez » + nom ; l'objet tombe sur la case du monstre (0xB711)
```

- Les flèches touchant leur cible sont **consommées** ; ratées, elles tombent au sol et se
  ramassent.
- La dextérité n'est pas plafonnée ici (contrairement au corps à corps, pas de gantelets).
- Lancer l'arme en main la retire de la main (0x8BD, refusé si elle est maudite).

## 5. Attaque des monstres (« mstr_tape_moi », 0x7EBC)

### Ordre du tour (boucle principale 0xF5F2) — sûr

1. Si nourriture > 4000 : mort de gourmandise.
2. Tour du joueur (0xF020) ; paralysé ou évanoui : le tour passe sans commande.
3. Si le joueur a consommé un tour : génération de monstres (§8), faim/soif, minuteurs
   d'effets, tour supplémentaire du joueur s'il est accéléré, régénération, **puis**
   déplacement des monstres (0xE193) — deux fois si le joueur est ralenti.

Le joueur frappe donc toujours le premier. Un monstre attaque quand son déplacement vers
le joueur tombe sur la case du joueur (0xE112). Il n'y a **pas de champ de vitesse** :
chaque monstre agit une fois par tour ; un monstre ralenti (+0x25) une fois sur deux, un
monstre accéléré (+0x24) deux fois (0xE657..0xE7A4). Chauve-souris et Air se déplacent au
hasard une fois sur deux.

### Toucher — sûr

```
t := Random(m.dé_toucher /f1f/) + m.attaque /f13/ − niveau − CA + 1
si parchemin de protection actif (drapeau 11, 70..119 tours) : t −= 8
t −= somme_ench(7)                          # anneaux de protection
si amulette de vulnérabilité : t += Random(5) + 1
touché si t > 0 ; sinon « <nom> rate .. »
```

### Dégâts — sûr

```
« <nom> frappe.. »
si m.faces /f1b/ ≠ 0 : répéter m.nb_dés /f19/ fois : PV −= 1 + Random(m.faces)
```

L'armure ne réduit **pas** les dégâts : la CA ne joue que sur le toucher. Exemples : Rat
1d2 (f19 = 1, f1b = 2), Air 3d4, Troll 10d2, Morgoth 10d10, Glaurung 15d3.
Œil, Fée et Voleur (f19 = f1b = 0) ne blessent pas (ils volent, fascinent…).

Si `PV < 1` : on cherche un anneau de résurrection (type 15, enchantement > 0) aux doigts
1 à 4. S'il existe : `PVmax := PVmax − 5 − Random(6)` ; `PV := PVmax` ; ForceMax −= 2 ;
Force −= 2 ; Int −= 1 ; l'anneau perd 1 d'enchantement. Sinon : mort « tué par <monstre> ».

### Effets spéciaux au contact (même routine) — sûr, seuils décodés

| Monstre | Effet |
|---|---|
| Galgal (G) | 25 % : Force −1 (« Vous vous sentez affaibli. ») |
| Nazgûl (N) | 10 % : Force −1 |
| — anneau « conserver sa force » | annule 90 % des pertes ci-dessus |
| (Force < 0 après la perte) | mort d'épuisement |
| Loup-garou (0x9C) | 15 % : Dex −1 (« Votre bras s'alourdit . ») |
| Oliphant (0x9E) | 4 % : Int −1 (« plus bête ») ; Int < 1 → devenu fou |
| Succube (s) | 30 % : XP −= 10 + Random(10) ; perte d'un niveau si XP < palier précédent |
| Mewlip (M) | rouille de l'armure (0x7849) |
| Œil (E) | Random(5) ≤ 3 : prise de volonté / fascination |
| Voleur, autres | vol (objet, or) — hors de cette fiche |

Les pertes de Force par les monstres ne touchent que la Force courante, pas ForceMax.

## 6. Expérience

### Gain à la mort d'un monstre (0x79EA, branche « avec XP ») — sûr

**Correction (vérifiée dans le code)** : le champ f11 n'est pas utilisé. 0x79EA appelle d'abord
0x1D47 (en 0x7B56), qui écrase +0x06 par la formule de la fiche 04 §5.4 ; c'est cette valeur
qui entre ci-dessous dans `x`.

```
x := m.xp (f11)
si amulette d'expérience : frac := frac + x / 5
x := x + trunc(frac)
écart := XP_palier[niveau] − XP_palier[niveau − 1]
si x > écart / 2 : x := écart div 2                # plafond par victime
XP := XP + x + trunc(frac)                         # trunc(frac) compté deux fois (bug)
frac := frac − trunc(frac)
si XP < 0 : XP := 0
si XP ≥ XP_palier[niveau] : passage de niveau (0x772E)
compteur de chasse[type] += 1 ; redessiner la barre d'état
```

Le plafond limite le gain d'une victime à la moitié de l'écart du palier courant (niveau 1 :
5 XP au plus). Un seul passage de niveau par victime.

### Paliers (0x10A12) — sûr

`XP_palier[0] = 0` ; `XP_palier[i] = a_i × b_i` lus en paires, pour **i = 1..14** :
10, 20, 40, 80, 160, 320, 640, 1280, 2200, 3700, 6000, 9000, 14000, puis **810** (voir
Bugs : la 14e paire est lue dans le CR LF de fin de ligne, (13−40)×(10−40) = 810).
Le palier i est le seuil pour quitter le niveau i : niveau 2 à 10 XP, … niveau 14 à 14000.

### Passage de niveau (0x772E) — sûr

```
si niveau ≥ 14 : rien
niveau += 1 ; « Bienvenue au niveau N »
r1 := Random(niv_donjon) div 2 ; r2 := Random(niveau) ; r3 := Random(6)   # dans cet ordre
PVmax := PVmax + 1 + (r3 + 1) + (r2 + 1) + r1
PV := PV + 1 + Random(niveau + 6 + niv_donjon) ; PV := min(PV, PVmax)
```

Pas de gain de Force, Dex ni Int. Niveau maximal : 14.

### Perte de niveau (0x77FE ; succube, potion) — sûr

```
« Vous vous sentez très maladroit. »
si niveau ≠ 1 : niveau −= 1
PVmax := PVmax − 3 − Random(niveau + 6) ; PV := min(PV, PVmax)
```

### Affichage de l'expérience dans la barre d'état (0x296) — sûr

La ligne 25 est écrite ainsi (largeurs Turbo Pascal entre crochets) :

```
"Niv " niv_donjon:2 " Or" or:6 "   PV" PV:4 "/" PVmax:3 "   Int" Int:3 "   Dex" Dex:3
"   For" Force:3 "   CA" (" +" si CA > 0 sinon " ") CA:1 "   Exp " niveau:2 "/" XP:4
```

Le bloc « Exp » affiche **niveau/points** (0xB888 puis 0xB886), alors que PV (et la fiche
Force/Maxforce) suivent la convention **courant/maximum**. C'est ce que le manuel note
« (b/a) ...BUG... » : la valeur que le lecteur attend en premier (les points) est en
second, et le second nombre n'est pas un maximum. Ce n'est pas un défaut de calcul :
les deux nombres sont justes, seule la présentation est trompeuse. Correction proposée
pour le remaster : afficher `Exp <points>/<palier suivant>` et le niveau à part (ou
`Niv.exp`), par exemple `Exp 3/10 (n1)`. Défauts annexes du même affichage : un XP négatif
(succube, §Bugs) s'affiche tel quel ; au-delà de 9999 XP le champ déborde de 4 à 5
caractères et décale la fin de ligne.

## 7. Régénération, faim, soif, encombrement

### Régénération des PV (0xF743) — sûr

À chaque tour consommé : si `compte = 0` et `PV < PVmax` : `PV += 1` et
`compte := (15 − niv_donjon) div 2` ; sinon si `compte > 0` : `compte −= 1`.
Soit 1 PV tous les `(15 − niv) div 2 + 1` tours : 8 tours au niveau 1, 1 tour aux niveaux
14 et 15. Le déplacement n'est pas requis : tout tour consommé (y compris « . ») régénère.
L'anneau de régénération n'intervient nulle part dans cette boucle (hypothèse forte : il
est sans effet sur les PV).

### Faim (0xA518, appelée à chaque tour consommé) — sûr

```
si Force = 0 : mort d'épuisement
digérer := vrai
si anneau « ralentir la digestion » et Random(4) ≠ 0 et pas d'amulette de faim : digérer := faux
si digérer : si amulette de faim : faim := (faim div 2) × 2 − 2  sinon faim −= 1
si faim < −200 : mort de faim
sinon si faim < 0 : si RandomR > faim/300 + 1 : « Vous êtes évanoui. » (1 tour paralysé)
                    # probabilité −faim/300 par tour
sinon si faim < 50 : si faim mod 25 = 0 : Force −= 1 ; si Force = 0 : mort d'épuisement
sinon si faim = 50 : « Vous commencez à être affaibli. » ; Force −= 1 ; idem
sinon si faim = 100 : « Vous commencez à avoir faim ... »
```

La faim coûte donc 1 point de Force à 50, 25 et 0 (3 au plus), seulement la Force
courante ; **manger ne la rend pas** (contrairement au manuel). Préfixe « Faim » devant
chaque message (0x40) tant que faim < 100.

### Manger — commande m (0xA45B) — sûr

```
si aucune ration (compteur 0xB8CC = 0) : « Vous n'avez absolument rien à manger. »
mauvaise := RandomR < 0,08
si mauvaise et amulette de chance : mauvaise := RandomR > 0,8     # 1,6 % au total
si mauvaise : « Pouâh! Quelle horreur! » ; Force −= 1 ; pas de nourriture
sinon : q := 800 + 100 × Random(4) ; faim += q ; message 48 + q div 100 :
        800 « Beuh.. ça a vraiment un goût abominable. »
        900 « Bof ! Pas terrible, mais enfin... »
        1000 « Mmm...  Pas mauvais du tout. »
        1100 « Ah bravo !  Mes compliments au Chef ! »
la ration est consommée dans tous les cas
```

La ration mangée est le **premier** objet de l'inventaire (0xB91E), supposé être de la
nourriture (liste triée par type). Boulimie : si faim > 4000 au début d'un tour → « mort
de gourmandise ». Depuis 1000, trois rations à 1100 suffisent.

### Soif — sûr

La soif est le minuteur d'effet n° 8 : décrémentée de 1 par tour consommé par la boucle
générique des effets (0xF697). À 400 : « Vous commencez a avoir soif. » ; à 100 : « A boire,
vite, par pitié ! » ; à 0 : mort de soif (0xEF1D, cause 'z'). Préfixe « Soif » tant que
soif < 400. Boire : marcher dans l'eau (case 0xF7) quand soif < 400 remet 3000 ; toute
potion bue ajoute 200 + Random(100) ; la potion désaltérante ajoute en plus 400 + Random(200).
Pas de plafond.

### Poids et encombrement (0xD7C9, à chaque déplacement) — sûr

```
capacité := max(15, 2 × Force + 6)          # Force 16 : 38
si poids porté > capacité : « Vous êtes trop chargé, vous devez laisser du matériel. »
                            puis invite « abandonner » forcée
```

Chaque objet a un poids (+0x0B ; 2 pour les objets de départ) ; une pile compte un seul
poids (probable : 0x16F0 ne retire le poids d'une unité que pour les objets non empilables).
La Force agit donc sur le poids transportable, pas sur un nombre d'objets. Le nombre
d'objets (0xB8C0) sert à la noyade : en traversant l'eau avec ≥ 20 objets, noyade si
`RandomR > (30 − n)/10` (anneau de nage ou amulette de chance à 80 % protègent).

## 8. Mort, causes et score

Causes (code passé à 0x7364 ; texte choisi par 0x22C8 via la chaîne « fsezngrba » en
ds:0xB9ED) :

| Code | Cause | Déclencheur |
|---|---|---|
| 1..35 | tué par <monstre> | PV < 1 au contact, souffle de dragon |
| 'f' | mort de faim | faim < −200 |
| 's' | mort de lassitude (« Vous avez renoncé à la vie ») | suicide ^S |
| 'e' | mort d'épuisement | Force = 0 (faim) ou < 0 (Galgal, Nazgûl), eau empoisonnée |
| 'z' | mort de soif | soif = 0 |
| 'n' | noyé | eau, ≥ 20 objets |
| 'g' | sorti de Moria — « Vous avez gagné. » | escalier de sortie |
| 'r' | mort stupidement (imprudence) | 0xF5DC |
| 'b' | mort de gourmandise (boulimie) | faim > 4000 |
| 'a' | asservi par l'Anneau | anneau d'invisibilité épuisé |
| 'd' | devenu fou | Int < 1 (testé à chaque commande, 0xF054) |
| 'Q' | abandon (^F / Q) | pas d'entrée au tableau |

Score (0x7364) : **or + valeur des gemmes** portées (objets de type 8 non nuls, longint +0x0D).
Table de 15 entrées (ds:0xBA25, 24 octets : nom[15], niveau du donjon, or, cause). Les
vainqueurs (cause 'g') sont classés avant tous les morts, puis par or décroissant ; à or
égal, le nouveau passe devant. Le niveau d'expérience n'entre pas dans le score.

## Bugs

**Corrigés dans le remaster** : B1, B2, B3, B4, B5, B6, B7, B9, B11, B12, B13, B14 (détail et tests dans [`bugs-corriges.md`](../bugs-corriges.md)).

1. **Palier 14 lu hors données** (0x10A12) — la boucle lit 14 paires alors que le fichier
   n'en contient que 13 : la 14e est faite du CR LF, soit 810. Au niveau 14, le plafond par
   victime vaut `(810 − 14000) div 2 = −6595` : **chaque victime fait perdre l'expérience**
   (ramenée à 0). Correction : 13 paliers, niveau maximal 14 sans palier suivant, gain non
   plafonné (ou plafonné sur le dernier écart) au niveau maximal.
2. **Bonus d'amulette d'expérience compté deux fois** (0x7BB5 et 0x7C45) : `trunc(frac)`
   est ajouté à la valeur du monstre puis de nouveau au total. Correction : l'ajouter une
   seule fois (après plafonnement ou avant, au choix, mais une fois).
3. **Aucune validation à la création** (0x45C7..0x467E) : force, dextérité et solde
   d'intelligence peuvent être nuls, négatifs ou > 44. Conséquences : Int ≤ 0 → « devenu
   fou » au premier tour ; Force 0 → mort d'épuisement au premier tour ; Force négative
   n'est jamais mortelle (test `= 0`) ; une Dex négative passe à `Random(Word)` et donne un
   toucher quasi certain. **Corrigé** dans le remaster : chaque caractéristique ∈ [3 ; 18], somme =
   44, avec nouvelle saisie en cas d'erreur.
4. **Pointeur d'arme nul lu** (0x8871, 0x8B1E, 0x8B35, 0x8B5C, 0x8B9D…) : contre Morgoth,
   Ungoliant, Sauron, Saroumane, Huorn, Balrog, Succube et dragons, le code lit
   l'enchantement et le sous-type de l'arme sans vérifier qu'il y en a une ; à mains nues
   il lit la table des vecteurs d'interruption (0000:0001…). Correction : sans arme,
   enchantement 0 et sous-type 0.
5. **Anneaux de résurrection lus sur des doigts vides** (0x802F) : même lecture d'un
   pointeur nul, et boucle figée à 4 doigts alors que le nombre de doigts est variable
   (0xB936). Correction : ignorer les doigts vides, boucler jusqu'à 0xB936.
6. **Message faux au lancer quand on est aveugle** (0xBA16) : msg 187 « Vous n'avez rien ! »
   au lieu du msg 186 « Vous avez atteint un monstre. » (indice décalé de 1).
7. **Objet lancé qui retombe trop court** (0xA9EC) : si la portée est épuisée sur une case
   libre, l'objet recule quand même d'une case (le recul n'est voulu que contre un mur).
   Correction : ne reculer que si la case d'arrêt n'est pas praticable.
8. **Amulette de dessèchement sans effet** (0xA657) : `soif := (soif div 2) × 2` ne fait
   qu'arrondir au pair. Intention probable : `soif −= 2` par tour (comme l'amulette de faim)
   ou une division par 2. À trancher.
9. **Messages de la potion désaltérante inversés** (0xCF11) : « Hips ! Oh , pardon ... »
   quand on a soif (< 400), « Ahh! Ça fait vraiment du bien! » quand on n'a pas soif.
   Correction : inverser le test.
10. **Force perdue par la faim jamais rendue** — contredit le manuel (« jusqu'à ce que vous
    ayez mangé »). Correction proposée : rendre en mangeant la Force perdue par la faim
    (mémoriser cette perte à part).
11. **XP négative possible** (succube, 0x821B) : pas de remise à 0, l'affichage devient
    négatif. Correction : `XP := max(0, XP)`.
12. **Perte de niveau au niveau 1** (0x77FE) : le niveau ne baisse pas mais PVmax baisse
    quand même, sans plancher ni contrôle de mort. Correction : PVmax ≥ 1, et ne rien
    retirer si le niveau ne baisse pas.
13. **Affichage de l'expérience** (0x3C3..0x408) : ordre niveau/points contraire à la
    convention courant/maximum (cf. §6). **Corrigé** : la barre montre `Exp points/palier suivant` (le niveau reste sur la fiche `c`).
14. **`porte(0)` toujours vrai si un anneau quelconque est porté** (0x71D) : le type 0
    sert de « au moins un anneau » ; inoffensif tant que les types sont 1-based, à ne pas
    reproduire.

## À vérifier en jeu (DOSBox)

- L'arc est-il en main au départ (inventaire « (en service) ») ? Le code de création ne
  renseigne pas 0xB922 ; la classe d'arme vaut 0.
- Saisie non numérique à la création : erreur d'exécution (I/O) ou valeur 0 ?
- Création avec Int = 0 (par ex. 30/14) : mort immédiate « devenu fou » ?
- Gain d'XP au niveau 1 : un Rat (f11 = 1) donne 1, un Air (f11 = 28) donne 5 (plafond).
- Régénération : 1 PV tous les 8 tours au niveau 1 du donjon, en restant sur place.
- Messages « Faim »/« Soif » en tête de ligne 1 sous 100 / 400.
- Trois rations d'affilée depuis le début → « mort de gourmandise » au tour suivant.
- Lancer : portée 5..9 avec Force 16 ; une flèche qui touche disparaît, une qui rate tombe.
- Le joueur aveugle qui touche au lancer voit-il bien « Vous n'avez rien ! » (bug 6) ?
- Barre d'état réelle : `Exp  1/   0` (largeurs 2 et 4) au départ.
- Contenu des ensembles ds:0xB76F (cases praticables au lancer) et ds:0xB80F (monstres
  qu'on peut viser au contact / volants), non initialisés dans l'image : à lire en mémoire.
