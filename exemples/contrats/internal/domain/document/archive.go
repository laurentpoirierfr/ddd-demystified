package document

import (
	"fmt"
	"time"
)

// Conservation : combien de temps l'archive garde un document après sa
// remise. C'est une politique de la compagnie, à fixer avec ses juristes :
// au moins la prescription des actions nées du contrat, et la durée de vie
// des litiges qui en sortent.
const Conservation = 5 // ans

// Archive : un document remis, tel quel, avec son sceau. Son nom est son
// empreinte : deux dépôts du même document n'en font qu'un, et un document
// modifié ne porte plus son nom.
type Archive struct {
	Empreinte       string
	Genre           string // attestation
	Objet           string // H-1042
	Contenu         []byte
	Signature       Signature
	ArchiveLe       time.Time
	ConserverJusqua time.Time
}

// Archiver prépare le dépôt d'un document scellé.
func Archiver(genre, objet string, contenu []byte, s Signature, maintenant time.Time) Archive {
	m := maintenant.UTC().Truncate(time.Microsecond)
	j := time.Date(m.Year()+Conservation, m.Month(), m.Day(), 0, 0, 0, 0, time.UTC)
	return Archive{Empreinte: Empreinte(contenu), Genre: genre, Objet: objet, Contenu: contenu,
		Signature: s, ArchiveLe: m, ConserverJusqua: j}
}

// VerifierArchive relit un document archivé : son contenu porte-t-il
// toujours son nom, et le sceau de la compagnie ?
func (t Trousseau) VerifierArchive(a Archive) error {
	if e := Empreinte(a.Contenu); e != a.Empreinte {
		return fmt.Errorf("%w : le contenu archivé n'a plus l'empreinte %.12s… (il a %.12s…)", ErrSceau, a.Empreinte, e)
	}
	return t.Verifier(a.Contenu, a.Signature)
}
