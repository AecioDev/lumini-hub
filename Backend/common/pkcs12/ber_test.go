package pkcs12

import (
	"bytes"
	"crypto"
	"crypto/cipher"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	original "software.sslmate.com/src/go-pkcs12"
)

// Os arquivos destes testes são fictícios: a biblioteca original grava em DER, e reescrever refaz o
// arquivo em BER. A biblioteca original é usada só aqui, nos testes.

const senha = "senha-ficticia"

// emBER reescreve um DER com tamanho indefinido em tudo e o texto binário em pedaços de 7 bytes.
func emBER(t testing.TB, der []byte) []byte {
	t.Helper()
	var out []byte
	for len(der) > 0 {
		var v asn1.RawValue
		rest, err := asn1.Unmarshal(der, &v)
		if err != nil {
			t.Fatalf("emBER: %v", err)
		}
		der = rest
		textoBinario := v.Class == asn1.ClassUniversal && v.Tag == asn1.TagOctetString
		implicito := v.Class == asn1.ClassContextSpecific && !v.IsCompound // só o conteúdo cifrado é assim num .pfx
		switch {
		case textoBinario || implicito:
			out = append(out, v.FullBytes[0]|0x20, 0x80)
			for i := 0; i < len(v.Bytes); i += 7 {
				pedaco := v.Bytes[i:min(i+7, len(v.Bytes))]
				out = append(append(out, 0x04, byte(len(pedaco))), pedaco...)
			}
			out = append(out, 0, 0)
		case v.IsCompound:
			out = append(append(out, v.FullBytes[0], 0x80), emBER(t, v.Bytes)...)
			out = append(out, 0, 0)
		default:
			out = append(out, v.FullBytes...)
		}
	}
	return out
}

func gravar(t testing.TB, v any) []byte {
	t.Helper()
	der, err := asn1.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return der
}

func ler(t testing.TB, der []byte, out any) {
	t.Helper()
	if err := unmarshal(der, out); err != nil {
		t.Fatal(err)
	}
}

func cifrar(t testing.TB, algoritmo pkix.AlgorithmIdentifier, claro, password []byte) []byte {
	t.Helper()
	block, iv, err := pbeCipherFor(algoritmo, password)
	if err != nil {
		t.Fatal(err)
	}
	n := block.BlockSize() - len(claro)%block.BlockSize()
	out := append(bytes.Clone(claro), bytes.Repeat([]byte{byte(n)}, n)...)
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(out, out)
	return out
}

func explicito(conteudo []byte) asn1.RawValue {
	return asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: 0, IsCompound: true, Bytes: conteudo}
}

// reescrever refaz em BER as camadas pedidas de um .pfx, calculando de novo o que depende delas (a
// cifra e o MAC). Por fora, o arquivo sai sempre em BER.
func reescrever(t testing.TB, der []byte, dentro, decifrado bool) []byte {
	t.Helper()
	password, err := bmpStringZeroTerminated(senha)
	if err != nil {
		t.Fatal(err)
	}
	camada := func(sim bool, der []byte) []byte {
		if sim {
			return emBER(t, der)
		}
		return der
	}

	var pfx pfxPdu
	ler(t, der, &pfx)
	var interno []byte
	ler(t, pfx.AuthSafe.Content.Bytes, &interno)
	var partes []contentInfo
	ler(t, interno, &partes)
	for i := range partes {
		parte := &partes[i]
		var claro []byte
		var cifrado encryptedData
		if parte.ContentType.Equal(oidDataContentType) {
			ler(t, parte.Content.Bytes, &claro)
		} else {
			ler(t, parte.Content.Bytes, &cifrado)
			if claro, err = pbDecrypt(cifrado.EncryptedContentInfo, password); err != nil {
				t.Fatal(err)
			}
		}

		var bags []safeBag
		ler(t, claro, &bags)
		for j := range bags {
			if bags[j].Id.Equal(oidPKCS8ShroundedKeyBag) {
				var chave encryptedPrivateKeyInfo
				ler(t, bags[j].Value.Bytes, &chave)
				pkcs8, err := pbDecrypt(chave, password)
				if err != nil {
					t.Fatal(err)
				}
				chave.EncryptedData = cifrar(t, chave.AlgorithmIdentifier, camada(decifrado, pkcs8), password)
				bags[j].Value = explicito(gravar(t, chave))
			}
		}
		claro = camada(decifrado, gravar(t, bags))

		if parte.ContentType.Equal(oidDataContentType) {
			parte.Content = explicito(gravar(t, claro))
		} else {
			info := &cifrado.EncryptedContentInfo
			info.EncryptedContent = asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: 0, Bytes: cifrar(t, info.ContentEncryptionAlgorithm, claro, password)}
			parte.Content = explicito(gravar(t, cifrado))
		}
	}
	interno = camada(dentro, gravar(t, partes))
	pfx.AuthSafe.Content = explicito(gravar(t, interno))
	if pfx.MacData.Mac.Digest, err = doMac(&pfx.MacData, interno, password); err != nil {
		t.Fatal(err)
	}
	return emBER(t, gravar(t, pfx))
}

func certificado(t testing.TB, nome string, key, caKey crypto.Signer, ca *x509.Certificate) *x509.Certificate {
	t.Helper()
	template := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: nome}, NotAfter: time.Now().AddDate(1, 0, 0)}
	if ca == nil {
		ca, template.IsCA, template.BasicConstraintsValid = template, true, true
	}
	der, err := x509.CreateCertificate(rand.Reader, template, ca, key.Public(), caKey)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return cert
}

// ficticios devolve uma chave, o certificado dela e o da autoridade.
func ficticios(t testing.TB) (key crypto.Signer, titular, autoridade *x509.Certificate) {
	t.Helper()
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if key, err = rsa.GenerateKey(rand.Reader, 2048); err != nil {
		t.Fatal(err)
	}
	autoridade = certificado(t, "AUTORIDADE", caKey, caKey, nil)
	return key, certificado(t, "TITULAR", key, caKey, autoridade), autoridade
}

func TestDecodeChain_BER(t *testing.T) {
	key, titular, autoridade := ficticios(t)
	for formato, encoder := range map[string]*original.Encoder{
		"antigo_rc2": original.LegacyRC2, "antigo_3des": original.LegacyDES, "atual_2023": original.Modern2023, "atual_pbmac": original.Modern2026,
	} {
		for cadeia, cas := range map[string][]*x509.Certificate{"sem_cadeia": nil, "com_cadeia": {autoridade}} {
			der, err := encoder.Encode(key, titular, cas, senha)
			if err != nil {
				t.Fatal(err)
			}
			for camadas, arquivo := range map[string][]byte{
				"der":              der,
				"fora":             emBER(t, der),
				"fora_e_dentro":    reescrever(t, der, true, false),
				"fora_e_decifrado": reescrever(t, der, false, true),
				"tudo":             reescrever(t, der, true, true),
			} {
				nome := formato + "_" + cadeia + "_" + camadas
				t.Run(nome, func(t *testing.T) {
					antes := bytes.Clone(arquivo)
					gotKey, cert, resto, err := DecodeChain(arquivo, senha)
					if err != nil {
						t.Fatalf("senha certa: %v", err)
					}
					if !key.Public().(*rsa.PublicKey).Equal(gotKey.(crypto.Signer).Public()) || !cert.Equal(titular) || len(resto) != len(cas) {
						t.Errorf("chave, titular ou cadeia (%d) diferentes dos gravados", len(resto))
					}
					if !bytes.Equal(arquivo, antes) {
						t.Error("a leitura não pode alterar o arquivo, que é gravado como veio")
					}
					for _, errada := range []string{"outra", ""} {
						if _, _, _, err := DecodeChain(arquivo, errada); !errors.Is(err, ErrIncorrectPassword) {
							t.Errorf("senha errada %q: %v", errada, err)
						}
					}
					if _, _, _, err := original.DecodeChain(arquivo, senha); (err == nil) != (camadas == "der") {
						t.Errorf("biblioteca original: %v; ela só deveria ler o DER", err)
					}
				})
				// para conferir com outro programa: PFX_DIR=pasta go test -run BER ./common/pkcs12
				if dir := os.Getenv("PFX_DIR"); dir != "" {
					if err := os.WriteFile(filepath.Join(dir, nome+".pfx"), arquivo, 0o600); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
	}
}

// Cortado em qualquer ponto, o arquivo dá erro que não é o de senha; nunca panic.
func TestDecodeChain_BERTruncado(t *testing.T) {
	key, titular, autoridade := ficticios(t)
	der, err := original.LegacyDES.Encode(key, titular, []*x509.Certificate{autoridade}, senha)
	if err != nil {
		t.Fatal(err)
	}
	arquivo := reescrever(t, der, true, true)
	for n := range arquivo {
		if _, _, _, err := DecodeChain(arquivo[:n], senha); err == nil || errors.Is(err, ErrIncorrectPassword) {
			t.Fatalf("cortado em %d de %d bytes: erro = %v", n, len(arquivo), err)
		}
	}
}

func TestBerToDER(t *testing.T) {
	for nome, tc := range map[string]struct{ in, want string }{
		"DER fica igual":                       {"\x30\x06\x02\x01\x05\x04\x01\xff", "\x30\x06\x02\x01\x05\x04\x01\xff"},
		"tamanho indefinido":                   {"\x30\x80\x02\x01\x05\x00\x00", "\x30\x03\x02\x01\x05"},
		"indefinido dentro de definido":        {"\x30\x07\x30\x80\x02\x01\x05\x00\x00", "\x30\x05\x30\x03\x02\x01\x05"},
		"tamanho com bytes a mais":             {"\x30\x84\x00\x00\x00\x04\x02\x81\x01\x05", "\x30\x03\x02\x01\x05"},
		"binário em pedaços":                   {"\x24\x80\x04\x02ab\x04\x01c\x00\x00", "\x04\x03abc"},
		"pedaços dentro de pedaços":            {"\x24\x80\x24\x05\x04\x03abc\x04\x01d\x00\x00", "\x04\x04abcd"},
		"binário vazio":                        {"\x24\x80\x00\x00", "\x04\x00"},
		"conteúdo binário parecido com BER":    {"\x04\x06\x30\x80\x02\x01\x00\x00", "\x04\x06\x30\x80\x02\x01\x00\x00"},
		"o que sobra depois do elemento segue": {"\x30\x80\x00\x00xyz", "\x30\x00xyz"},
		"conteúdo longo":                       {"\x24\x80\x04\x81\xc8" + strings.Repeat("a", 200) + "\x00\x00", "\x04\x81\xc8" + strings.Repeat("a", 200)},
	} {
		if got, err := berToDER([]byte(tc.in)); err != nil || string(got) != tc.want {
			t.Errorf("%s: %x, %v; quer %x", nome, got, err, tc.want)
		}
	}

	for nome, in := range map[string]string{
		"vazio":                         "",
		"só o tipo":                     "\x30",
		"sem o marcador de fim":         "\x30\x80\x02\x01\x05",
		"marcador pela metade":          "\x30\x80\x02\x01\x05\x00",
		"marcador fora de lugar":        "\x00\x00",
		"marcador em tamanho definido":  "\x30\x02\x00\x00",
		"primitivo indefinido":          "\x04\x80ab\x00\x00",
		"tamanho maior que o arquivo":   "\x04\x05ab",
		"filho maior que o pai":         "\x30\x03\x04\x05abcdefgh",
		"tamanho enorme":                "\x04\x88\x7f\xff\xff\xff\xff\xff\xff\xffab",
		"tamanho que daria a volta":     "\x04\x89\x01\x00\x00\x00\x00\x00\x00\x00\x02ab",
		"tamanho reservado":             "\x04\xff" + strings.Repeat("a", 200),
		"tipo sem fim":                  "\x1f\xff\xff\xff\xff\xff\xff\x01\x00",
		"pedaço que não é binário":      "\x24\x80\x02\x01\x05\x00\x00",
		"aninhamento sem fim, aberto":   strings.Repeat("\x30\x80", maxSize/2),
		"aninhamento sem fim, em texto": strings.Repeat("\x24\x80", 1000),
		"grande demais":                 strings.Repeat("a", maxSize+1),
	} {
		if got, err := berToDER([]byte(in)); err == nil {
			t.Errorf("%s: aceito como %x", nome, got[:min(len(got), 20)])
		}
	}
}

func TestDecodeChain_IteracoesDemais(t *testing.T) {
	key, titular, _ := ficticios(t)
	der, err := original.LegacyDES.Encode(key, titular, nil, senha)
	if err != nil {
		t.Fatal(err)
	}
	var pfx pfxPdu
	ler(t, der, &pfx)
	pfx.MacData.Iterations = 1<<31 - 1
	inicio := time.Now()
	if _, _, _, err := DecodeChain(gravar(t, pfx), senha); err == nil || errors.Is(err, ErrIncorrectPassword) || time.Since(inicio) > time.Second {
		t.Errorf("erro = %v em %v, quer a recusa imediata", err, time.Since(inicio))
	}
}

// O conversor nunca pode entrar em panic, e o que ele devolve precisa ser estável: converter de novo não
// muda nada. Para procurar mais: go test -fuzz FuzzBerToDER ./common/pkcs12
func FuzzBerToDER(f *testing.F) {
	for _, in := range []string{"\x30\x80\x24\x80\x04\x02ab\x04\x01c\x00\x00\x00\x00", "\x30\x07\x30\x80\x02\x01\x05\x00\x00", "\x3f\x81\x01\x80\x00\x00", "\x04\x81\x01a"} {
		f.Add([]byte(in))
	}
	f.Fuzz(func(t *testing.T, in []byte) {
		der, err := berToDER(in)
		if err != nil {
			return
		}
		if again, err := berToDER(der); err != nil || !bytes.Equal(again, der) {
			t.Fatalf("%x -> %x -> %x, %v", in, der, again, err)
		}
	})
}
