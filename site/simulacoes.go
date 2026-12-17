package site

import "fmt"

// As simulações não guardam nada no servidor: o estado vai e volta no
// formulário. Assim funcionam igual em um servidor ou em uma função na nuvem.

// Ocorrencia imita a regra da CidadeAtiva: aberta, em atendimento, concluída.
type Ocorrencia struct{ ID, Estado int }

const (
	aberta = iota
	emAtendimento
	concluida
)

type Log struct {
	Aviso bool
	Texto string
}

// aplicar devolve a ocorrência depois da ação e a linha do log. O false é
// para uma ação que não existe.
func (o Ocorrencia) aplicar(acao string) (Ocorrencia, Log, bool) {
	switch acao {
	case "atender":
		if o.Estado != aberta {
			return o, Log{true, "400: só atende se estiver ABERTA"}, true
		}
		o.Estado = emAtendimento
		return o, Log{false, fmt.Sprintf("ocorrência %d: EM_ATENDIMENTO", o.ID)}, true
	case "concluir":
		if o.Estado != emAtendimento {
			return o, Log{true, "400: só conclui se estiver EM_ATENDIMENTO"}, true
		}
		o.Estado = concluida
		return o, Log{false, fmt.Sprintf("ocorrência %d: CONCLUIDA", o.ID)}, true
	case "nova":
		o = Ocorrencia{ID: o.ID + 1}
		return o, Log{false, fmt.Sprintf("ocorrência %d criada: ABERTA", o.ID)}, true
	}
	return o, Log{}, false
}

type Etapa struct {
	Nome  string
	Atual bool
}

func (o Ocorrencia) Etapas() []Etapa {
	return []Etapa{
		{"Aberta", o.Estado == aberta},
		{"Atendendo", o.Estado == emAtendimento},
		{"Concluída", o.Estado == concluida},
	}
}

// Cluster imita os dois pods do projeto Kubernetes.
type Cluster struct {
	A, B int  // reinícios de cada pod
	Vez  int  // pod que cai no próximo clique: 0 é o A, 1 é o B
	Caiu bool // o pod da Vez está fora do ar
}

type Pod struct {
	Nome, Situacao string
	Fora           bool
}

func (c Cluster) Pods() []Pod {
	pods := []Pod{{Nome: "A", Situacao: noAr(c.A)}, {Nome: "B", Situacao: noAr(c.B)}}
	if c.Caiu {
		pods[c.Vez].Fora = true
		pods[c.Vez].Situacao = "Caiu, reiniciando"
	}
	return pods
}

func noAr(reinicios int) string {
	if reinicios == 1 {
		return "No ar, 1 reinício"
	}
	return fmt.Sprintf("No ar, %d reinícios", reinicios)
}

func (c Cluster) derrubar() (Cluster, string) {
	c.Caiu = true
	p := c.Pods()
	return c, fmt.Sprintf("Pod %s caiu. O Service manda tudo para o Pod %s.", p[c.Vez].Nome, p[1-c.Vez].Nome)
}

func (c Cluster) voltar() (Cluster, string) {
	nome := c.Pods()[c.Vez].Nome
	if c.Vez == 0 {
		c.A++
	} else {
		c.B++
	}
	c.Caiu = false
	c.Vez = 1 - c.Vez
	return c, fmt.Sprintf("Pod %s voltou sem ninguém mexer. O app não saiu do ar.", nome)
}
