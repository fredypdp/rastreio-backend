package aggregates

import (
	"strings"
	"testing"
)

func TestEncarregadoDocumentoExigeNumeroEArquivo(t *testing.T) {
	enc := NewEncarregado()
	if err := enc.DefinirDocumento(TipoDocumentoBI, "001LA001", DocumentoMatricula{}, nil); err == nil || !strings.Contains(err.Error(), "PDF") {
		t.Fatalf("número sem arquivo deve ser recusado, veio %v", err)
	}
	if err := enc.DefinirDocumento("cedula", "001LA001", DocumentoMatricula{Path: "x"}, nil); err == nil {
		t.Fatal("tipo de documento desconhecido deve ser recusado")
	}
	if err := enc.DefinirDocumento(TipoDocumentoPassaporte, " n1234567 ", DocumentoMatricula{Path: "x"}, nil); err != nil {
		t.Fatal(err)
	}
	if !enc.Documento.Completo() || enc.Documento.Numero != "N1234567" {
		t.Fatalf("documento = %+v", enc.Documento)
	}
}

func TestNormalizarNumeroDocumentoPassaporte(t *testing.T) {
	// Formatos de vários países: Brasil, Portugal, EUA e outros.
	for _, ok := range []string{"CS265436", "H045489", "123456789", "E58728453", "A7186475", "E3905107K", "N00012"} {
		if n, err := NormalizarNumeroDocumento(TipoDocumentoPassaporte, ok); err != nil || n != ok {
			t.Errorf("%q deveria ser aceito sem alteração: %q %v", ok, n, err)
		}
	}
	if n, err := NormalizarNumeroDocumento(TipoDocumentoPassaporte, " cs 265-436 "); err != nil || n != "CS265436" {
		t.Errorf("espaços, hífens e minúsculas devem ser normalizados: %q %v", n, err)
	}
	for _, ruim := range []string{"", "12345", "ABCDEFG", "N123<456", strings.Repeat("1", 10)} {
		if _, err := NormalizarNumeroDocumento(TipoDocumentoPassaporte, ruim); err == nil {
			t.Errorf("%q deveria ser recusado", ruim)
		}
	}
}
