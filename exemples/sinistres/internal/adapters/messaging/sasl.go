package messaging

import (
	"crypto/sha256"

	"github.com/IBM/sarama"
	"github.com/xdg-go/scram"
)

// authenticate ajoute le compte du service (SASL SCRAM-SHA-256) à une
// configuration Sarama : Redpanda sait alors qui écrit et qui lit, et
// applique les ACL de ce compte (chapitre VIII.4).
func (cfg RedpandaConfig) authenticate(c *sarama.Config) {
	if cfg.User == "" {
		return
	}
	c.Net.SASL.Enable = true
	c.Net.SASL.Mechanism = sarama.SASLTypeSCRAMSHA256
	c.Net.SASL.User = cfg.User
	c.Net.SASL.Password = cfg.Password
	c.Net.SASL.SCRAMClientGeneratorFunc = func() sarama.SCRAMClient { return &scramClient{} }
}

// scramClient : l'échange SCRAM, que Sarama délègue.
type scramClient struct {
	conv *scram.ClientConversation
}

func (s *scramClient) Begin(user, password, authzID string) error {
	c, err := scram.HashGeneratorFcn(sha256.New).NewClient(user, password, authzID)
	if err != nil {
		return err
	}
	s.conv = c.NewConversation()
	return nil
}

func (s *scramClient) Step(challenge string) (string, error) { return s.conv.Step(challenge) }

func (s *scramClient) Done() bool { return s.conv.Done() }
