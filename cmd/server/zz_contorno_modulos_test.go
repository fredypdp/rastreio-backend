package main

import "spuri/internal/modulos"

// Os testes de integração desta suíte foram escritos antes do bloqueio por
// módulo (Parte 9) e agem como academia sem assinatura. Para eles todos os
// módulos ficam ativos (limite alto); o bloqueio continua ligado. Os testes do
// próprio bloqueio (modulos_bloqueio_test.go) restauram o estado real com
// comAssinaturasReais.
func init() { modulos.EstadoParaTestes = todosOsModulosAtivosParaTestes }

func todosOsModulosAtivosParaTestes(_, modulo string) (modulos.EstadoModulo, bool) {
	return modulos.EstadoModulo{Modulo: modulo, Ativo: true, Plano: modulos.PlanoAnual, Origem: modulos.OrigemManual,
		Limite: 1_000_000, LimiteContratado: 1_000_000, RecursosExcluidos: []string{}}, true
}
