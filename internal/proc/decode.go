package proc

// Decoded is one line of output, or the tail of one that never ended.
type Decoded struct {
	Text string
	// ReplaceLast reports that this output overwrote the last line of the
	// same stream, as a progress bar using "\r" does.
	ReplaceLast bool
}

// Decoder splits a byte stream into lines, keeping "\r" progress updates
// apart from "\n" lines. It carries partial lines across reads, so a
// multi-byte character or a long line split by the pipe is not lost.
type Decoder struct {
	buf        []byte
	activeLine bool
}

// Push decodes the bytes read so far.
func (d *Decoder) Push(p []byte) []Decoded {
	var out []Decoded
	for _, b := range p {
		switch b {
		case '\r':
			d.emit(true, &out)
		case '\n':
			d.emit(false, &out)
		default:
			d.buf = append(d.buf, b)
		}
	}
	return out
}

// Finish returns the text left without a newline, if any.
func (d *Decoder) Finish() (Decoded, bool) {
	if len(d.buf) == 0 {
		d.activeLine = false
		return Decoded{}, false
	}
	out := Decoded{Text: string(d.buf), ReplaceLast: d.activeLine}
	d.buf = d.buf[:0]
	d.activeLine = false
	return out, true
}

func (d *Decoder) emit(carriageReturn bool, out *[]Decoded) {
	if len(d.buf) == 0 {
		if !carriageReturn {
			d.activeLine = false
		}
		return
	}
	*out = append(*out, Decoded{Text: string(d.buf), ReplaceLast: d.activeLine})
	d.buf = d.buf[:0]
	d.activeLine = carriageReturn
}
