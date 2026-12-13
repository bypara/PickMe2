package photos

import (
	"bytes"
	"image"
	"image/png"
	"testing"

	"github.com/stretchr/testify/require"
)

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
