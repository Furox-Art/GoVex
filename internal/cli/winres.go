package cli

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"sort"
	"unicode/utf16"
)

const (
	coffMachineAMD64 = 0x8664
	coffMachineARM64 = 0xAA64

	relocAMD64Addr32NB = 0x0003
	relocARM64Addr32NB = 0x0002

	resTypeIcon      uint32 = 3
	resTypeGroupIcon uint32 = 14
	resTypeVersion   uint32 = 16
	resLangENUS      uint32 = 0x0409
)

type icoImage struct {
	width      byte
	height     byte
	colorCount byte
	reserved   byte
	planes     uint16
	bitCount   uint16
	data       []byte
}

// ValidateICO verifies that icoPath points to a readable, valid Windows .ico file.
func ValidateICO(icoPath string) error {
	data, err := os.ReadFile(icoPath)
	if err != nil {
		return err
	}
	_, err = parseICO(data)
	return err
}

func parseICO(data []byte) ([]icoImage, error) {
	if len(data) < 6 {
		return nil, errors.New("invalid .ico file: truncated header")
	}
	reserved := binary.LittleEndian.Uint16(data[0:2])
	typ := binary.LittleEndian.Uint16(data[2:4])
	count := int(binary.LittleEndian.Uint16(data[4:6]))
	if reserved != 0 || typ != 1 || count <= 0 {
		return nil, errors.New("invalid .ico file: bad ICONDIR header")
	}
	dirEnd := 6 + count*16
	if len(data) < dirEnd {
		return nil, errors.New("invalid .ico file: truncated directory entries")
	}

	imgs := make([]icoImage, 0, count)
	for i := 0; i < count; i++ {
		ent := data[6+i*16 : 6+(i+1)*16]
		size := binary.LittleEndian.Uint32(ent[8:12])
		offset := binary.LittleEndian.Uint32(ent[12:16])
		if size == 0 || int(offset) < dirEnd || uint64(offset)+uint64(size) > uint64(len(data)) {
			return nil, fmt.Errorf("invalid .ico file: entry %d out of bounds", i)
		}
		imgs = append(imgs, icoImage{
			width:      ent[0],
			height:     ent[1],
			colorCount: ent[2],
			reserved:   ent[3],
			planes:     binary.LittleEndian.Uint16(ent[4:6]),
			bitCount:   binary.LittleEndian.Uint16(ent[6:8]),
			data:       data[offset : offset+size],
		})
	}
	return imgs, nil
}

type resLeaf struct {
	id   uint32
	data []byte
}

type resGroup struct {
	typ   uint32
	items []resLeaf
}

// WriteWindowsSyso generates a pure-Go COFF object file (.syso) embedding desktop.ico
// (RT_GROUP_ICON + RT_ICON) and RT_VERSION metadata so Go links them directly into the .exe.
func WriteWindowsSyso(outPath, goarch, icoPath, appTitle, origFilename string) error {
	icoBytes, err := os.ReadFile(icoPath)
	if err != nil {
		return fmt.Errorf("read %s: %w", icoPath, err)
	}
	imgs, err := parseICO(icoBytes)
	if err != nil {
		return fmt.Errorf("parse %s: %w", icoPath, err)
	}

	var machine uint16
	var relocType uint16
	switch goarch {
	case "amd64":
		machine = coffMachineAMD64
		relocType = relocAMD64Addr32NB
	case "arm64":
		machine = coffMachineARM64
		relocType = relocARM64Addr32NB
	default:
		return fmt.Errorf("unsupported Windows architecture %q for .syso resource embedding", goarch)
	}

	// 1. RT_ICON entries (type 3), IDs 1..N
	iconLeaves := make([]resLeaf, len(imgs))
	var grp bytes.Buffer
	_ = binary.Write(&grp, binary.LittleEndian, uint16(0)) // reserved
	_ = binary.Write(&grp, binary.LittleEndian, uint16(1)) // type = icon
	_ = binary.Write(&grp, binary.LittleEndian, uint16(len(imgs)))
	for i, img := range imgs {
		iconID := uint16(i + 1)
		iconLeaves[i] = resLeaf{id: uint32(iconID), data: img.data}
		grp.WriteByte(img.width)
		grp.WriteByte(img.height)
		grp.WriteByte(img.colorCount)
		grp.WriteByte(img.reserved)
		_ = binary.Write(&grp, binary.LittleEndian, img.planes)
		_ = binary.Write(&grp, binary.LittleEndian, img.bitCount)
		_ = binary.Write(&grp, binary.LittleEndian, uint32(len(img.data)))
		_ = binary.Write(&grp, binary.LittleEndian, iconID)
	}

	// 2. RT_GROUP_ICON (type 14), ID 1 (matches LoadIconW(hInst, 1))
	// 3. RT_VERSION (type 16), ID 1
	verPayload := buildVersionInfo(appTitle, origFilename)

	groups := []resGroup{
		{typ: resTypeIcon, items: iconLeaves},
		{typ: resTypeGroupIcon, items: []resLeaf{{id: 1, data: grp.Bytes()}}},
		{typ: resTypeVersion, items: []resLeaf{{id: 1, data: verPayload}}},
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].typ < groups[j].typ })

	rsrcData, relocOffsets := encodeRsrcSection(groups, resLangENUS)

	var coff bytes.Buffer
	// COFF File Header (20 bytes)
	sectionRawOffset := uint32(20 + 40)
	relocsOffset := sectionRawOffset + uint32(len(rsrcData))
	symtabOffset := relocsOffset + uint32(len(relocOffsets)*10)

	_ = binary.Write(&coff, binary.LittleEndian, machine)
	_ = binary.Write(&coff, binary.LittleEndian, uint16(1)) // NumberOfSections
	_ = binary.Write(&coff, binary.LittleEndian, uint32(0)) // TimeDateStamp
	_ = binary.Write(&coff, binary.LittleEndian, symtabOffset)
	_ = binary.Write(&coff, binary.LittleEndian, uint32(1)) // NumberOfSymbols
	_ = binary.Write(&coff, binary.LittleEndian, uint16(0)) // SizeOfOptionalHeader
	_ = binary.Write(&coff, binary.LittleEndian, uint16(0)) // Characteristics

	// Section Header ".rsrc" (40 bytes)
	var secName [8]byte
	copy(secName[:], ".rsrc")
	coff.Write(secName[:])
	_ = binary.Write(&coff, binary.LittleEndian, uint32(0)) // VirtualSize
	_ = binary.Write(&coff, binary.LittleEndian, uint32(0)) // VirtualAddress
	_ = binary.Write(&coff, binary.LittleEndian, uint32(len(rsrcData)))
	_ = binary.Write(&coff, binary.LittleEndian, sectionRawOffset)
	_ = binary.Write(&coff, binary.LittleEndian, relocsOffset)
	_ = binary.Write(&coff, binary.LittleEndian, uint32(0)) // PointerToLinenumbers
	_ = binary.Write(&coff, binary.LittleEndian, uint16(len(relocOffsets)))
	_ = binary.Write(&coff, binary.LittleEndian, uint16(0)) // NumberOfLinenumbers
	// IMAGE_SCN_CNT_INITIALIZED_DATA | IMAGE_SCN_MEM_READ
	_ = binary.Write(&coff, binary.LittleEndian, uint32(0x40000040))

	// Section raw data
	coff.Write(rsrcData)

	// Relocations (10 bytes each)
	for _, off := range relocOffsets {
		_ = binary.Write(&coff, binary.LittleEndian, off)
		_ = binary.Write(&coff, binary.LittleEndian, uint32(0)) // SymbolTableIndex (.rsrc)
		_ = binary.Write(&coff, binary.LittleEndian, relocType)
	}

	// Symbol Table (18 bytes for ".rsrc")
	coff.Write(secName[:])
	_ = binary.Write(&coff, binary.LittleEndian, uint32(0)) // Value
	_ = binary.Write(&coff, binary.LittleEndian, int16(1))  // SectionNumber (1-based)
	_ = binary.Write(&coff, binary.LittleEndian, uint16(0)) // Type
	coff.WriteByte(3)                                       // IMAGE_SYM_CLASS_STATIC
	coff.WriteByte(0)                                       // NumberOfAuxSymbols

	// String Table (4 bytes, empty)
	_ = binary.Write(&coff, binary.LittleEndian, uint32(4))

	return os.WriteFile(outPath, coff.Bytes(), 0o644)
}

func encodeRsrcSection(groups []resGroup, langID uint32) ([]byte, []uint32) {
	// Layout of .rsrc section:
	//   Root dir (16 + 8*len(groups))
	//   For each group: Level-2 dir (16 + 8*len(items))
	//   For each item across all groups: Level-3 dir (16 + 8*1)
	//   For each item across all groups: IMAGE_RESOURCE_DATA_ENTRY (16)
	//   Padded raw payloads (4-byte aligned)

	rootSize := 16 + 8*len(groups)
	lvl2Offsets := make([]int, len(groups))
	cur := rootSize
	totalItems := 0
	for i, g := range groups {
		lvl2Offsets[i] = cur
		cur += 16 + 8*len(g.items)
		totalItems += len(g.items)
	}

	lvl3Offsets := make([]int, totalItems)
	for i := 0; i < totalItems; i++ {
		lvl3Offsets[i] = cur
		cur += 16 + 8
	}

	dataEntryOffsets := make([]int, totalItems)
	for i := 0; i < totalItems; i++ {
		dataEntryOffsets[i] = cur
		cur += 16
	}

	payloadOffsets := make([]int, totalItems)
	idx := 0
	for _, g := range groups {
		for _, item := range g.items {
			payloadOffsets[idx] = cur
			cur += (len(item.data) + 3) &^ 3
			idx++
		}
	}

	buf := make([]byte, cur)
	writeDirHeader := func(off int, idEntries int) {
		binary.LittleEndian.PutUint16(buf[off+12:off+14], 0)
		binary.LittleEndian.PutUint16(buf[off+14:off+16], uint16(idEntries))
	}
	writeDirEntry := func(off int, id uint32, target uint32, isDir bool) {
		binary.LittleEndian.PutUint32(buf[off:off+4], id)
		if isDir {
			target |= 0x80000000
		}
		binary.LittleEndian.PutUint32(buf[off+4:off+8], target)
	}

	// Root directory
	writeDirHeader(0, len(groups))
	itemCursor := 0
	relocs := make([]uint32, 0, totalItems)
	for gi, g := range groups {
		writeDirEntry(16+gi*8, g.typ, uint32(lvl2Offsets[gi]), true)

		l2 := lvl2Offsets[gi]
		writeDirHeader(l2, len(g.items))
		sort.Slice(g.items, func(a, b int) bool { return g.items[a].id < g.items[b].id })

		for ii, item := range g.items {
			l3 := lvl3Offsets[itemCursor]
			de := dataEntryOffsets[itemCursor]
			po := payloadOffsets[itemCursor]

			writeDirEntry(l2+16+ii*8, item.id, uint32(l3), true)
			writeDirHeader(l3, 1)
			writeDirEntry(l3+16, langID, uint32(de), false)

			// IMAGE_RESOURCE_DATA_ENTRY
			binary.LittleEndian.PutUint32(buf[de:de+4], uint32(po))
			binary.LittleEndian.PutUint32(buf[de+4:de+8], uint32(len(item.data)))
			relocs = append(relocs, uint32(de))

			copy(buf[po:], item.data)
			itemCursor++
		}
	}

	return buf, relocs
}

func buildVersionInfo(appTitle, origFilename string) []byte {
	if appTitle == "" {
		appTitle = "GoVex App"
	}
	if origFilename == "" {
		origFilename = "app.exe"
	}

	var fixed bytes.Buffer
	_ = binary.Write(&fixed, binary.LittleEndian, uint32(0xFEEF04BD)) // dwSignature
	_ = binary.Write(&fixed, binary.LittleEndian, uint32(0x00010000)) // dwStrucVersion
	_ = binary.Write(&fixed, binary.LittleEndian, uint32(0x00010000)) // dwFileVersionMS (1.0)
	_ = binary.Write(&fixed, binary.LittleEndian, uint32(0))          // dwFileVersionLS (0.0)
	_ = binary.Write(&fixed, binary.LittleEndian, uint32(0x00010000)) // dwProductVersionMS
	_ = binary.Write(&fixed, binary.LittleEndian, uint32(0))          // dwProductVersionLS
	_ = binary.Write(&fixed, binary.LittleEndian, uint32(0x0000003F)) // dwFileFlagsMask
	_ = binary.Write(&fixed, binary.LittleEndian, uint32(0))          // dwFileFlags
	_ = binary.Write(&fixed, binary.LittleEndian, uint32(0x00040004)) // VOS_NT_WINDOWS32
	_ = binary.Write(&fixed, binary.LittleEndian, uint32(0x00000001)) // VFT_APP
	_ = binary.Write(&fixed, binary.LittleEndian, uint32(0))          // dwFileSubtype
	_ = binary.Write(&fixed, binary.LittleEndian, uint32(0))          // dwFileDateMS
	_ = binary.Write(&fixed, binary.LittleEndian, uint32(0))          // dwFileDateLS

	strItems := [][2]string{
		{"FileDescription", appTitle},
		{"FileVersion", "1.0.0.0"},
		{"InternalName", appTitle},
		{"OriginalFilename", origFilename},
		{"ProductName", appTitle},
		{"ProductVersion", "1.0.0.0"},
	}

	var strTableChildren bytes.Buffer
	for _, kv := range strItems {
		valBytes := utf16Z(kv[1])
		valWords := uint16(len(valBytes) / 2)
		node := encodeVersionNode(kv[0], 1, valWords, valBytes, nil)
		appendPadded4(&strTableChildren, node)
	}
	strTable := encodeVersionNode("040904B0", 1, 0, nil, strTableChildren.Bytes())
	stringFileInfo := encodeVersionNode("StringFileInfo", 1, 0, nil, strTable)

	var trans [4]byte
	binary.LittleEndian.PutUint16(trans[0:2], 0x0409)
	binary.LittleEndian.PutUint16(trans[2:4], 0x04B0)
	varNode := encodeVersionNode("Translation", 0, 4, trans[:], nil)
	varFileInfo := encodeVersionNode("VarFileInfo", 1, 0, nil, varNode)

	var rootChildren bytes.Buffer
	appendPadded4(&rootChildren, stringFileInfo)
	appendPadded4(&rootChildren, varFileInfo)

	return encodeVersionNode("VS_VERSION_INFO", 0, uint16(fixed.Len()), fixed.Bytes(), rootChildren.Bytes())
}

func encodeVersionNode(key string, wType, wValueLen uint16, value, children []byte) []byte {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.LittleEndian, uint16(0)) // placeholder wLength
	_ = binary.Write(&b, binary.LittleEndian, wValueLen)
	_ = binary.Write(&b, binary.LittleEndian, wType)
	b.Write(utf16Z(key))
	pad4(&b)
	if len(value) > 0 {
		b.Write(value)
		pad4(&b)
	}
	if len(children) > 0 {
		b.Write(children)
	}
	raw := b.Bytes()
	binary.LittleEndian.PutUint16(raw[0:2], uint16(len(raw)))
	return raw
}

func utf16Z(s string) []byte {
	u := utf16.Encode([]rune(s))
	out := make([]byte, (len(u)+1)*2)
	for i, c := range u {
		binary.LittleEndian.PutUint16(out[i*2:(i+1)*2], c)
	}
	return out
}

func pad4(b *bytes.Buffer) {
	for b.Len()%4 != 0 {
		b.WriteByte(0)
	}
}

func appendPadded4(b *bytes.Buffer, data []byte) {
	pad4(b)
	b.Write(data)
}
