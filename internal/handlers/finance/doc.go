// Package finance é o financeiro: serviço (cobranças, mensalidades, provedores,
// reconciliação) e HTTP num só pacote (Plano de Atualizações 1, Parte 2 e
// ponto 31 de "Interpretações").
//
// Regra da divisão de internal/handlers em pacotes: um pacote de módulo não
// importa outro pacote de módulo. O que dois ou mais módulos usam vive em
// spuri/internal/handlers/apoio, e os helpers de teste compartilhados, em
// spuri/internal/handlers/testsupport. Este pacote é a única exceção: é um
// pacote de base, que assinaturas, comunicação e serviços extras importam,
// porque é o mesmo pacote que tem o serviço financeiro. O teste
// TestPacotesDeModuloNaoSeImportam (pacote apoio) garante a regra.
//
// Ciclos de importação (por que o código está assim):
//   - este pacote importa apoio, middleware, modulos e facturacao. Por isso
//     apoio não o pode importar: o que em apoio usava o financeiro veio para
//     aqui (financeiro_http.go) ou foi para servicosextras;
//   - modulos não o pode importar (apoio, middleware e notificacoes importam
//     modulos). O contrato entre os dois está em modulos/contrato_financeiro.go
//     e é exposto aqui como aliases (contrato_modulos.go).
package finance
