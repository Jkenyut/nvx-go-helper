package cryptoutil

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMLKEM768_HybridAESRoundTrip(t *testing.T) {
	privB64, pubB64, err := GenerateMLKEM768KeyPair()
	require.NoError(t, err)

	senderSecretHex, kemCTB64, err := MLKEMEncapsulate768(pubB64)
	require.NoError(t, err)
	assert.Len(t, senderSecretHex, 64)

	senderAES, err := NewAESGCMFromHex(senderSecretHex)
	require.NoError(t, err)
	msgCT, err := senderAES.Encrypt("halo e2ee chat")
	require.NoError(t, err)

	receiverSecretHex, err := MLKEMDecapsulate768(privB64, kemCTB64)
	require.NoError(t, err)
	assert.Equal(t, senderSecretHex, receiverSecretHex)

	receiverAES, err := NewAESGCMFromHex(receiverSecretHex)
	require.NoError(t, err)
	var plain string
	err = receiverAES.Decrypt(msgCT, &plain)
	require.NoError(t, err)
	assert.Equal(t, "halo e2ee chat", plain)
}
