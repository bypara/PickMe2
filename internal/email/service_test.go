package email

import (
	"testing"

	"github.com/bypara/PickMe2/internal/service"
	"github.com/stretchr/testify/require"
)

func TestEncryptedPayloadBelongsToOneJob(t *testing.T) {
	a := &service.App{Secret: make([]byte, 32)}
	encrypted := encryption(a).Seal(nil, nil, []byte("test mail"), []byte("job-1"))
	require.NotContains(t, string(encrypted), "test mail")
	_, err := encryption(a).Open(nil, nil, encrypted, []byte("job-2"))
	require.Error(t, err)
	decrypted, err := encryption(a).Open(nil, nil, encrypted, []byte("job-1"))
	require.NoError(t, err)
	require.Equal(t, "test mail", string(decrypted))
}
