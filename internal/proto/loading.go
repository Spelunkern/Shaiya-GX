package proto

// GXLoading tells World that the loading screen is up (1) or gone (0). While
// up, the character is not shown to others and cannot be attacked.
const GXLoading Opcode = 0x7F33

func LoadingPacket(on bool) []byte {
	w := NewWriter(GXLoading)
	if on {
		w.U8(1)
	} else {
		w.U8(0)
	}
	return w.Bytes()
}
