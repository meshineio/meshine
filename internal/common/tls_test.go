package common_test

import (
	"encoding/hex"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/xconnio/deskconn/internal/common"
)

func TestLoadOrCreateCertificateKeepsCertificate(t *testing.T) {
	dir := t.TempDir()
	certFile, keyFile := filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem")

	first, err := common.LoadOrCreateCertificate(certFile, keyFile)
	require.NoError(t, err)
	second, err := common.LoadOrCreateCertificate(certFile, keyFile)
	require.NoError(t, err)
	require.Equal(t, common.CertificateFingerprint(first), common.CertificateFingerprint(second))
	require.Len(t, common.CertificateFingerprint(first), 64)
}

func TestParseCertificateFingerprint(t *testing.T) {
	_, err := common.ParseCertificateFingerprint("not-hex")
	require.Error(t, err)
	_, err = common.ParseCertificateFingerprint("AB:CD")
	require.Error(t, err)

	dir := t.TempDir()
	cert, err := common.LoadOrCreateCertificate(filepath.Join(dir, "c.pem"), filepath.Join(dir, "k.pem"))
	require.NoError(t, err)
	fingerprint := common.CertificateFingerprint(cert)
	digest, err := common.ParseCertificateFingerprint(fingerprint)
	require.NoError(t, err)
	require.Equal(t, fingerprint, hex.EncodeToString(digest))
	digest, err = common.ParseCertificateFingerprint(" " + strings.ToUpper(fingerprint[:2]+":"+fingerprint[2:]) + "\n")
	require.NoError(t, err)
	require.Equal(t, fingerprint, hex.EncodeToString(digest))
}
