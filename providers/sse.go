package providers

import (
	"bufio"
	"bytes"
	"errors"
	"io"
)

// sseEvent is one server-sent event. Event is empty when the stream sends
// data lines only.
type sseEvent struct {
	Event string
	Data  []byte
}

// errStopSSE ends readSSE early without an error.
var errStopSSE = errors.New("stop reading stream")

// readSSE calls fn for each event in r, in order. Comment lines are skipped,
// several data lines in one event are joined with newlines, and a data value
// of [DONE] ends the stream. Lines have no length limit, so large base64
// images in a single event are read whole. fn returning errStopSSE ends the
// stream without an error.
func readSSE(r io.Reader, fn func(sseEvent) error) error {
	br := bufio.NewReaderSize(r, 64*1024)
	var event string
	var data [][]byte

	dispatch := func() error {
		if len(data) == 0 {
			event = ""
			return nil
		}
		payload := bytes.Join(data, []byte("\n"))
		name := event
		event, data = "", nil
		if bytes.Equal(payload, []byte("[DONE]")) {
			return errStopSSE
		}
		return fn(sseEvent{Event: name, Data: payload})
	}

	for {
		line, err := br.ReadBytes('\n')
		if len(line) > 0 {
			line = bytes.TrimRight(line, "\r\n")
			switch {
			case len(line) == 0:
				if derr := dispatch(); derr != nil {
					return stopIsNil(derr)
				}
			case line[0] == ':':
			default:
				field, value, _ := bytes.Cut(line, []byte(":"))
				value = bytes.TrimPrefix(value, []byte(" "))
				switch string(field) {
				case "event":
					event = string(value)
				case "data":
					data = append(data, bytes.Clone(value))
				}
			}
		}
		if err == io.EOF {
			return stopIsNil(dispatch())
		}
		if err != nil {
			return err
		}
	}
}

func stopIsNil(err error) error {
	if errors.Is(err, errStopSSE) {
		return nil
	}
	return err
}
