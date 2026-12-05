package block

import (
	"math/bits"

	"github.com/KonjacBot/minego/v3/pkg/mc/nbt"
)

// Block 是一個帶屬性值的方塊,寫法同以前:block.OakLog{Axis: block.Y}。
// 它只是給人寫、給人讀的樣子;存在區塊與封包裡的是 StateID,
// 兩者的對應全部查 states.go 的表(StateOf、StateList),不靠反射。
type Block interface {
	ID() string
}

//go:generate go run ./generator/states

var (
	// StateList[s] 是狀態編號 s 的方塊值。啟動時一次組好,之後唯讀。
	StateList []Block

	// stateKind[s] 是狀態 s 屬於哪一種方塊(kindFirst 的索引)。
	stateKind [numStates]uint16
	// stateFlags[s] 是狀態 s 的旗標,見 Flags。
	stateFlags [numStates]StateFlags
	// orderPos[o][屬性值] 是該值在順序 o 裡的位數加一(0 表示這個順序沒有這個值)。
	orderPos [len(orderValues)][]uint8
)

// BitsPerBlock indicates how many bits are needed to represent all possible
// block states. This value is used to determine the size of the global palette.
var BitsPerBlock int

type (
	StateID int
	State   struct {
		Name       string
		Properties nbt.RawMessage
	}
)

// StateFlags 是每個狀態預先算好的性質,查表一次就拿到,不用組出 Block 再判斷型別。
// 碰撞形狀不在這裡:資料集裡沒有它,需要時要先補來源資料再加旗標。
type StateFlags uint8

const (
	FlagAir         StateFlags = 1 << iota // air、cave_air、void_air
	FlagLiquid                             // water、lava
	FlagWaterlogged                        // 有 waterlogged 屬性且為 true
)

func (s *State) Block() (Block, error) {
	// Get an empty Block object
	block, ok := FromID[s.Name]
	if !ok {
		return nil, UnknownBlockErr{s.Name}
	}

	// Set property values
	if s.Properties.Type != nbt.TagEnd {
		err := s.Properties.Unmarshal(&block)
		if err != nil {
			return nil, err
		}
	}
	return block, nil
}

type UnknownBlockErr struct {
	Name string
}

func (u UnknownBlockErr) Error() string {
	return "unknown block: " + u.Name
}

// stateProps 由 states.go 為每個方塊型別產生:回傳種類編號與依 struct 欄位順序排的屬性值。
// 用方法而不是 type switch,查詢是一次介面呼叫;不放進 Block 介面,外面自訂的 Block 實作不受影響。
type statePropser interface {
	stateProps() (kind int, v [maxProps]uint8)
}

// StateOf 回傳 b 對應的狀態編號。不是本套件的方塊型別,或屬性值不在合法範圍時 ok 為 false。
func StateOf(b Block) (id StateID, ok bool) {
	p, isBlock := b.(statePropser)
	if !isBlock {
		return 0, false
	}
	kind, v := p.stateProps()
	s := kindFirst[kind]
	start, end := int(kindPropStart[kind]), int(kindPropStart[kind+1])
	for i := start; i < end; i++ {
		pos := orderPos[propOrder[i]]
		x := v[i-start]
		if int(x) >= len(pos) || pos[x] == 0 {
			return 0, false
		}
		s += uint32(pos[x]-1) * uint32(propStride[i])
	}
	return StateID(s), true
}

// StateOfOrZero 同 StateOf,但認不得時回傳 0(air),等同以前 ToStateID[b] 的寫法。
func StateOfOrZero(b Block) StateID {
	id, _ := StateOf(b)
	return id
}

// BlockOf 回傳狀態編號 s 的方塊值;編號超出範圍時 ok 為 false。
func BlockOf(s StateID) (Block, bool) {
	if uint(s) >= numStates {
		return nil, false
	}
	return StateList[s], true
}

// Flags 回傳狀態 s 的旗標;編號超出範圍時為 0。
func Flags(s StateID) StateFlags {
	if uint(s) >= numStates {
		return 0
	}
	return stateFlags[s]
}

// KindOf 回傳狀態 s 屬於第幾種方塊(同一種方塊的所有屬性組合共用),超出範圍時為 -1。
// 種類編號只用來比較與查表,不是協定裡的方塊編號。
func KindOf(s StateID) int {
	if uint(s) >= numStates {
		return -1
	}
	return int(stateKind[s])
}

// buildState 依種類與種類內的偏移組出方塊值。
func buildState(kind int, off uint32) Block {
	var v [maxProps]uint8
	start, end := int(kindPropStart[kind]), int(kindPropStart[kind+1])
	for i := start; i < end; i++ {
		vals := orderValues[propOrder[i]]
		v[i-start] = vals[(off/uint32(propStride[i]))%uint32(len(vals))]
	}
	return kindNew[kind](v)
}

func boolU8(b bool) uint8 {
	if b {
		return 1
	}
	return 0
}

// intU8 把 Integer 屬性收進一個位元組;超出範圍的值回傳 255,查 orderPos 時會被當成不合法。
func intU8(n int) uint8 {
	if n < 0 || n > 254 {
		return 255
	}
	return uint8(n)
}

func init() {
	for o, vals := range orderValues {
		max := 0
		for _, v := range vals {
			max = int(v)
		}
		for _, v := range vals {
			if int(v) > max {
				max = int(v)
			}
		}
		pos := make([]uint8, max+1)
		for digit, v := range vals {
			pos[v] = uint8(digit + 1)
		}
		orderPos[o] = pos
	}

	StateList = make([]Block, numStates)
	for k := 0; k < numKinds; k++ {
		first, end := kindFirst[k], kindFirst[k+1]
		flags := kindFlags[k]
		wl := int(kindWaterlogged[k])
		for s := first; s < end; s++ {
			stateKind[s] = uint16(k)
			f := flags
			if wl >= 0 {
				p := int(kindPropStart[k]) + wl
				vals := orderValues[propOrder[p]]
				if vals[((s-first)/uint32(propStride[p]))%uint32(len(vals))] != 0 {
					f |= FlagWaterlogged
				}
			}
			stateFlags[s] = f
			StateList[s] = buildState(k, s-first)
		}
	}
	BitsPerBlock = bits.Len(uint(len(StateList)))
}
