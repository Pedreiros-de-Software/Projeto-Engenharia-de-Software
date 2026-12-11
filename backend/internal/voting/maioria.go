package voting

import "errors"

var (
	ErrVotosFavoraveisInvalidos  = errors.New("numero de votos favoraveis invalido")
	ErrVotosContraInvalidos      = errors.New("numero de votos contrarios invalido")
	ErrTotalAptosMaioriaInvalido = errors.New("total de eleitores aptos deve ser maior que zero")
)

// AprovadoMaioriaSimples retorna true quando os votos favoraveis superam os votos contrarios.
func AprovadoMaioriaSimples(votosFavoraveis, votosContra int) (bool, error) {
	if votosFavoraveis < 0 {
		return false, ErrVotosFavoraveisInvalidos
	}
	if votosContra < 0 {
		return false, ErrVotosContraInvalidos
	}
	return votosFavoraveis > votosContra, nil
}

// AprovadoMaioriaAbsoluta retorna true quando os votos favoraveis superam metade do total de aptos.
func AprovadoMaioriaAbsoluta(votosFavoraveis, totalAptos int) (bool, error) {
	if totalAptos <= 0 {
		return false, ErrTotalAptosMaioriaInvalido
	}
	if votosFavoraveis < 0 || votosFavoraveis > totalAptos {
		return false, ErrVotosFavoraveisInvalidos
	}
	return votosFavoraveis*2 > totalAptos, nil
}
