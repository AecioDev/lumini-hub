package pkcs12

import (
	"encoding/asn1"
	"errors"
	"fmt"
)

// Este arquivo não vem da biblioteca original: é o que permite ler BER.
//
// O BER aceita formas que o DER, único que o encoding/asn1 lê, proíbe: tamanho indefinido (o elemento
// termina num marcador 00 00), tamanho escrito com bytes a mais e texto binário dividido em pedaços.

// Limites para um arquivo que vem de fora. Um certificado A1 tem poucos KB, cada camada dele tem cerca de
// 10 níveis e os programas usam de 1 a poucas centenas de milhares de iterações.
const (
	maxSize       = 1 << 20
	maxDepth      = 32
	maxIterations = 5_000_000
)

var errTruncated = errors.New("pkcs12: BER: truncated data")

// berToDER converte o primeiro elemento de in para DER; o que vier depois dele fica como está. O que já é
// DER sai igual. O conteúdo de um OCTET STRING nunca é interpretado nem alterado, só tem os pedaços
// juntados: é sobre ele que o MAC é calculado.
func berToDER(in []byte) ([]byte, error) {
	if len(in) > maxSize {
		return nil, fmt.Errorf("pkcs12: BER: data too large (%d bytes, maximum %d)", len(in), maxSize)
	}
	element, rest, err := readElement(in, 0)
	if err != nil {
		return nil, err
	}
	return append(element.appendDER(nil), rest...), nil
}

// berElement é um elemento já convertido: identificador (classe e tipo) e conteúdo em DER.
type berElement struct {
	id      []byte
	content []byte
}

func (e berElement) appendDER(out []byte) []byte {
	out = append(out, e.id...)
	size := len(e.content)
	if size < 0x80 {
		out = append(out, byte(size))
	} else {
		var digits []byte
		for ; size > 0; size >>= 8 {
			digits = append([]byte{byte(size)}, digits...)
		}
		out = append(append(out, 0x80|byte(len(digits))), digits...)
	}
	return append(out, e.content...)
}

const (
	idOctetString            = 0x04
	idConstructedOctetString = 0x24
	constructedBit           = 0x20
)

// readElement lê um elemento de in e devolve o que sobrou depois dele. Cada chamada consome pelo menos 2
// bytes, então a leitura sempre termina.
func readElement(in []byte, depth int) (element berElement, rest []byte, err error) {
	if depth > maxDepth {
		return element, nil, errors.New("pkcs12: BER: too many nested elements")
	}

	id, rest, err := readIdentifier(in)
	if err != nil {
		return element, nil, err
	}
	size, indefinite, rest, err := readLength(rest)
	if err != nil {
		return element, nil, err
	}
	element.id = id
	constructed := id[0]&constructedBit != 0

	if !constructed {
		if indefinite {
			return element, nil, errors.New("pkcs12: BER: indefinite length in a primitive element")
		}
		element.content = rest[:size]
		return element, rest[size:], nil
	}

	// body é onde estão os filhos: os size bytes do elemento ou, no tamanho indefinido, tudo até o marcador
	body := rest
	if !indefinite {
		body, rest = rest[:size], rest[size:]
	}
	joining := id[0] == idConstructedOctetString
	for {
		if indefinite && len(body) >= 2 && body[0] == 0 && body[1] == 0 {
			rest = body[2:]
			break
		}
		if !indefinite && len(body) == 0 {
			break
		}
		var child berElement
		if child, body, err = readElement(body, depth+1); err != nil {
			return element, nil, err
		}
		if !joining {
			element.content = child.appendDER(element.content)
		} else if child.id[0] == idOctetString {
			element.content = append(element.content, child.content...)
		} else {
			return element, nil, errors.New("pkcs12: BER: unexpected element inside an octet string")
		}
	}
	if joining {
		element.id = []byte{idOctetString}
	}
	return element, rest, nil
}

// readIdentifier lê a classe e o tipo, que ocupam 1 byte, ou mais nos tipos de número alto.
func readIdentifier(in []byte) (id, rest []byte, err error) {
	if len(in) == 0 {
		return nil, nil, errTruncated
	}
	if in[0] == 0 {
		return nil, nil, errors.New("pkcs12: BER: unexpected end-of-contents marker")
	}
	size := 1
	if in[0]&0x1f == 0x1f {
		for more := true; more; size++ {
			if size >= len(in) {
				return nil, nil, errTruncated
			}
			if size > 4 {
				return nil, nil, errors.New("pkcs12: BER: tag number too large")
			}
			more = in[size]&0x80 != 0
		}
	}
	return in[:size], in[size:], nil
}

// readLength lê o tamanho do conteúdo, que nunca passa do que resta em in.
func readLength(in []byte) (size int, indefinite bool, rest []byte, err error) {
	if len(in) == 0 {
		return 0, false, nil, errTruncated
	}
	first, rest := in[0], in[1:]
	switch {
	case first == 0x80:
		return 0, true, rest, nil
	case first == 0xff:
		return 0, false, nil, errors.New("pkcs12: BER: invalid length")
	case first < 0x80:
		size = int(first)
	default:
		digits := int(first & 0x7f)
		if digits > len(rest) {
			return 0, false, nil, errTruncated
		}
		for _, digit := range rest[:digits] {
			if size = size<<8 | int(digit); size > maxSize {
				return 0, false, nil, errTruncated // in tem no máximo maxSize bytes
			}
		}
		rest = rest[digits:]
	}
	if size > len(rest) {
		return 0, false, nil, errTruncated
	}
	return size, false, rest, nil
}

// joinOctetString devolve o conteúdo de um OCTET STRING que está num campo com identificador próprio
// ("[0] IMPLICIT"). Nele o tipo não aparece no arquivo, então berToDER não tem como saber que os filhos
// são pedaços a juntar: quem sabe é quem conhece o campo.
func joinOctetString(value asn1.RawValue) ([]byte, error) {
	if !value.IsCompound {
		return value.Bytes, nil
	}
	var content []byte
	for rest := value.Bytes; len(rest) > 0; {
		var piece asn1.RawValue
		var err error
		if rest, err = asn1.Unmarshal(rest, &piece); err != nil {
			return nil, err
		}
		if piece.Class != asn1.ClassUniversal || piece.Tag != asn1.TagOctetString || piece.IsCompound {
			return nil, errors.New("pkcs12: BER: unexpected element inside an octet string")
		}
		content = append(content, piece.Bytes...)
	}
	return content, nil
}

// checkIterations recusa um número de iterações que prenderia o servidor por minutos calculando a chave.
func checkIterations(iterations int) error {
	if iterations > maxIterations {
		return fmt.Errorf("pkcs12: too many iterations (%d, maximum %d)", iterations, maxIterations)
	}
	return nil
}
