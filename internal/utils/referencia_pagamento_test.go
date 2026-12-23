package utils

import (
	"encoding/json"
	"testing"
)

func TestExtrairReferenciaPagamento(t *testing.T) {
	casos := map[string]string{
		"PayPay":                     `{"entity_id":"00123","reference_id":219485482}`,
		"AppyPay criação":            `{"responseStatus":{"reference":{"entity":"00123","referenceNumber":"219485482"}}}`,
		"AppyPay notificação":        `{"reference":{"entity":"00123","referenceNumber":"219485482"}}`,
		"AppyPay consulta":           `{"payment":{"reference":{"entity":"00123","referenceNumber":"219485482"}}}`,
		"AppyPay evento da consulta": `{"payment":{"transactionEvents":[{"responseStatus":{"reference":{"entity":"00123","referenceNumber":"219485482"}}}]}}`,
	}
	for nome, bruto := range casos {
		var m map[string]any
		if err := json.Unmarshal([]byte(bruto), &m); err != nil {
			t.Fatal(err)
		}
		r := ExtrairReferenciaPagamento(m)
		if r == nil || r.Entidade != "00123" || r.Numero != "219485482" {
			t.Errorf("%s: %+v", nome, r)
		}
	}
	for _, bruto := range []string{`{}`, `{"reference":null}`, `{"entity_id":"00123"}`, `{"reference":{"referenceNumber":"1"}}`} {
		var m map[string]any
		if err := json.Unmarshal([]byte(bruto), &m); err != nil {
			t.Fatal(err)
		}
		if r := ExtrairReferenciaPagamento(m); r != nil {
			t.Errorf("%s: esperava nil, veio %+v", bruto, r)
		}
	}
}
