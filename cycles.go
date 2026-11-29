package main

import (
	"log"
)

type cycleCtx struct {
	enabled bool
	total   int
	last    int
}

type operandKind int

const (
	opReg operandKind = iota
	opMem
	opImm
)

type opPair struct {
	dest operandKind
	src  operandKind
}

var cycleTableMov = map[opPair]int{
	{opReg, opReg}: 2,
	{opReg, opMem}: 8,
	{opMem, opReg}: 9,
	{opMem, opImm}: 10,
	{opReg, opImm}: 4,
}

var cycleTableAddCmpSub = map[opPair]int{
	{opReg, opReg}: 3,
	{opReg, opMem}: 9,
	{opMem, opReg}: 16,
	{opReg, opImm}: 4,
	{opMem, opImm}: 17,
}

var cycles cycleCtx

func (c *cycleCtx) charge(spec string, dest, src operandKind, mod, rm byte) {
	if !c.enabled {
		c.last = 0
		return
	}

	var table map[opPair]int
	switch spec {
	case "MOV":
		table = cycleTableMov
	case "ADD", "CMP", "SUB":
		table = cycleTableAddCmpSub
	default:
		log.Printf("Unknown instruction spec: %s", spec)
		c.last = 0
		return
	}
	pair := opPair{dest: dest, src: src}
	// if pair is missing return 0 cycles
	if _, ok := table[pair]; !ok {
		log.Printf("Unknown operand pair: %v", pair)
		c.last = 0
		return
	}

	base := table[pair]
	cost := base
	if dest == opMem || src == opMem {
		cost += effectiveAddressCycles(mod, rm)
	}
	c.last = cost
	c.total = c.last + c.total

	log.Printf("cost: %d, last: %d, total: %d", cost, c.last, c.total)

}

func effectiveAddressCycles(mod, rm byte) int {
	// Calculate the effective address cycles based on mod and rm values
	if mod == 0x03 {
		// Register addressing mode, no additional cycles
		return 0
	} else if mod == 0x00 && rm == 0x06 {
		// Direct memory access
		return 6
	} else if mod == 0x00 {
		if rm == 0x00 || rm == 0x03 {
			// memory access with no displacement
			return 7
		} else if rm == 0x01 || rm == 0x02 {
			// Memory access with no displacement
			return 8
		} else if rm == 0x04 || rm == 0x05 || rm == 0x07 {
			// Memory access with no displacement
			return 5
		}
	} else if mod == 0x01 || mod == 0x02 {
		if rm == 0x00 || rm == 0x03 {
			// Memory access with 8-bit or 16-bit displacement
			return 11
		} else if rm == 0x01 || rm == 0x02 {
			// Memory access with 8-bit or 16-bit displacement
			return 12
		} else if rm == 0x04 || rm == 0x05 || rm == 0x06 || rm == 0x07 {
			// Memory access with 8-bit or 16-bit displacement
			return 9
		}
	}
	return 0
}
