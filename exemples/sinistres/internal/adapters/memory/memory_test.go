package memory

import (
	"testing"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app/apptest"
)

func TestContract(t *testing.T) {
	apptest.Run(t, func(*testing.T) app.UnitOfWork { return NewStore() })
}

// Les scénarios du service, sur la base en mémoire.
func TestService(t *testing.T) {
	apptest.Service(t, func(*testing.T) app.UnitOfWork { return NewStore() })
}
