package crypto

import (
	"strings"
	"unicode/utf16"
)

type lzContext struct {
	dictionary         map[string]int
	dictionaryToCreate map[string]bool
	c                  string
	wc                 string
	w                  string
	enlargeIn          int
	dictSize           int
	numBits            int
	dataVal            int
	dataPosition       int
	bitsPerChar        int
	pushOutput         func(int)
}

func newLZContext(bitsPerChar int, pushOutput func(int)) *lzContext {
	return &lzContext{
		dictionary:         make(map[string]int),
		dictionaryToCreate: make(map[string]bool),
		enlargeIn:          2,
		dictSize:           3,
		numBits:            2,
		dataVal:            0,
		dataPosition:       0,
		bitsPerChar:        bitsPerChar,
		pushOutput:         pushOutput,
	}
}

func (ctx *lzContext) writeBit(bit int) {
	ctx.dataVal = (ctx.dataVal << 1) | bit
	if ctx.dataPosition == ctx.bitsPerChar-1 {
		ctx.dataPosition = 0
		ctx.pushOutput(ctx.dataVal)
		ctx.dataVal = 0
	} else {
		ctx.dataPosition++
	}
}

func (ctx *lzContext) writeBits(val int, numBits int) {
	for i := 0; i < numBits; i++ {
		ctx.writeBit(val & 1)
		val >>= 1
	}
}

func (ctx *lzContext) flush() {
	for {
		ctx.dataVal = (ctx.dataVal << 1)
		if ctx.dataPosition == ctx.bitsPerChar-1 {
			ctx.pushOutput(ctx.dataVal)
			break
		}
		ctx.dataPosition++
	}
}

// Compress compresses a string using standard LZ-String UTF-16 format.
func Compress(uncompressed string) string {
	if uncompressed == "" {
		return ""
	}

	var output []uint16
	ctx := newLZContext(16, func(v int) {
		output = append(output, uint16(v))
	})

	compressWithContext(uncompressed, ctx)
	return string(utf16.Decode(output))
}

// CompressToEncodedURIComponent compresses a string to LZ-String URI component encoding.
func CompressToEncodedURIComponent(uncompressed string) string {
	if uncompressed == "" {
		return ""
	}

	var output strings.Builder
	ctx := newLZContext(6, func(v int) {
		output.WriteByte(uriKeyStr[v])
	})

	compressWithContext(uncompressed, ctx)
	return output.String()
}

func compressWithContext(uncompressed string, ctx *lzContext) {
	u16 := utf16.Encode([]rune(uncompressed))

	for ii := 0; ii < len(u16); ii++ {
		ctx.c = string(utf16.Decode([]uint16{u16[ii]}))
		if _, ok := ctx.dictionary[ctx.c]; !ok {
			ctx.dictionary[ctx.c] = ctx.dictSize
			ctx.dictSize++
			ctx.dictionaryToCreate[ctx.c] = true
		}

		ctx.wc = ctx.w + ctx.c
		if _, ok := ctx.dictionary[ctx.wc]; ok {
			ctx.w = ctx.wc
		} else {
			if ctx.dictionaryToCreate[ctx.w] {
				wU16 := utf16.Encode([]rune(ctx.w))
				charVal := int(wU16[0])
				if charVal < 256 {
					ctx.writeBits(0, ctx.numBits)
					ctx.writeBits(charVal, 8)
				} else {
					ctx.writeBits(1, ctx.numBits)
					ctx.writeBits(charVal, 16)
				}
				ctx.enlargeIn--
				if ctx.enlargeIn == 0 {
					ctx.enlargeIn = 1 << ctx.numBits
					ctx.numBits++
				}
				delete(ctx.dictionaryToCreate, ctx.w)
			} else {
				value := ctx.dictionary[ctx.w]
				ctx.writeBits(value, ctx.numBits)
			}
			ctx.enlargeIn--
			if ctx.enlargeIn == 0 {
				ctx.enlargeIn = 1 << ctx.numBits
				ctx.numBits++
			}
			ctx.dictionary[ctx.wc] = ctx.dictSize
			ctx.dictSize++
			ctx.w = ctx.c
		}
	}

	if ctx.w != "" {
		if ctx.dictionaryToCreate[ctx.w] {
			wU16 := utf16.Encode([]rune(ctx.w))
			charVal := int(wU16[0])
			if charVal < 256 {
				ctx.writeBits(0, ctx.numBits)
				ctx.writeBits(charVal, 8)
			} else {
				ctx.writeBits(1, ctx.numBits)
				ctx.writeBits(charVal, 16)
			}
			ctx.enlargeIn--
			if ctx.enlargeIn == 0 {
				ctx.enlargeIn = 1 << ctx.numBits
				ctx.numBits++
			}
			delete(ctx.dictionaryToCreate, ctx.w)
		} else {
			value := ctx.dictionary[ctx.w]
			ctx.writeBits(value, ctx.numBits)
		}
		ctx.enlargeIn--
		if ctx.enlargeIn == 0 {
			ctx.enlargeIn = 1 << ctx.numBits
			ctx.numBits++
		}
	}

	// Mark the end of the stream with code 2
	ctx.writeBits(2, ctx.numBits)
	ctx.flush()
}
