package utils

import (
	"crypto"
	"crypto/x509"
	"errors"
	"fmt"
	"strings"
	"time"

	"lumini-hub/common/pkcs12"
)

// Motivos de falha na leitura de um certificado. O texto de cada um é o que
// vai pro usuário; o erro devolvido por ParsePKCS12Certificate traz também o
// motivo técnico, que é só pro log (use errors.Is pra saber qual foi).
var (
	ErrCertificatePassword = errors.New("senha do certificado incorreta")
	ErrCertificateInvalid  = errors.New("arquivo de certificado inválido ou em formato não aceito")
)

// CertificateInfo representa os dados extraídos de um certificado digital
// PKCS#12 (.pfx/.p12) — usado pra popular a Configuração Fiscal da empresa
// automaticamente a partir do próprio arquivo, em vez do usuário digitar
// (o vencimento vem do certificado; nome/documento do titular servem pro
// usuário conferir visualmente se subiu o certificado certo).
type CertificateInfo struct {
	SubjectName     string // nome/razão social do titular do certificado
	SubjectDocument string // CPF/CNPJ extraído do Subject, quando o certificado segue o padrão ICP-Brasil
	NotBefore       time.Time
	NotAfter        time.Time
}

// ParsePKCS12Certificate decodifica um certificado .pfx/.p12 com a senha
// informada e extrai os dados do titular. Lê o formato antigo (SHA-1 com 3DES
// ou RC2) e o atual (SHA-256 com AES), em DER ou em BER, com ou sem a cadeia
// da autoridade.
// A falha é ErrCertificatePassword ou ErrCertificateInvalid, com o motivo
// técnico junto (sem a senha nem o conteúdo do arquivo).
func ParsePKCS12Certificate(fileBytes []byte, password string) (*CertificateInfo, error) {
	key, first, others, err := pkcs12.DecodeChain(fileBytes, password)
	if errors.Is(err, pkcs12.ErrIncorrectPassword) {
		return nil, fmt.Errorf("%w: %w", ErrCertificatePassword, err)
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrCertificateInvalid, err)
	}
	cert := certificateOfKey(key, append([]*x509.Certificate{first}, others...))
	if cert == nil {
		return nil, fmt.Errorf("%w: nenhum dos %d certificados corresponde à chave privada", ErrCertificateInvalid, 1+len(others))
	}

	name, document := splitICPBrasilSubject(cert.Subject.CommonName)
	return &CertificateInfo{
		SubjectName:     name,
		SubjectDocument: document,
		NotBefore:       cert.NotBefore,
		NotAfter:        cert.NotAfter,
	}, nil
}

// certificateOfKey devolve o certificado que corresponde à chave privada (o do
// titular), ou nil. A ordem no arquivo não diz qual é: o da autoridade pode vir
// antes.
func certificateOfKey(key any, certs []*x509.Certificate) *x509.Certificate {
	signer, ok := key.(crypto.Signer)
	if !ok {
		return nil
	}
	for _, cert := range certs {
		public, ok := cert.PublicKey.(interface{ Equal(crypto.PublicKey) bool })
		if ok && public.Equal(signer.Public()) {
			return cert
		}
	}
	return nil
}

// splitICPBrasilSubject separa o padrão comum de certificados e-CNPJ/e-CPF
// da ICP-Brasil ("RAZAO SOCIAL:12345678000199") em nome e documento. Se o
// certificado não seguir esse padrão, devolve o nome inteiro e documento
// vazio — nunca falha por causa disso, é só um extra pro usuário conferir.
// O documento sai normalizado (o CNPJ pode ter letras) e só o formato é
// conferido, não o dígito verificador.
func splitICPBrasilSubject(commonName string) (name string, document string) {
	idx := strings.LastIndex(commonName, ":")
	if idx == -1 {
		return commonName, ""
	}
	doc := NormalizeDocument(commonName[idx+1:])
	isCPF := len(doc) == 11 && IsDigits(doc)
	if !isCPF && !hasCNPJFormat(doc) {
		return commonName, ""
	}
	return commonName[:idx], doc
}
