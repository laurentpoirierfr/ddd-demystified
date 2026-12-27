package document

import (
	"crypto/ed25519"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Le sceau de la compagnie : une signature Ed25519 sur l'empreinte du
// document, la date et le nom de la clé. Il dit « ce document vient de la
// compagnie, et n'a pas changé d'un octet ». Ce n'est pas une signature
// électronique qualifiée au sens d'eIDAS : il y faudrait un certificat
// délivré par un prestataire qualifié, et une signature PAdES dans le PDF.

// ErrSceau : le sceau ne prouve rien (document modifié, clé inconnue,
// révoquée, ou hors de sa période).
var ErrSceau = errors.New("sceau invalide")

// Signature accompagne le document ; elle ne le contient pas.
type Signature struct {
	Kid    string    // le nom de la clé : sceau-2026
	Le     time.Time // la date que le signataire déclare
	Valeur []byte
}

// Sceau signe avec la clé privée de la compagnie, qui ne quitte pas le
// service qui la garde.
type Sceau struct {
	Kid string
	Cle ed25519.PrivateKey
}

func message(empreinte string, le time.Time, kid string) []byte {
	return []byte(strings.Join([]string{"document", empreinte, le.UTC().Format(time.RFC3339), kid}, "\x1f"))
}

// Sceller signe l'empreinte d'un document.
func (s Sceau) Sceller(empreinte string, le time.Time) Signature {
	le = le.UTC().Truncate(time.Second)
	return Signature{Kid: s.Kid, Le: le, Valeur: ed25519.Sign(s.Cle, message(empreinte, le, s.Kid))}
}

// Cle est une clé publique du trousseau, et la période où elle signait.
type Cle struct {
	Publique ed25519.PublicKey
	Du, Au   time.Time // Au nul : en service
	Revoquee time.Time // nul : jamais compromise
}

// Trousseau : les clés publiques de la compagnie, anciennes comprises. Une
// clé retirée du service vérifie encore ce qu'elle a signé.
type Trousseau map[string]Cle

// Verifier dit si la signature scelle bien ce contenu.
func (t Trousseau) Verifier(contenu []byte, s Signature) error {
	c, ok := t[s.Kid]
	switch {
	case !ok:
		return fmt.Errorf("%w : clé %q inconnue", ErrSceau, s.Kid)
	case !ed25519.Verify(c.Publique, message(Empreinte(contenu), s.Le, s.Kid), s.Valeur):
		return fmt.Errorf("%w : le document ou sa date ont changé depuis la signature", ErrSceau)
	case s.Le.Before(c.Du) || (!c.Au.IsZero() && !s.Le.Before(c.Au)):
		return fmt.Errorf("%w : la clé %s ne signait pas le %s", ErrSceau, s.Kid, s.Le.Format("02/01/2006"))
	case !c.Revoquee.IsZero() && !s.Le.Before(c.Revoquee):
		return fmt.Errorf("%w : la clé %s est révoquée depuis le %s", ErrSceau, s.Kid, c.Revoquee.Format("02/01/2006"))
	}
	return nil
}
