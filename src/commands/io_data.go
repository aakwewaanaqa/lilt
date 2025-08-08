package commands

import (
	"io"
	"os"
)

type OutWriter struct {
	output []byte
	target io.Writer
	pos    int
}

func (o *OutWriter) Flush() (n int64, err error) {
	n, err = io.Copy(o.target, o)
	return
}

func (o *OutWriter) Read(p []byte) (n int, err error) {
	if o.pos >= len(o.output) {
		return 0, io.EOF
	}

	n = copy(p, o.output[o.pos:])
	o.pos += n

	return n, nil
}

func (o *OutWriter) Write(p []byte) (n int, err error) {
	o.output = append(o.output, p...)
	return len(p), nil
}

func (o *OutWriter) String() string {
	return string(o.output)
}

var Out = &OutWriter{
	output: []byte{},
	target: os.Stdout,
}
