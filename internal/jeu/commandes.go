package jeu

// Commandes d'objets : sélection commune (0xD2BB), manger, abandonner, brandir, revêtir,
// enlever, enfiler (regles/03 §5 et regles/06).

// Messages de la sélection et des commandes d'équipement.
const (
	msgPlusRienAbandon = 75
	msgCaseOccupee     = 76
	msgPlusRienSac     = 11
	msgPasParchemin    = 1
	msgPasPotion       = 22
	msgPasBaguette     = 27
	msgPasAnneau       = 34
	msgOuLeMettre      = 154
	msgRienABrandir    = 174
	msgPasArmure       = 35
	msgToutCeQuIlFaut  = 89
	msgListe           = 193
	msgPasDeCeNom      = 301
	msgLireNourriture  = 4
	msgBoireNourriture = 102
	msgRienALire       = 302
	msgBoireCa         = 26
	msgMagicien        = 305
	msgSouffrir        = 33
	msgPasUneArme      = 68
	msgJamaisEnfiler   = 46
	msgRienAManger     = 25
	msgPouah           = 197
	msgLaissez         = 118
	msgSortEmpeche     = 79
	msgAnneauMaudit    = 78
	msgDejaEnMain      = 120
	msgMaintenantArme  = 175
	msgMaintenantPorte = 122
	msgTropPetite      = 200
	msgDeuxTetes       = 201
	msgPasPlusDUne     = 121
	msgPasDArmure      = 70
	msgQueEnlever      = 87
	msgPasEnPortez     = 203
	msgEnsorcelee      = 327
	msgTordreCou       = 88
	msgPortiez         = 184
	msgDejaEnfile      = 31
	msgEnfile          = 156
	msgAucunAnneau     = 29
	msgLequel          = 157
	msgPasACetteMain   = 28
	msgAviez           = 421
	msgUnPeuNourriture = 183
	forceMaxArmure     = 28
)

// Commandes d'objets (touche d'origine en commentaire).
const (
	CmdManger     TypeCommande = iota + CmdAbandonner + 1 // m
	CmdBoire                                              // b
	CmdLire                                               // l
	CmdLaisser                                            // a : abandonner un objet
	CmdBrandir                                            // B
	CmdRevetir                                            // r
	CmdEnlever                                            // e : enlever une armure
	CmdEnfiler                                            // E
	CmdOterAnneau                                         // N
	CmdRenommer                                           // R
	CmdBaguette                                           // L
	CmdLancer                                             // T
	CmdRepondre                                           // réponse à la question en attente
)

// Questions sur les objets.
const (
	// QuestionObjet : une lettre du sac (Commande.Lettre ; 0 annule).
	QuestionObjet Question = iota + QuestionAbandonForce + 1
	// QuestionPiece : a, h, c ou g (armure, heaume, cape, gantelets).
	QuestionPiece
	// QuestionDoigt : 1..Doigts.
	QuestionDoigt
	// QuestionDirection : Commande.Direction (0 annule).
	QuestionDirection
	// QuestionNom : Commande.Texte, nom donné à un type d'objet (vide = pas de nom).
	QuestionNom
)

// selection reproduit les contrôles et l'invite de 0xD2BB ; la lettre arrivera par
// CmdRepondre.
func (p *Partie) selection(c TypeCommande) {
	if n := p.controleSelection(c); n != 0 {
		p.msg(n)
		return
	}
	p.effacerLigne()
	p.msg(invites[c])
	p.msg(msgListe)
	p.attente, p.attenteCmd = QuestionObjet, c
}

var invites = map[TypeCommande]int{
	CmdLire: 2, CmdBoire: 23, CmdLancer: 178, CmdBaguette: 158, CmdEnfiler: 155,
	CmdBrandir: 67, CmdRevetir: 61, CmdRenommer: 63, CmdLaisser: 77, cmdIdentifier: 66,
}

// cmdIdentifier : la sélection du parchemin d'identification (« I » de l'original).
const cmdIdentifier TypeCommande = 255

func (p *Partie) compte(c Categorie) int {
	n := 0
	for _, o := range p.sac {
		if o.Categorie == c {
			n += unites(o)
		}
	}
	return n
}

func (p *Partie) controleSelection(c TypeCommande) int {
	eq := &p.equipement
	switch c {
	case CmdLancer, CmdRenommer, CmdLaisser:
		if len(p.sac) == 0 {
			return msgPlusRienAbandon
		}
		if c == CmdLaisser && p.Etage().objetEn(p.Joueur.Position) != nil {
			return msgCaseOccupee
		}
	case cmdIdentifier:
		if len(p.sac) == 0 {
			return msgPlusRienSac
		}
	case CmdLire:
		return siVide(p.compte(CatParchemin), msgPasParchemin)
	case CmdBoire:
		return siVide(p.compte(CatPotion), msgPasPotion)
	case CmdBaguette:
		return siVide(p.compte(CatBaguette), msgPasBaguette)
	case CmdEnfiler:
		if p.compte(CatAnneau) == 0 {
			return msgPasAnneau
		}
		if p.doigtLibre() == 0 {
			return msgOuLeMettre
		}
	case CmdBrandir:
		return siVide(p.compte(CatArme), msgRienABrandir)
	case CmdRevetir:
		if p.compte(CatArmure) == 0 {
			return msgPasArmure
		}
		if eq.Armure != nil && eq.Heaume != nil && eq.Cape != nil && eq.Gantelets != nil {
			return msgToutCeQuIlFaut
		}
	}
	return 0
}

func siVide(n, msg int) int {
	if n == 0 {
		return msg
	}
	return 0
}

func (p *Partie) doigtLibre() int {
	for k := 1; k <= p.Joueur.Doigts; k++ {
		if p.equipement.Anneaux[k] == nil {
			return k
		}
	}
	return 0
}

// ListeDeLaQuestion dit quelle liste montrer quand le joueur tape « * » : toute la liste
// (inventaire) ou une catégorie seulement (liste filtrée 0x610B).
func (p *Partie) ListeDeLaQuestion() (cat Categorie, filtree bool) {
	filtres := map[TypeCommande]Categorie{
		CmdLire: CatParchemin, CmdBoire: CatPotion, CmdBaguette: CatBaguette,
		CmdEnfiler: CatAnneau, CmdBrandir: CatArme, CmdRevetir: CatArmure,
	}
	cat, filtree = filtres[p.attenteCmd]
	return cat, filtree
}

// objetChoisi décode la lettre (0xD57D). Correction de regles/06 O7 et regles/03 B13 :
// seules les lettres comptent, et 0 (Échap) annule.
func (p *Partie) objetChoisi(lettre rune) (*Objet, bool) {
	k := 0
	switch {
	case lettre >= 'a' && lettre <= 'z':
		k = int(lettre-'a') + 1
	case lettre >= 'A' && lettre <= 'Z':
		k = int(lettre-'A') + 27
	}
	if k < 1 || k > len(p.sac) {
		return nil, false
	}
	return p.sac[k-1], true
}

// repondreObjet traite la lettre reçue pour la commande en attente.
func (p *Partie) repondreObjet(lettre rune) {
	c := p.attenteCmd
	p.attente = AucuneQuestion
	if lettre == 0 {
		p.effacerLigne()
		return
	}
	p.effacerLigne()
	o, ok := p.objetChoisi(lettre)
	if !ok {
		p.msg(msgPasDeCeNom)
		return
	}
	if o.Categorie == CatNourriture && (c == CmdBoire || c == CmdLire) {
		p.msg(map[TypeCommande]int{CmdLire: msgLireNourriture, CmdBoire: msgBoireNourriture}[c])
		return
	}
	switch c {
	case CmdLaisser:
		p.laisser(o)
	case CmdBrandir:
		p.siCategorie(o, CatArme, msgPasUneArme, p.equiper)
	case CmdRevetir:
		p.siCategorie(o, CatArmure, msgJamaisEnfiler, p.equiper)
	case CmdEnfiler:
		p.siCategorie(o, CatAnneau, msgSouffrir, p.enfiler)
	case CmdBoire:
		p.siCategorie(o, CatPotion, msgBoireCa, p.boire)
	case CmdLire:
		p.siCategorie(o, CatParchemin, msgRienALire, p.lire)
	case CmdBaguette:
		p.siCategorie(o, CatBaguette, msgMagicien, p.preparerBaguette)
	case CmdLancer:
		p.preparerLancer(o)
	case CmdRenommer:
		p.renommer(o)
	case cmdIdentifier:
		p.identifier(o)
	}
}

func (p *Partie) siCategorie(o *Objet, c Categorie, refus int, action func(*Objet)) {
	if o.Categorie != c {
		p.msg(refus)
		return
	}
	action(o)
}

// manger reproduit 0xA45B.
func (p *Partie) manger() {
	var ration *Objet
	for _, o := range p.sac {
		if o.Categorie == CatNourriture {
			ration = o
			break
		}
	}
	if ration == nil {
		p.msg(msgRienAManger)
		return
	}
	p.objetUtilise(ration)
	mauvaise := p.g.Reel() < 0.08
	if mauvaise && p.porteAmulette(amuletteChance) {
		mauvaise = p.g.Reel() > 0.8
	}
	if mauvaise {
		p.msg(msgPouah)
		p.Joueur.Force--
	} else {
		q := 800 + 100*p.g.Intn(4)
		p.Joueur.Nourriture += p.diff.apport(q)
		p.msg(48 + q/100)
	}
	p.consommer(ration)
}

// deposer pose une unité de o (une pile de flèches entière) sur la case du joueur.
func (p *Partie) deposer(o *Objet) *Objet {
	pose := o
	if o.Quantite > 1 && !o.EstFleche() {
		copie := *o
		copie.Quantite = 1
		pose = &copie
	}
	p.consommer(o)
	pose.Position = p.Joueur.Position
	p.Etage().Objets = append(p.Etage().Objets, pose)
	return pose
}

// oter reproduit 0x8BD : l'objet quitte l'équipement, sauf maléfice (avec son message).
func (p *Partie) oter(o *Objet) bool {
	if !p.equipe(o) {
		return true
	}
	if o.Malefice {
		if o.Categorie == CatAnneau {
			p.msg(msgAnneauMaudit)
		} else {
			p.msg(msgSortEmpeche)
		}
		return false
	}
	p.desequiper(o)
	return true
}

// laisser reproduit 0x99C5 : « Vous laissez … ».
func (p *Partie) laisser(o *Objet) {
	if !p.oter(o) {
		return
	}
	p.msg(msgLaissez)
	p.designerAvec(o, false)
	p.deposer(o)
}

// classeArme reproduit 0x227B : bonus de l'arme + enchantement, plafonné à 13 pour les
// armes 9 à 13, à 10 pour les autres.
func classeArme(o *Objet) int {
	c := bonusArme[o.Type] + o.Valeur
	plafond := 10
	if o.Type >= 9 && o.Type <= 13 {
		plafond = 13
	}
	return min(c, plafond)
}

// equiper reproduit 0x9D52 (brandir une arme, revêtir une pièce d'armure). Correction de
// regles/06 O4 : les refus passent avant « Vous portez maintenant … ».
func (p *Partie) equiper(o *Objet) {
	eq := &p.equipement
	j := &p.Joueur
	if o == eq.Arme {
		p.msg(msgDejaEnMain)
		return
	}
	p.effacerLigne()
	if o.Categorie == CatArme {
		if eq.Arme != nil && !p.oter(eq.Arme) {
			return
		}
		p.msg(msgMaintenantArme)
		p.designer(o)
		p.texte("objet.en_main")
		eq.Arme, j.ClasseArme = o, classeArme(o)
		p.objetUtilise(o)
		return
	}
	if j.Force > forceMaxArmure {
		p.msg(msgTropPetite)
		return
	}
	place := p.emplacement(o)
	if *place != nil {
		if o.Type == ArmureHeaume {
			p.msg(-msgDeuxTetes)
		} else {
			p.msg(-msgPasPlusDUne)
		}
		return
	}
	*place = o
	p.objetUtilise(o)
	p.msg(msgMaintenantPorte)
	p.designer(o)
	p.texte("ponctuation.point")
	p.recalculerCA()
	if o.Type < ArmureGantDex || o.Type > ArmureGantForce {
		o.Connu = true
	}
}

func (p *Partie) emplacement(o *Objet) **Objet {
	eq := &p.equipement
	switch {
	case o.Type == ArmureHeaume:
		return &eq.Heaume
	case o.Type == ArmureCape:
		return &eq.Cape
	case o.Type >= ArmureGantDex && o.Type <= ArmureGantForce:
		return &eq.Gantelets
	}
	return &eq.Armure
}

// recalculerCA : armure = base + N ; heaume = (signe(N) + N) div 2 (la base 1 est ignorée,
// comme l'original) ; cape : N sert au combat.
func (p *Partie) recalculerCA() {
	eq := &p.equipement
	j := &p.Joueur
	j.CAArmure, j.CAHeaume, j.Cape = 0, 0, 0
	if a := p.enService(eq.Armure); a != nil {
		j.CAArmure = caArmure[a.Type] + a.Valeur
	}
	if h := p.enService(eq.Heaume); h != nil {
		j.CAHeaume = (signe(h.Valeur) + h.Valeur) / 2
	}
	if c := p.enService(eq.Cape); c != nil {
		j.Cape = c.Valeur
	}
}

// enleverArmure reproduit 0x9F40 ; la pièce est demandée si plusieurs sont portées.
// Correction de regles/06 O5 : avec la cape et les gantelets, on demande.
func (p *Partie) enleverArmure() {
	eq := &p.equipement
	portees := ""
	for _, x := range []struct {
		l rune
		o *Objet
	}{{'a', eq.Armure}, {'h', eq.Heaume}, {'c', eq.Cape}, {'g', eq.Gantelets}} {
		if x.o != nil {
			portees += string(x.l)
		}
	}
	switch len(portees) {
	case 0:
		p.msg(msgPasDArmure)
	case 1:
		p.enleverPiece(rune(portees[0]))
	default:
		p.msg(msgQueEnlever)
		p.attente = QuestionPiece
	}
}

func (p *Partie) enleverPiece(l rune) {
	eq := &p.equipement
	place := map[rune]**Objet{'a': &eq.Armure, 'h': &eq.Heaume, 'c': &eq.Cape, 'g': &eq.Gantelets}[l]
	if place == nil {
		return
	}
	o := *place
	switch {
	case o == nil:
		p.msg(-msgPasEnPortez)
		return
	case o.Malefice:
		p.msg(map[rune]int{'a': msgEnsorcelee, 'c': msgEnsorcelee, 'h': msgTordreCou, 'g': msgSortEmpeche}[l])
		return
	}
	p.msg(msgPortiez)
	p.designer(o)
	*place = nil
	p.recalculerCA()
	p.texte("ponctuation.point")
}

// enfiler reproduit 0xA68A puis le test 0xD734 de l'anneau d'identification. Correction de
// regles/03 B3 : ce test ne vise que les anneaux.
func (p *Partie) enfiler(o *Objet) {
	if p.equipe(o) {
		p.msg(msgDejaEnfile)
		return
	}
	k := p.doigtLibre()
	p.equipement.Anneaux[k] = o
	p.objetUtilise(o)
	p.msg(msgEnfile)
	p.designer(o)
	p.texte("ponctuation.point")
	p.apresEnfilage(o)
}

// oterAnneau reproduit 0xA74B ; le doigt est demandé.
func (p *Partie) oterAnneau() {
	for k := 1; k <= p.Joueur.Doigts; k++ {
		if p.equipement.Anneaux[k] != nil {
			p.msg(msgLequel)
			p.attente = QuestionDoigt
			return
		}
	}
	p.msg(msgAucunAnneau)
}

func (p *Partie) oterDuDoigt(k int) {
	if k < 1 || k > p.Joueur.Doigts {
		return
	}
	o := p.equipement.Anneaux[k]
	switch {
	case o == nil:
		p.msg(msgPasACetteMain)
		return
	case o.Malefice:
		p.msg(msgAnneauMaudit)
		return
	}
	p.equipement.Anneaux[k] = nil
	p.msg(msgAviez)
	p.designer(o)
	if o.Type == anneauTeleportation || o.Type == anneauFaiblesse {
		o.Malefice = true
	}
	p.texte("ponctuation.point")
}

// identifier reproduit 0x9CA1.
func (p *Partie) identifier(o *Objet) {
	if o.Categorie >= CatPotion && o.Categorie <= CatBaguette {
		p.ident.identifie[o.Categorie][o.Type] = true
	}
	switch {
	case o.Categorie == CatAmulette && o.Malefice:
		o.Malefice = false
	default:
		o.Connu = true
	}
	if o.Categorie == CatNourriture && o.Quantite == 1 {
		p.msg(msgUnPeuNourriture)
		return
	}
	p.designer(o)
}
