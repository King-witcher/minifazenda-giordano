# Planejamento de Minha Roça, Minha Vida

Minha Roça, Minha Vida é um jogo de cultivo para navegador. O jogador escolhe o que plantar, prepara novos lotes e decide qual borda ampliar. As culturas têm cinco fases e uma janela de colheita. A feira recebe parte do que a fazenda produz e paga de novo por isso. O portal Terreiro reúne catálogo e conta. Cada pessoa começa com 12 canteiros em um terreno expansível, duas moedas e duas sementes liberadas, mirtilo e cenoura. A loja oferece 85 itens. A gasolina comprada na loja abastece o arador, o fertilizador, o cultivador e a colheitadeira.

| Documento | Decisão que ele orienta |
| --- | --- |
| [100 requisitos e 100 níveis](100-requisitos.md) | Quais funções preservar, como conferir a entrega e o que cada nível oferece |
| [Design do jogo e jornadas](design-do-jogo.md) | O que a pessoa faz na primeira visita, na primeira colheita e quando retorna |
| [Economia do cultivo](economia.md) | Quanto rende cada cultura, árvore e animal, como funcionam a feira, as visitas e as expansões e qual ritmo de jogo esses valores produzem |
| [Plano de produção](plano-de-producao.md) | Em que ordem construir e validar cada incremento, quais frentes podem trabalhar juntas e quando liberar uma versão |
| [Pesquisa sobre Mini Fazenda](../development/referencia-mini-fazenda/README.md) | Quais padrões de jogo aparecem nas fontes, quais têm confirmação parcial e como aproveitá-los |
| [Direção de arte](../art/README.md) | Como manter personagens, edifícios e controles legíveis na identidade visual do novo jogo |

## Escopo por marco

| Marco | Conteúdo | Evidência de conclusão |
| --- | --- | --- |
| Corte jogável local | Conta, caminhada, 12 lotes iniciais, expansão pela esquerda e direita inferiores, pá, adubo, 40 culturas, mecanização, loja, inventário, presentes de nível, dois saldos, XP, encomendas da feira, visitas cooperativas e sincronização entre abas | A conta prepara terreno, cultiva, colhe ou limpa e recupera os novos limites, objetos e lotes ao entrar novamente |
| Pagamentos integrados, ativação por ambiente | Checkout em BRL e crédito por webhook no PostgreSQL | O ensaio em sandbox deve confirmar o valor, o crédito único, a conciliação após reconexão e o cancelamento. [Guia de ativação](../architecture/pagamentos.md) |
| Piloto operável, planejado | Instalação com HTTPS, cópia e restauração do banco, observação de erros, recuperação de conta e teste de uso em aparelhos reais | Equipe consegue restaurar o piloto e explicar ou corrigir uma falha observada |
| Encomendas da feira, implementadas | Três pedidos por vez, com vagas extras abertas pelo moinho e pela cabana. O poço melhora o pagamento e a oficina faz a gasolina render mais | Uma pessoa entende o pedido, entrega os produtos e recebe cada recompensa uma vez |
| Evolução do catálogo, condicional | Outro jogo com entrada própria e progresso isolado | Ambos usam a mesma conta e cada jogo retoma seu próprio estado |

O corte jogável fixa as regras documentadas a seguir. Os marcos posteriores têm critérios de entrada e saída no plano de produção. O prazo de lançamento e o número pretendido de jogadores simultâneos continuam em aberto.
