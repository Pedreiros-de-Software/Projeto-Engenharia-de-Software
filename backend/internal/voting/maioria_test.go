package voting

import (
	"errors"
	"testing"
)

func TestAprovadoMaioriaSimples(t *testing.T) {
	testes := []struct {
		nome            string
		votosFavoraveis int
		votosContra     int
		esperado        bool
		erroEsperado    error
	}{
		{"Aprovado por um voto de diferenca", 6, 5, true, nil},
		{"Rejeitado em caso de empate", 5, 5, false, nil},
		{"Rejeitado quando contra supera favoraveis", 4, 5, false, nil},
		{"Zero votos favoraveis e zero contra", 0, 0, false, nil},
		{"Votos favoraveis negativos", -1, 0, false, ErrVotosFavoraveisInvalidos},
		{"Votos contra negativos", 0, -1, false, ErrVotosContraInvalidos},
	}

	for _, tc := range testes {
		t.Run(tc.nome, func(t *testing.T) {
			aprovado, err := AprovadoMaioriaSimples(tc.votosFavoraveis, tc.votosContra)
			if !errors.Is(err, tc.erroEsperado) {
				t.Fatalf("esperava erro %v, obteve %v", tc.erroEsperado, err)
			}
			if aprovado != tc.esperado {
				t.Errorf("esperava %v, obteve %v", tc.esperado, aprovado)
			}
		})
	}
}

func TestAprovadoMaioriaAbsoluta(t *testing.T) {
	testes := []struct {
		nome            string
		votosFavoraveis int
		totalAptos      int
		esperado        bool
		erroEsperado    error
	}{
		{"Aprovado em total par (6 de 10)", 6, 10, true, nil},
		{"Rejeitado exatamente na metade em total par (5 de 10)", 5, 10, false, nil},
		{"Aprovado em total impar (5 de 9)", 5, 9, true, nil},
		{"Rejeitado abaixo da metade em total impar (4 de 9)", 4, 9, false, nil},
		{"Unanimidade com total igual a 1", 1, 1, true, nil},
		{"Zero votos favoraveis valido", 0, 10, false, nil},
		{"Total de aptos zero", 0, 0, false, ErrTotalAptosMaioriaInvalido},
		{"Total de aptos negativo", 1, -3, false, ErrTotalAptosMaioriaInvalido},
		{"Votos favoraveis negativos", -1, 10, false, ErrVotosFavoraveisInvalidos},
		{"Votos favoraveis acima do total de aptos", 11, 10, false, ErrVotosFavoraveisInvalidos},
	}

	for _, tc := range testes {
		t.Run(tc.nome, func(t *testing.T) {
			aprovado, err := AprovadoMaioriaAbsoluta(tc.votosFavoraveis, tc.totalAptos)
			if !errors.Is(err, tc.erroEsperado) {
				t.Fatalf("esperava erro %v, obteve %v", tc.erroEsperado, err)
			}
			if aprovado != tc.esperado {
				t.Errorf("esperava %v, obteve %v", tc.esperado, aprovado)
			}
		})
	}
}
