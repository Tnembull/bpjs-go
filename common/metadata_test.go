package common_test

import (
	"encoding/json"
	"testing"

	"github.com/Tnembull/bpjs-go/common"
)

func TestMetaDataUnmarshal(t *testing.T) {
	// 1. String code
	jsonStr := `{"code":"200","message":"Sukses"}`
	var meta1 common.MetaData
	if err := json.Unmarshal([]byte(jsonStr), &meta1); err != nil {
		t.Fatalf("unmarshal string code failed: %v", err)
	}
	if meta1.Code != "200" || !meta1.IsSuccess() || meta1.CodeInt() != 200 {
		t.Fatalf("unexpected meta1 values: %+v", meta1)
	}

	// 2. Integer code
	jsonInt := `{"code":200,"message":"Sukses"}`
	var meta2 common.MetaData
	if err := json.Unmarshal([]byte(jsonInt), &meta2); err != nil {
		t.Fatalf("unmarshal int code failed: %v", err)
	}
	if meta2.Code != "200" || !meta2.IsSuccess() || meta2.CodeInt() != 200 {
		t.Fatalf("unexpected meta2 values: %+v", meta2)
	}

	// 3. Alternative success code "1"
	jsonOne := `{"code":"1","message":"Sukses"}`
	var meta3 common.MetaData
	if err := json.Unmarshal([]byte(jsonOne), &meta3); err != nil {
		t.Fatalf("unmarshal code 1 failed: %v", err)
	}
	if !meta3.IsSuccess() || meta3.CodeInt() != 1 {
		t.Fatalf("expected IsSuccess true for code 1, got %+v", meta3)
	}

	// 4. Failure code 400
	jsonFail := `{"code":"400","message":"Bad Request"}`
	var meta4 common.MetaData
	if err := json.Unmarshal([]byte(jsonFail), &meta4); err != nil {
		t.Fatalf("unmarshal code 400 failed: %v", err)
	}
	if meta4.IsSuccess() || meta4.CodeInt() != 400 {
		t.Fatalf("expected IsSuccess false for code 400, got %+v", meta4)
	}

	// 5. Default pagination
	p := common.DefaultPagination()
	if p.PageSize != 10 || p.PageNumber != 1 {
		t.Fatalf("unexpected default pagination: %+v", p)
	}
}
