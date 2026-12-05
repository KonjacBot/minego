package slot

import (
	"fmt"

	pk "github.com/KonjacBot/minego/v2/pkg/mc/net/packet"
	"github.com/KonjacBot/minego/v2/pkg/mc/wire"
)

type Component interface {
	ID() string

	pk.Field
}

type componentCreator func() Component

var components = make(map[int]componentCreator)
var componentIDs = make(map[string]int)

// skippers holds one zero value per component id that can skip itself: Skip
// does not use its receiver, so a shared value avoids building a component
// just to learn where it ends.
var skippers []interface{ Skip(*wire.Reader) }

// ComponentFromID 回傳協定編號 id 的元件;沒有登記的編號回 nil(呼叫端要當解碼錯誤)。
func ComponentFromID(id int) Component {
	if components[id] == nil {
		return nil
	}
	return components[id]()
}

// ComponentID returns the protocol registry ID for the named data component.
func ComponentID(identifier string) (int, bool) {
	id, ok := componentIDs[identifier]
	return id, ok
}

// RegisterComponent 登記協定編號 id 的元件。編號來自 component 套件的編號表,不是登記順序;
// 編號或名稱重複就 panic,因為那表示表錯了,不是執行時的狀況。
func RegisterComponent(id int, c componentCreator) {
	proto := c()
	identifier := proto.ID()
	if _, exists := componentIDs[identifier]; exists {
		panic("duplicate data component registration: " + identifier)
	}
	if _, exists := components[id]; exists {
		panic(fmt.Sprintf("duplicate data component id %d (%s)", id, identifier))
	}
	components[id] = c
	if s, ok := proto.(interface{ Skip(*wire.Reader) }); ok {
		for len(skippers) <= id {
			skippers = append(skippers, nil)
		}
		skippers[id] = s
	}
	componentIDs[identifier] = id
}
