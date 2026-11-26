package fenetre

import (
	"bytes"
	"io"
	"slices"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"

	"github.com/Lelio88/moria/internal/ecrans"
)

// Lecture du son (sons.go choisit, ce fichier joue) : un contexte audio Ebitengine à
// 44,1 kHz, la fréquence de tous les fichiers embarqués, donc sans rééchantillonnage.
//
// Choix non évidents :
//   - Les musiques se lisent en flux depuis les octets embarqués ; les bruits sont décodés
//     une fois, à leur premier usage, puis rejoués depuis la mémoire.
//   - Changer de moment (menu, niveau, mort, victoire) fond la musique sortante dans
//     l'entrante ; deux niveaux du même palier gardent le morceau en cours.
//   - Le fond sonore des niveaux suit le volume des bruitages (le joueur l'a voulu comme un
//     bruitage de plus), à moitié.
//   - Un fichier qui ne se décode pas laisse le silence plutôt que d'arrêter le jeu ;
//     TestSons_decodables garantit qu'aucun fichier embarqué n'est dans ce cas.

// frequence : échantillons par seconde des fichiers embarqués et du contexte audio.
const frequence = 44100

// partFond : volume du fond sonore, relatif à celui des bruitages.
const partFond = 0.5

// sonorisation : l'état du son de la fenêtre.
type sonorisation struct {
	ctx *audio.Context
	pcm map[string][]byte // bruits décodés (flottants 32 bits, stéréo)
	// La musique : le moment, sa liste et le morceau joué ; la sortante finit son fondu.
	musique  ecrans.Musique
	liste    []string
	boucle   bool
	rang     int
	piste    *audio.Player
	sortante *audio.Player
	debut    int // image du début du dernier fondu
	fond     *audio.Player
	nomFond  string
	lot      int // dernier lot d'animations entendu
}

func nouvelleSonorisation() *sonorisation {
	return &sonorisation{ctx: audio.NewContext(frequence), pcm: map[string][]byte{}, rang: -1}
}

// entendre joue les bruits d'un lot qui n'a pas encore été entendu.
func (s *sonorisation) entendre(lot int, anims []ecrans.Animation, poupee ecrans.Poupee, volume int) {
	if lot <= s.lot {
		return
	}
	s.lot = lot
	for _, nom := range bruitsDe(anims, poupee, lot) {
		s.bruit(nom, volume)
	}
}

// bruit joue sons/nom.ogg au volume donné (0 à 100).
func (s *sonorisation) bruit(nom string, volume int) {
	if volume <= 0 {
		return
	}
	pcm, ok := s.pcm[nom]
	if !ok {
		st, err := decoder("sons/" + nom + ".ogg")
		if err == nil {
			pcm, err = io.ReadAll(st)
		}
		if err != nil {
			pcm = nil // silence, et on ne réessaie pas
		}
		s.pcm[nom] = pcm
	}
	if len(pcm) == 0 {
		return
	}
	p := s.ctx.NewPlayerF32FromBytes(pcm)
	p.SetVolume(float64(volume) / 100)
	p.Play()
}

// suivre accorde la musique et le fond sonore au rendu de l'écran montré, à l'image donnée.
func (s *sonorisation) suivre(r ecrans.Rendu, image int) {
	liste, boucle := pistes(r.Musique)
	if !slices.Equal(liste, s.liste) || boucle != s.boucle {
		if r.Musique.Genre == ecrans.MusiqueMort && s.musique.Genre != ecrans.MusiqueMort {
			s.bruit(bruitMortHeros, r.VolumeBruitages)
		}
		s.changer(liste, boucle, image)
	} else if s.piste != nil && !s.piste.IsPlaying() {
		s.suivante(image)
	}
	s.musique = r.Musique
	vm := float64(r.VolumeMusique) / 100
	if s.piste != nil {
		s.piste.SetVolume(vm * gainFondu(image-s.debut, true))
	}
	if s.sortante != nil {
		g := gainFondu(image-s.debut, false)
		s.sortante.SetVolume(vm * g)
		if g == 0 {
			_ = s.sortante.Close() // une erreur de fermeture ne change rien au jeu
			s.sortante = nil
		}
	}
	s.suivreFond(ambiance(r.Musique), float64(r.VolumeBruitages)/100*partFond)
}

// changer commence une nouvelle liste : le morceau en cours devient la sortante.
func (s *sonorisation) changer(liste []string, boucle bool, image int) {
	if s.sortante != nil {
		_ = s.sortante.Close()
	}
	s.sortante, s.piste = s.piste, nil
	s.liste, s.boucle, s.rang = liste, boucle, -1
	s.suivante(image)
}

// suivante passe au morceau suivant de la liste (au premier si elle boucle).
func (s *sonorisation) suivante(image int) {
	if s.piste != nil {
		_ = s.piste.Close()
		s.piste = nil
	}
	s.rang++
	if s.rang >= len(s.liste) {
		if !s.boucle {
			return
		}
		s.rang = 0
	}
	p, err := s.lecteur("musique/"+s.liste[s.rang]+".ogg", false)
	if err != nil {
		return
	}
	s.piste, s.debut = p, image
	p.SetVolume(0)
	p.Play()
}

// suivreFond garde le fond sonore nom (vide : aucun) en boucle, au volume donné.
func (s *sonorisation) suivreFond(nom string, volume float64) {
	if nom != s.nomFond {
		if s.fond != nil {
			_ = s.fond.Close()
			s.fond = nil
		}
		s.nomFond = nom
		if nom != "" {
			if p, err := s.lecteur("musique/"+nom+".ogg", true); err == nil {
				s.fond = p
				p.Play()
			}
		}
	}
	if s.fond != nil {
		s.fond.SetVolume(volume)
	}
}

// lecteur ouvre un fichier embarqué en flux, en boucle infinie si demandé.
func (s *sonorisation) lecteur(chemin string, enBoucle bool) (*audio.Player, error) {
	st, err := decoder(chemin)
	if err != nil {
		return nil, err
	}
	var src io.Reader = st
	if enBoucle {
		src = audio.NewInfiniteLoopF32(st, st.Length())
	}
	return s.ctx.NewPlayerF32(src)
}

// decoder : le flux d'un fichier Ogg Vorbis embarqué.
func decoder(chemin string) (*vorbis.Stream, error) {
	brut, err := sonsFS.ReadFile(chemin)
	if err != nil {
		return nil, err
	}
	return vorbis.DecodeF32(bytes.NewReader(brut))
}
