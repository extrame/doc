package doc

import "encoding/binary"

const (
	// wIdent is the identifier every Word 97 or later document starts with.
	wIdent = 0xA5EC
	// word97 is the first nFib the layout below applies to.
	word97 = 0x00C1

	// Offsets inside the File Information Block.
	offsetFlags     = 0x0A
	offsetCcpText   = 0x4C
	offsetCbRgFcLcb = 0x98
	offsetFcClx     = 0x1A2
	offsetLcbClx    = 0x1A6

	// fibRgFcLcb97 holds 93 pairs of a file offset and a length. The piece
	// table needs the 34th pair, so a shorter block cannot hold it.
	fcLcbPairs = 34
	fibSize    = offsetLcbClx + 4

	// Flags of the File Information Block.
	flagComplex     = 0x0004
	flagEncrypted   = 0x0100
	flagWhichTblStm = 0x0200
)

// fileInfoBlock is the part of the File Information Block a text extraction
// needs: which table stream holds the piece table and where the main text ends.
type fileInfoBlock struct {
	nFib    uint16
	flags   uint16
	ccpText uint32
	fcClx   uint32
	lcbClx  uint32
}

// usesOneTable reports whether the document keeps its tables in 1Table rather
// than 0Table.
func (fib *fileInfoBlock) usesOneTable() bool {
	return fib.flags&flagWhichTblStm != 0
}

// parseFileInfoBlock reads the File Information Block at the start of the
// WordDocument stream.
func parseFileInfoBlock(stream []byte) (*fileInfoBlock, error) {
	if len(stream) < fibSize || binary.LittleEndian.Uint16(stream) != wIdent {
		return nil, ErrNotWordDocument
	}
	fib := &fileInfoBlock{
		nFib:  binary.LittleEndian.Uint16(stream[2:]),
		flags: binary.LittleEndian.Uint16(stream[offsetFlags:]),
	}
	if fib.nFib < word97 {
		// Word 6 and 95 keep the information block in another layout.
		return nil, ErrUnsupportedVersion
	}
	if fib.flags&flagEncrypted != 0 {
		return nil, ErrEncrypted
	}
	if binary.LittleEndian.Uint16(stream[offsetCbRgFcLcb:]) < fcLcbPairs {
		return nil, ErrCorruptPieceTable
	}
	fib.ccpText = binary.LittleEndian.Uint32(stream[offsetCcpText:])
	fib.fcClx = binary.LittleEndian.Uint32(stream[offsetFcClx:])
	fib.lcbClx = binary.LittleEndian.Uint32(stream[offsetLcbClx:])
	return fib, nil
}
