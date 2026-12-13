package backend

import (
	"bytes"
	"image"
	"image/png"
	"strings"
	"testing"

	pb "github.com/bypara/PickMe2/internal/gen/pickme/v1"
	"github.com/bypara/PickMe2/internal/platform"
	"github.com/stretchr/testify/require"
)

func TestHandlersMatchProtobuf(t *testing.T) {
	defs := pb.File_pickme_v1_services_proto.Services()
	require.Len(t, platform.Services, defs.Len())
	count := 0
	for i := 0; i < defs.Len(); i++ {
		service := defs.Get(i)
		require.Contains(t, platform.Services, strings.ToLower(strings.TrimSuffix(string(service.Name()), "Service")))
		for j := 0; j < service.Methods().Len(); j++ {
			name := string(service.Methods().Get(j).Name())
			require.Contains(t, methods, name)
			require.NotEmpty(t, methods[name].access)
			count++
		}
	}
	require.Len(t, methods, count)
}

func TestPhotoLimits(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 4, 4))))
	kind, err := verifyPhoto(buf.Bytes())
	require.NoError(t, err)
	require.Equal(t, "image/png", kind)
	for _, raw := range [][]byte{buf.Bytes()[:35], []byte("not an image"), make([]byte, 5242881)} {
		_, err = verifyPhoto(raw)
		require.Error(t, err)
	}
}

func TestEncryptedPayloadBelongsToOneJob(t *testing.T) {
	a := app{secret: make([]byte, 32)}
	encrypted := a.encryption().Seal(nil, nil, []byte("test mail"), []byte("job-1"))
	require.NotContains(t, string(encrypted), "test mail")
	_, err := a.encryption().Open(nil, nil, encrypted, []byte("job-2"))
	require.Error(t, err)
	decrypted, err := a.encryption().Open(nil, nil, encrypted, []byte("job-1"))
	require.NoError(t, err)
	require.Equal(t, "test mail", string(decrypted))
}
