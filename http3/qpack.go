package http3

import (
	"io"

	"github.com/quic-go/qpack"
)

func decodeQPACKFull(decoder *qpack.Decoder, data []byte) ([]qpack.HeaderField, error) {
	decode := decoder.Decode(data)
	fields := make([]qpack.HeaderField, 0)
	for {
		field, err := decode()
		if err == io.EOF {
			return fields, nil
		}
		if err != nil {
			return nil, err
		}
		fields = append(fields, field)
	}
}
