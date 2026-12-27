package utils

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"math/big"
	"testing"
	"time"

	"software.sslmate.com/src/go-pkcs12"
)

const senhaFicticia = "senha-ficticia"

// certificadoFicticio gera uma chave e um certificado de teste, assinado pela autoridade (ou por ele
// mesmo, sem autoridade).
func certificadoFicticio(t *testing.T, nome string, validade time.Time, ca *x509.Certificate, caKey *ecdsa.PrivateKey) (*ecdsa.PrivateKey, *x509.Certificate) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: nome},
		NotBefore: validade.AddDate(-1, 0, 0), NotAfter: validade,
		IsCA: ca == nil, BasicConstraintsValid: true,
	}
	if ca == nil {
		ca, caKey = template, key
	}
	der, err := x509.CreateCertificate(rand.Reader, template, ca, &key.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return key, cert
}

func TestParsePKCS12Certificate(t *testing.T) {
	vencimento := time.Date(2031, 5, 20, 12, 0, 0, 0, time.UTC)
	raizKey, raiz := certificadoFicticio(t, "AUTORIDADE RAIZ:11222333000181", vencimento.AddDate(20, 0, 0), nil, nil)
	acKey, ac := certificadoFicticio(t, "AUTORIDADE:22333444000181", vencimento.AddDate(10, 0, 0), raiz, raizKey)
	key, titular := certificadoFicticio(t, "EMPRESA FICTICIA LTDA:12ABC34501DE35", vencimento, ac, acKey)

	for formato, encoder := range map[string]*pkcs12.Encoder{
		"antigo, RC2":      pkcs12.LegacyRC2,
		"antigo, 3DES":     pkcs12.LegacyDES,
		"atual, 2023":      pkcs12.Modern2023,
		"atual, com PBMAC": pkcs12.Modern2026,
	} {
		for conteudo, certs := range map[string][]*x509.Certificate{
			"sem cadeia":                    {titular},
			"com cadeia":                    {titular, ac, raiz},
			"autoridade antes do titular":   {raiz, ac, titular},
			"titular no meio da autoridade": {ac, titular, raiz},
		} {
			t.Run(formato+", "+conteudo, func(t *testing.T) {
				arquivo, err := encoder.Encode(key, certs[0], certs[1:], senhaFicticia)
				if err != nil {
					t.Fatalf("gerar: %v", err)
				}
				info, err := ParsePKCS12Certificate(arquivo, senhaFicticia)
				if err != nil {
					t.Fatalf("ler com a senha certa: %v", err)
				}
				if info.SubjectName != "EMPRESA FICTICIA LTDA" || info.SubjectDocument != "12ABC34501DE35" || !info.NotAfter.Equal(vencimento) {
					t.Errorf("titular = %+v", info)
				}
				if _, err := ParsePKCS12Certificate(arquivo, "outra"); !errors.Is(err, ErrCertificatePassword) {
					t.Errorf("senha errada: %v", err)
				}
			})
		}
	}

	semTitular, err := pkcs12.Modern.Encode(key, ac, nil, senhaFicticia) // a chave não é desse certificado
	if err != nil {
		t.Fatal(err)
	}
	semChave, err := pkcs12.Modern.EncodeTrustStore([]*x509.Certificate{titular}, senhaFicticia)
	if err != nil {
		t.Fatal(err)
	}
	for nome, arquivo := range map[string][]byte{
		"não é um certificado":         []byte("isto não é um pfx"),
		"vazio":                        nil,
		"certificado solto, sem chave": titular.Raw,
		"pfx sem chave privada":        semChave,
		"pfx com a chave de outro":     semTitular,
		"pfx cortado no meio":          semTitular[:len(semTitular)/2],
	} {
		_, err := ParsePKCS12Certificate(arquivo, senhaFicticia)
		if !errors.Is(err, ErrCertificateInvalid) || errors.Is(err, ErrCertificatePassword) {
			t.Errorf("%s: erro = %v, quer ErrCertificateInvalid", nome, err)
		}
	}
}

func TestSplitICPBrasilSubject(t *testing.T) {
	for commonName, want := range map[string][2]string{
		"EMPRESA LTDA:12345678000195":     {"EMPRESA LTDA", "12345678000195"},
		"EMPRESA LTDA:12345678000199":     {"EMPRESA LTDA", "12345678000199"}, // o dígito verificador não é conferido
		"EMPRESA LTDA:12ABC34501DE35":     {"EMPRESA LTDA", "12ABC34501DE35"},
		"EMPRESA LTDA:12abc34501de35":     {"EMPRESA LTDA", "12ABC34501DE35"},
		"EMPRESA LTDA:12.ABC.345/01DE-35": {"EMPRESA LTDA", "12ABC34501DE35"},
		"MARIA DA SILVA:52998224725":      {"MARIA DA SILVA", "52998224725"},
		"FILIAL: SUL:12345678000195":      {"FILIAL: SUL", "12345678000195"},
		// fora do padrão: nome inteiro e documento vazio
		"EMPRESA LTDA":                {"EMPRESA LTDA", ""},
		"EMPRESA LTDA:":               {"EMPRESA LTDA:", ""},
		"EMPRESA LTDA:123":            {"EMPRESA LTDA:123", ""},
		"EMPRESA LTDA:12ABC34501DEA5": {"EMPRESA LTDA:12ABC34501DEA5", ""},
		"MARIA DA SILVA:5299822472A":  {"MARIA DA SILVA:5299822472A", ""},
		"EMPRESA:HOMOLOGACAO SP":      {"EMPRESA:HOMOLOGACAO SP", ""},
	} {
		name, document := splitICPBrasilSubject(commonName)
		if name != want[0] || document != want[1] {
			t.Errorf("splitICPBrasilSubject(%q) = %q, %q; quer %q, %q", commonName, name, document, want[0], want[1])
		}
	}
}
