package main

import (
	"net/http"
	"strings"
	"testing"
)

// 貸し手が無効にしたテンプレートでは、VM の作成を受け付けず、資源も予約しない（#51）。
func TestDisabledTemplateCannotCreateInstance(t *testing.T) {
	t.Parallel()

	api := newVMAPI(t)
	api.store.Data.SizeOffer.Enabled = false

	res := api.call(t, "alice", http.MethodPost, createPath, "create-key", createBody)
	expectVMStatus(t, res, http.StatusUnprocessableEntity)

	if !strings.Contains(res.Body.String(), "template.disabled") {
		t.Fatalf("body = %s", res.Body)
	}

	data := &api.store.Data
	if data.VM.ID != "" || data.Reserved != 0 || len(data.Receipts) != 0 ||
		data.ActiveLease.Free.Instances != 1 {
		t.Fatal("a disabled template must not create, reserve or accept anything")
	}
}

// テンプレートの登録のないホストは配置の候補に入らないので、候補がなければ作成できない。
// 候補の絞り込み自体は Offer の port の契約で、実際の問い合わせは #10 で実装する。
func TestInstanceCreationWithoutHostWithTemplateSource(t *testing.T) {
	t.Parallel()

	api := newVMAPI(t)
	api.store.Data.SizeOffer.Hosts = nil

	res := api.call(t, "alice", http.MethodPost, createPath, "create-key", createBody)
	if res.Code < http.StatusBadRequest || res.Code >= http.StatusInternalServerError {
		t.Fatalf("status %d: %s", res.Code, res.Body)
	}

	if api.store.Data.VM.ID != "" || api.store.Data.Reserved != 0 {
		t.Fatal("no VM may be placed without a host that has the template")
	}
}
