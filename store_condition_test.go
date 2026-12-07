package aifinitsdk

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestNewProductApplicationStoreConditionDetail(t *testing.T) {
	frozen := (&NewProductApplication{Name: "a", StoreConditionDetail: StoreConditionPtr(StoreConditionFrozen)}).String()
	if !strings.Contains(frozen, `"storeConditionDetail":[0]`) {
		t.Fatalf("frozen must be sent as [0], got %s", frozen)
	}
	chilled := (&NewProductApplication{Name: "a", StoreConditionDetail: StoreConditionPtr(StoreConditionChilled)}).String()
	if !strings.Contains(chilled, `"storeConditionDetail":[1]`) {
		t.Fatalf("chilled must be sent as [1], got %s", chilled)
	}
	unset := (&NewProductApplication{Name: "a"}).String()
	if strings.Contains(unset, "storeConditionDetail") {
		t.Fatalf("unset must be omitted, got %s", unset)
	}
	upd := (&UpdateProductApplication{Id: 1, StoreConditionDetail: StoreConditionPtr(StoreConditionFrozen)}).String()
	if !strings.Contains(upd, `"storeConditionDetail":[0]`) {
		t.Fatalf("update frozen must be sent as [0], got %s", upd)
	}
	var legacy Product
	if err := json.Unmarshal([]byte(`{"storeConditionDetail":0}`), &legacy); err != nil || legacy.StoreConditionDetail == nil || *legacy.StoreConditionDetail != StoreConditionFrozen {
		t.Fatalf("legacy detail: %+v, %v", legacy, err)
	}
	var p Product
	if err := json.Unmarshal([]byte(`{"id":1,"storeConditionDetail":[1]}`), &p); err != nil || p.StoreConditionDetail == nil || *p.StoreConditionDetail != StoreConditionChilled {
		t.Fatalf("detail must read storeConditionDetail, got %+v err=%v", p.StoreConditionDetail, err)
	}
}
