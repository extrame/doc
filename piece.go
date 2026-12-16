package doc

import "encoding/binary"

const (
	// clxtPrc starts a run of printer control data, which carries no text.
	clxtPrc = 0x01
	// clxtPcdt starts the piece table.
	clxtPcdt = 0x02
	// fcCompressed marks a piece whose characters take one byte each.
	fcCompressed = 0x40000000
	// fcMask keeps the file offset of a piece.
	fcMask = 0x3FFFFFFF
)

// piece is one run of text: character positions cpStart..cpEnd live at fc in
// the WordDocument stream, either as single byte characters or as UTF-16.
type piece struct {
	cpStart    uint32
	cpEnd      uint32
	fc         uint32
	compressed bool
}

// parsePieceTable locates the piece table inside the table stream and returns
// its runs in order.
func parsePieceTable(table []byte, fib *fileInfoBlock) ([]piece, error) {
	if fib.lcbClx == 0 {
		return nil, ErrNoPieceTable
	}
	start := int(fib.fcClx)
	end := start + int(fib.lcbClx)
	if start < 0 || end > len(table) {
		return nil, ErrCorruptPieceTable
	}
	clx := table[start:end]

	for i := 0; i < len(clx); {
		switch clx[i] {
		case clxtPrc:
			// A Prc is a two byte length followed by that many bytes.
			if i+3 > len(clx) {
				return nil, ErrCorruptPieceTable
			}
			i += 3 + int(binary.LittleEndian.Uint16(clx[i+1:]))
		case clxtPcdt:
			if i+5 > len(clx) {
				return nil, ErrCorruptPieceTable
			}
			size := int(binary.LittleEndian.Uint32(clx[i+1:]))
			if i+5+size > len(clx) {
				return nil, ErrCorruptPieceTable
			}
			return parsePlcPcd(clx[i+5 : i+5+size])
		default:
			return nil, ErrCorruptPieceTable
		}
	}
	return nil, ErrNoPieceTable
}

// parsePlcPcd reads a PlcPcd: one more character position than pieces, followed
// by the pieces themselves.
func parsePlcPcd(data []byte) ([]piece, error) {
	if len(data) < 4 || (len(data)-4)%12 != 0 {
		return nil, ErrCorruptPieceTable
	}
	count := (len(data) - 4) / 12
	pieces := make([]piece, 0, count)
	pcds := (count + 1) * 4
	for i := 0; i < count; i++ {
		pcd := data[pcds+i*8:]
		raw := binary.LittleEndian.Uint32(pcd[2:])
		p := piece{
			cpStart:    binary.LittleEndian.Uint32(data[i*4:]),
			cpEnd:      binary.LittleEndian.Uint32(data[(i+1)*4:]),
			compressed: raw&fcCompressed != 0,
		}
		p.fc = raw & fcMask
		if p.compressed {
			// The offset of a compressed piece counts characters, not bytes.
			p.fc /= 2
		}
		if p.cpEnd < p.cpStart {
			return nil, ErrCorruptPieceTable
		}
		pieces = append(pieces, p)
	}
	return pieces, nil
}
