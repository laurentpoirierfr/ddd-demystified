package auth

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/valkey-io/valkey-go"
)

// Store garde des valeurs pour une durée limitée : les sessions et les
// connexions commencées. En mémoire, elles ne valent que pour une copie du
// BFF ; dans Valkey, toutes les copies les partagent (chapitre VIII.3).
type Store interface {
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	// Get rend nil, sans erreur, pour une clé absente ou expirée.
	Get(ctx context.Context, key string) ([]byte, error)
	// Take lit et supprime en une seule opération : une connexion
	// commencée ne se termine qu'une fois, même entre deux copies.
	Take(ctx context.Context, key string) ([]byte, error)
	Delete(ctx context.Context, key string) error
}

// MemoryStore : le magasin d'une seule copie du BFF.
type MemoryStore struct {
	mu      sync.Mutex
	entries map[string]memoryEntry
}

type memoryEntry struct {
	value   []byte
	expires time.Time
}

// NewMemoryStore crée un magasin en mémoire.
func NewMemoryStore() *MemoryStore { return &MemoryStore{entries: map[string]memoryEntry{}} }

func (m *MemoryStore) Set(_ context.Context, key string, value []byte, ttl time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	for k, e := range m.entries {
		if now.After(e.expires) {
			delete(m.entries, k)
		}
	}
	m.entries[key] = memoryEntry{value: value, expires: now.Add(ttl)}
	return nil
}

func (m *MemoryStore) Get(_ context.Context, key string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.entries[key]
	if !ok || time.Now().After(e.expires) {
		delete(m.entries, key)
		return nil, nil
	}
	return e.value, nil
}

func (m *MemoryStore) Take(ctx context.Context, key string) ([]byte, error) {
	v, _ := m.Get(ctx, key)
	_ = m.Delete(ctx, key)
	return v, nil
}

func (m *MemoryStore) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.entries, key)
	return nil
}

// ValkeyStore : le magasin partagé par les copies du BFF. Valkey efface
// lui-même une valeur à la fin de sa durée de vie.
type ValkeyStore struct{ client valkey.Client }

// NewValkeyStore se connecte à Valkey : valkey://[:mot-de-passe@]hôte:6379/0.
func NewValkeyStore(url string) (*ValkeyStore, error) {
	opt, err := valkey.ParseURL(url)
	if err != nil {
		return nil, fmt.Errorf("auth: store url: %w", err)
	}
	// Pas de cache côté client : une session effacée par une copie doit
	// l'être aussitôt pour toutes.
	opt.DisableCache = true
	c, err := valkey.NewClient(opt)
	if err != nil {
		return nil, fmt.Errorf("auth: store: %w", err)
	}
	return &ValkeyStore{client: c}, nil
}

// Ping vérifie que Valkey répond, pour la sonde /health/ready.
func (v *ValkeyStore) Ping(ctx context.Context) error {
	return v.client.Do(ctx, v.client.B().Ping().Build()).Error()
}

// Close ferme les connexions.
func (v *ValkeyStore) Close() { v.client.Close() }

func (v *ValkeyStore) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	return v.client.Do(ctx, v.client.B().Set().Key(key).Value(valkey.BinaryString(value)).Px(ttl).Build()).Error()
}

func (v *ValkeyStore) Get(ctx context.Context, key string) ([]byte, error) {
	return bytesOrNil(v.client.Do(ctx, v.client.B().Get().Key(key).Build()).AsBytes())
}

func (v *ValkeyStore) Take(ctx context.Context, key string) ([]byte, error) {
	return bytesOrNil(v.client.Do(ctx, v.client.B().Getdel().Key(key).Build()).AsBytes())
}

func (v *ValkeyStore) Delete(ctx context.Context, key string) error {
	return v.client.Do(ctx, v.client.B().Del().Key(key).Build()).Error()
}

func bytesOrNil(b []byte, err error) ([]byte, error) {
	if valkey.IsValkeyNil(err) {
		return nil, nil
	}
	return b, err
}

// sealed range une valeur dans le magasin, sous une clé et un chiffrement
// tirés tous deux du secret qu'elle protège (l'identifiant de session du
// cookie, ou l'état d'une connexion). Le magasin ne voit ni l'identifiant
// ni les jetons : une copie de Valkey, sans les cookies, ne permet pas de
// reprendre une session.
type sealed struct{ store Store }

func (s sealed) put(ctx context.Context, kind, secret string, v any, ttl time.Duration) error {
	plain, err := json.Marshal(v)
	if err != nil {
		return err
	}
	gcm, err := sealer(secret)
	if err != nil {
		return err
	}
	nonce := make([]byte, gcm.NonceSize())
	_, _ = rand.Read(nonce)
	key := lookup(kind, secret)
	return s.store.Set(ctx, key, gcm.Seal(nonce, nonce, plain, []byte(key)), ttl)
}

// get lit (ou, si take, lit et retire) la valeur ; false si elle manque.
func (s sealed) get(ctx context.Context, kind, secret string, take bool, v any) (bool, error) {
	key := lookup(kind, secret)
	var (
		box []byte
		err error
	)
	if take {
		box, err = s.store.Take(ctx, key)
	} else {
		box, err = s.store.Get(ctx, key)
	}
	if err != nil || box == nil {
		return false, err
	}
	gcm, err := sealer(secret)
	if err != nil {
		return false, err
	}
	if len(box) < gcm.NonceSize() {
		return false, errors.New("auth: sealed value too short")
	}
	plain, err := gcm.Open(nil, box[:gcm.NonceSize()], box[gcm.NonceSize():], []byte(key))
	if err != nil {
		return false, fmt.Errorf("auth: sealed value: %w", err)
	}
	return true, json.Unmarshal(plain, v)
}

func (s sealed) drop(ctx context.Context, kind, secret string) error {
	return s.store.Delete(ctx, lookup(kind, secret))
}

// lookup : la clé dans le magasin, une empreinte du secret.
func lookup(kind, secret string) string {
	h := sha256.Sum256([]byte("cle:" + kind + ":" + secret))
	return kind + ":" + hex.EncodeToString(h[:])
}

// sealer : AES-256-GCM, avec une clé tirée du secret (distincte de la clé
// de recherche).
func sealer(secret string) (cipher.AEAD, error) {
	k := sha256.Sum256([]byte("chiffrement:" + secret))
	b, err := aes.NewCipher(k[:])
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(b)
}
