package crypto

import (
	"fmt"
	"io"
	"strings"

	"filippo.io/age"
)

type ageEncryptor struct {
	recipients []age.Recipient
}

// NewAgePassphrase returns an age Encryptor using scrypt passphrase mode.
func NewAgePassphrase(passphrase string) (Encryptor, error) {
	r, err := age.NewScryptRecipient(passphrase)
	if err != nil {
		return nil, err
	}
	return ageEncryptor{recipients: []age.Recipient{r}}, nil
}

// NewAgeRecipients returns an age Encryptor for post-quantum (age1pq1...)
// or X25519 (age1...) public keys. age refuses to mix both in one file.
// The container never holds the private key in this mode.
func NewAgeRecipients(keys []string) (Encryptor, error) {
	var rs []age.Recipient
	for _, k := range keys {
		var r age.Recipient
		var err error
		if strings.HasPrefix(k, "age1pq1") {
			r, err = age.ParseHybridRecipient(k)
		} else {
			r, err = age.ParseX25519Recipient(k) //nolint:staticcheck // deprecated upstream, but existing X25519 keys must keep working
		}
		if err != nil {
			return nil, fmt.Errorf("age recipient %q: %w", k, err)
		}
		rs = append(rs, r)
	}
	return ageEncryptor{recipients: rs}, nil
}

func (ageEncryptor) Ext() string { return ".age" }

func (e ageEncryptor) Wrap(out io.Writer) (io.WriteCloser, error) {
	return age.Encrypt(out, e.recipients...)
}
