# Economia do cultivo e da loja

Os preços e as recompensas são valores explícitos no [catálogo](../../shared/catalogs/items.json) e, para árvores e animais, nas [regras de produção](../../server/game/production/rules.go). Todos os jogadores veem os mesmos números. O teste [balance_test.go](../../server/game/balance_test.go) confere se eles seguem as curvas descritas aqui. Para mudar um preço, edite o valor e rode `go test ./game/...` em `server/`.

## Arar é grátis de propósito

A pá não custa nada e não tem limite. Quem ara o terreno inteiro, planta tudo e volta na hora certa enriquece depressa. Isso é uma decisão de projeto, como na Mini Fazenda, e não uma falha a corrigir. O que segura o ritmo é o tamanho do terreno, o preço da expansão e o trabalho de colher e replantar.

## Fazenda nova

A conta começa com zero XP, 40 moedas, cinco notas verdes, um presente sorteado, 12 canteiros e duas safras maduras, mirtilo e cenoura. As três árvores iniciais já têm frutos. Não há gasolina nem adubo no estoque. Na loja, mirtilo e cenoura abrem no nível 1.

**Exemplo para conferência.** Colher as duas safras e as três árvores, sem entregar encomendas nem contar o presente:

| Ação | Ouro | XP |
| --- | ---: | ---: |
| Saldo inicial | 40 | 0 |
| Colher o mirtilo | +20 | +1 |
| Colher a cenoura | +710 | +6 |
| Recolher maçã, manga e coco | +1.570 | +13 |
| Total | 2.340 | 20 |

O caderno passa a ter uma cesta de mirtilo, uma de cenoura, uma maçã, uma manga e um coco para a feira. Plantar 12 cenouras custa 1.020 moedas e rende 8.520 depois de 16 horas.

## Culturas

Cada safra madura paga o ouro por unidade vezes 10, ou vezes 13 com adubo, e o XP uma única vez. A colheita precoce, a partir de 80% do ciclo, paga metade do ouro e o mesmo XP. Depois de madura, a safra espera pelo maior prazo entre 12 horas e um ciclo completo. Limpar uma planta apodrecida não rende nada.

A tabela considera um canteiro sem adubo, replantio imediato e ciclo completo. O lucro já desconta a semente. Para as raras, cada nota conta como 1.500 moedas.

| Cultura | Nível | Ciclo | Semente | Ouro por unidade | Colheita | Lucro por dia | XP | XP por dia |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Mirtilo | 1 | 20 min | 5 | 2 | 20 | 1.080 | 1 | 72,0 |
| Cenoura | 1 | 16 h | 85 | 71 | 710 | 938 | 6 | 9,0 |
| Rabanete | 2 | 1 h | 5 | 6 | 60 | 1.320 | 1 | 24,0 |
| Feijão | 2 | 12 h | 60 | 51 | 510 | 900 | 5 | 10,0 |
| Milho | 2 | 32 h | 185 | 156 | 1.560 | 1.031 | 9 | 6,8 |
| Alface | 3 | 2 h | 15 | 12 | 120 | 1.260 | 1 | 12,0 |
| Trigo | 3 | 6 h | 45 | 36 | 360 | 1.260 | 2 | 8,0 |
| Espinafre | 3 | 8 h | 45 | 37 | 370 | 975 | 4 | 12,0 |
| Beterraba | 4 | 3 h | 20 | 18 | 180 | 1.280 | 1 | 8,0 |
| Amendoim | 4 | 20 h | 135 | 112 | 1.120 | 1.182 | 7 | 8,4 |
| Couve | 5 | 4 h | 25 | 21 | 210 | 1.110 | 2 | 12,0 |
| Quiabo | 6 | 6 h | 50 | 41 | 410 | 1.440 | 2 | 8,0 |
| Batata-doce | 7 | 24 h | 160 | 133 | 1.330 | 1.170 | 10 | 10,0 |
| Morango | 8 | 28 h | 165 | 139 | 1.390 | 1.050 | 13 | 11,1 |
| Mandioca | 8 | 40 h | 290 | 245 | 2.450 | 1.296 | 14 | 8,4 |
| Melancia | 9 | 36 h | 250 | 206 | 2.060 | 1.207 | 15 | 10,0 |
| Abacaxi | 9 | 48 h | 360 | 299 | 2.990 | 1.315 | 17 | 8,5 |
| Maracujá | 10 | 36 h | 290 | 194 | 1.940 | 1.100 | 18 | 12,0 |
| Arroz | 10 | 40 h | 360 | 243 | 2.430 | 1.242 | 17 | 10,2 |
| Melão | 11 | 24 h | 270 | 178 | 1.780 | 1.510 | 10 | 10,0 |
| Maxixe | 12 | 12 h | 115 | 77 | 770 | 1.310 | 7 | 14,0 |
| Girassol | 12 | 24 h | 250 | 165 | 1.650 | 1.400 | 12 | 12,0 |
| Abóbora | 13 | 18 h | 220 | 146 | 1.460 | 1.653 | 8 | 10,7 |
| Chuchu | 14 | 20 h | 195 | 130 | 1.300 | 1.326 | 12 | 14,4 |
| Framboesa | 14 | 48 h | 490 | 326 | 3.260 | 1.385 | 23 | 11,5 |
| Tulipa | 15 | 48 h | 560 | 376 | 3.760 | 1.600 | 20 | 10,0 |
| Uva | 16 | 12 h | 150 | 99 | 990 | 1.680 | 7 | 14,0 |
| Jiló | 16 | 16 h | 170 | 113 | 1.130 | 1.440 | 10 | 15,0 |
| Amora | 17 | 60 h | 730 | 487 | 4.870 | 1.656 | 26 | 10,4 |
| Semente Mutante | 18 | 72 h | 3 notas | 1.166 | 11.660 | 2.387 | 47 | 15,7 |
| Pimenta-malagueta | 19 | 30 h | 370 | 246 | 2.460 | 1.672 | 17 | 13,6 |
| Abóbora Gigante | 25 | 96 h | 1.700 | 942 | 9.420 | 1.930 | 48 | 12,0 |
| Inhame | 26 | 72 h | 1.050 | 584 | 5.840 | 1.597 | 48 | 16,0 |
| Copo de Leite | 28 | 72 h | 1.250 | 693 | 6.930 | 1.893 | 45 | 15,0 |
| Lichia | 30 | 72 h | 1.450 | 809 | 8.090 | 2.213 | 41 | 13,7 |
| Taioba | 32 | 48 h | 830 | 460 | 4.600 | 1.885 | 37 | 18,5 |
| Pitaya | 33 | 120 h | 30 notas por 15 | 1.894 | 18.940 | 3.188 | 101 | 20,2 |
| Kiwi | 35 | 84 h | 1.650 | 915 | 9.150 | 2.143 | 58 | 16,6 |
| Carambola | 40 | 168 h | 2.950 | 1.641 | 16.410 | 1.923 | 132 | 18,9 |
| Acerola | 45 | 144 h | 3.550 | 1.973 | 19.730 | 2.697 | 97 | 16,2 |

### Como os valores foram definidos

- **Ouro.** O lucro diário por canteiro parte de 900 moedas no nível 1 e cresce 5% desse valor a cada nível de desbloqueio.
- **XP.** O XP diário parte de 8 e cresce 4% desse valor a cada nível de desbloqueio.
- **Ciclo.** Os dois alvos são multiplicados por (24 h ÷ ciclo) elevado a 0,10, com limites de 0,8 e 1,5. Ciclos curtos rendem mais por dia porque pedem mais visitas.
- **Foco.** Cada cultura desloca até 12% para o ouro ou para o XP. O milho e o quiabo pagam mais ouro. O feijão, o maracujá e a taioba rendem mais XP.
- **Semente.** O custo fica entre 8% e 26% da colheita.
- **Raras.** Rendem 1,6 vez o ouro e 1,3 vez o XP da curva, além de devolver o valor das notas gastas.
- **Arredondamento.** O XP é inteiro e vale pelo menos 1. Por isso o mirtilo e o rabanete ficam acima da curva de XP para quem consegue replantar o dia todo.

Nenhuma cultura nasce ultrapassada. Ao abrir, ela rende mais ouro ou mais XP por dia que qualquer cultura anterior de ciclo igual ou maior. As raras ficam fora dessa comparação.

O plantio usa primeiro uma semente do estoque, mesmo que o nível de compra ainda não tenha chegado. Sem estoque, o servidor cobra uma semente avulsa. A pitaya só é vendida em pacotes de 15 e precisa ser comprada antes. A recompensa vale pela tabela em vigor na hora da colheita. O prazo é fixado ao plantar.

## Notas, adubo e gasolina

Uma nota verde vale 1.500 moedas nas contas internas. A referência serve para comparar preços e calcular a revenda. O jogador não pode trocar uma moeda pela outra.

O cadastro concede cinco notas e cada nível concede uma nota mais o número do nível alcançado. A feira paga cinco notas a cada dez entregas.

| Insumo | Nível | Preço | Rendimento |
| --- | ---: | --- | --- |
| Adubo | 4 | 3 notas | 9 doses, uma por canteiro |
| Gasolina | 11 | 1 nota ou 1.200 moedas | Tambor de 8 galões, ou 12 com a Oficina do remendo no terreno |

O adubo é aplicado no canteiro arado e vazio. Ele aumenta a colheita de 10 para 13 unidades, sem alterar o XP, o prazo nem a cesta da feira. Pela referência interna, cada dose custa 500 moedas e compensa em culturas que pagam mais de 167 por unidade. Remover um canteiro adubado devolve a dose. Colher ou limpar uma safra podre encerra o efeito.

Cada passada de máquina gasta um galão. A gasolina abre no mesmo nível da primeira máquina.

## Loja

O catálogo tem 85 ofertas. São 40 sementes, dez animais, oito árvores, oito construções, cinco decorações, dois insumos e doze máquinas. A última abre no nível 45. Quatro usam notas como moeda principal: pitaya, Semente Mutante, adubo e gasolina.

A revenda paga 25% do preço, ou 50% no caso das máquinas, sempre em ouro. Itens em nota usam a referência de 1.500 moedas e pacotes usam o preço por unidade. O adubo só pode ser revendido em sacos inteiros. As peças iniciais da fazenda não são vendáveis.

### Construções

| Construção | Nível | Preço | Função |
| --- | ---: | ---: | --- |
| Poço de cantaria | 3 | 2.500 | Soma 10% às moedas das próximas encomendas |
| Galinheiro | 3 | 7.500 | Abriga 9 galinhas em um quadrado |
| Moinho da colina | 14 | 30.000 | Abre uma vaga de encomenda |
| Celeiro do terreiro | 15 | 20.000 | Abriga 18 animais em dois quadrados |
| Cabana de taipa | 18 | 45.000 | Abre uma vaga de encomenda |
| Curral | 19 | 38.000 | Abriga 36 animais em 2×2 quadrados |
| Estábulo da baixada | 20 | 20.000 | Abriga 18 animais em dois quadrados |
| Oficina do remendo | 30 | 120.000 | Faz cada tambor de gasolina render 12 galões |

A função só vale com a construção no terreno. O poço, o moinho, a cabana e a oficina não acumulam efeito com uma segunda unidade.

Cada construção ou decoração comprada é uma peça separada. Um segundo celeiro oferece mais 18 vagas e várias cercas formam um cercado. As decorações custam moedas: caminho 25, cerca 40, feno 60, fogueira 800 e lagoa 8.000. A migração 24 desfaz as pilhas antigas. Uma unidade continua no terreno e as outras ficam no caderno, prontas para colocar.

### Máquinas

Preços em moedas. A área máxima é de 4, 9 ou 16 canteiros. Com menos de quatro alvos válidos, a passada é recusada sem gastar nada.

| Máquina | 2×2 | 3×3 | 4×4 |
| --- | ---: | ---: | ---: |
| Arador | nível 11 · 60.000 | nível 21 · 160.000 | nível 34 · 400.000 |
| Fertilizador | nível 14 · 80.000 | nível 25 · 240.000 | nível 37 · 600.000 |
| Cultivador | nível 16 · 150.000 | nível 27 · 480.000 | nível 40 · 1.400.000 |
| Colheitadeira | nível 17 · 150.000 | nível 29 · 480.000 | nível 43 · 1.400.000 |

O cultivador consome uma semente por alvo e o fertilizador, uma dose de adubo.

### Árvores

Quatro árvores ocupam um quadrado e rendem cerca de 55% de um canteiro do mesmo nível, sem replantio. Todas se pagam em cerca de nove dias.

| Árvore | Nível | Compra | Ciclo | Ouro por coleta | XP | Quatro árvores por dia | Dias para se pagar |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Macieira da serra | 5 | 1.350 | 2 dias | 300 | 3 | 600 | 9,0 |
| Bananeira do quintal | 7 | 1.450 | 2 dias | 320 | 3 | 640 | 9,1 |
| Mangueira | 8 | 1.500 | 3 dias | 500 | 4 | 667 | 9,0 |
| Coqueiro | 12 | 1.750 | 4 dias | 770 | 6 | 770 | 9,1 |
| Cerejeira do terreiro | 13 | 1.800 | 3 dias | 600 | 5 | 800 | 9,0 |
| Cajueiro | 18 | 2.100 | 5 dias | 1.150 | 9 | 920 | 9,1 |
| Cajazeira | 24 | 2.400 | 6 dias | 1.600 | 13 | 1.067 | 9,0 |
| Goiabeira | 28 | 2.600 | 4 dias | 1.160 | 9 | 1.160 | 9,0 |

### Animais

Cada animal se paga em cerca de dez dias, sem contar o abrigo. Um quadrado de abrigo comporta nove adultos. Fora dele cabem nove aves, quatro porcos ou carneiros e três bovinos ou equinos por quadrado. Os animais alojados acumulam até três ciclos.

| Animal | Nível | Compra | Ciclo | Ouro por coleta | XP | Ouro por dia | Dias para se pagar |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Galinha Caipira | 3 | 2.600 | 24 h | 260 | 1 | 260 | 10,0 |
| Galinha Leghorn Branca | 5 | 2.900 | 12 h | 145 | 1 | 290 | 10,0 |
| Porquinho da grota | 6 | 3.100 | 12 h | 155 | 1 | 310 | 10,0 |
| Vaca Girolando | 7 | 3.250 | 24 h | 325 | 2 | 325 | 10,0 |
| Vaca Nelore | 9 | 3.450 | 16 h | 230 | 1 | 345 | 10,0 |
| Carneiro de lã clara | 11 | 3.700 | 24 h | 370 | 2 | 370 | 10,0 |
| Vaca Holandesa | 12 | 3.900 | 12 h | 195 | 1 | 390 | 10,0 |
| Cavalo Mangalarga Marchador | 25 | 5.400 | 18 h | 400 | 3 | 533 | 10,1 |
| Égua Mangalarga Marchador | 26 | 5.700 | 16 h | 380 | 3 | 570 | 10,0 |

O Boi Nelore custa 3.000 moedas no nível 10, serve para reprodução e não tem coleta. Um ciclo já iniciado mantém a recompensa e o prazo. Os valores novos entram no ciclo seguinte.

**Criação.** Cada vaca com um boi, ou égua com um cavalo, tem seu próprio prazo de 7 a 14 dias. Galinhas, porcos e carneiros formam pares da mesma espécie. A cria nasce no inventário e cresce em 2 a 7 dias, inclusive fora do jogo. Ausências longas não acumulam várias ninhadas por par. O bezerro herda a raça da mãe, o potro vira cavalo e o pintinho herda a cor da primeira galinha do par. Filhotes não podem ser comprados nem vendidos.

## Expansão do terreno

Uma expansão é liberada a cada quatro níveis e acrescenta duas linhas ou duas colunas. O preço em moedas é **quadrados novos × 1.000 × (expansões já feitas + 1)**. Em notas, é uma para cada 1.500 moedas, arredondando para cima. A [regra](../../server/game/terrain/price.go) não altera terrenos já comprados.

A tabela alterna as duas direções. A quantidade de quadrados muda se o jogador crescer só para um lado.

| Expansão | Nível | Quadrados novos | Moedas | Notas |
| ---: | ---: | ---: | ---: | ---: |
| 1ª | 4 | 16 | 16.000 | 11 |
| 2ª | 8 | 20 | 40.000 | 27 |
| 3ª | 12 | 20 | 60.000 | 40 |
| 4ª | 16 | 24 | 96.000 | 64 |
| 5ª | 20 | 24 | 120.000 | 80 |
| 10ª | 40 | 36 | 360.000 | 240 |
| 15ª | 60 | 44 | 660.000 | 440 |
| 20ª | 80 | 56 | 1.120.000 | 747 |
| 25ª | 100 | 64 | 1.600.000 | 1.067 |

## Feira

A [feira](../../server/game/fair/order.go) dá um segundo uso ao que a fazenda produz. A safra já foi paga na colheita e a entrega paga o valor dela outra vez.

- **Cestas.** Cada canteiro colhido maduro põe uma cesta daquela cultura no caderno, com ou sem adubo. Vale a colheita à mão, com máquina ou feita por um amigo. A colheita precoce não separa cesta. Árvores e animais entram com os produtos recolhidos.
- **Vagas.** São três encomendas, mais uma com o moinho e outra com a cabana. A vaga aberta por uma construção espera quatro horas pelo primeiro freguês.
- **Pedido.** O primeiro produto é uma das oito culturas liberadas mais recentes, entre as vendidas por unidade em ouro. Em 40% dos pedidos há um segundo produto, que pode vir das árvores e dos animais que estão no terreno. O frete e as sementes raras nunca são pedidos.
- **Quantidade.** A base é 2 mais um a cada dez níveis. O pedido vai da base até o dobro dela. Culturas de 72 horas ou mais usam metade da base. Para árvores e animais, vai de uma unidade até o número de exemplares na fazenda, sem passar da base.
- **Pagamento.** O valor de dez unidades por cesta, ou de uma coleta por produto de árvore ou animal. O poço soma 10% às encomendas sorteadas depois que ele é colocado. As que já estavam na lista, inclusive a caminho, mantêm o preço.
- **XP.** 5% do custo do nível em que o jogador está quando a encomenda é sorteada, com mínimo de 8. São 8 XP até o nível 6, 37 no nível 20 e 151 no nível 50.
- **Espera.** O próximo freguês chega quatro horas depois de uma entrega ou duas horas depois de uma dispensa. Dispensar não tem outra penalidade.
- **Prêmio.** Cinco notas a cada dez entregas.

## Visitas

O dono recebe toda a produção, o ouro, o XP e a cesta da feira. O visitante recebe o mesmo XP da ação até um limite por dia, que vira à meia-noite de Brasília. O limite é metade do custo do nível do visitante, com mínimo de 40 XP. Ele é fixado na primeira ação do dia e não cresce se o visitante subir de nível. No dia do cadastro são 40 XP. Depois do limite ainda é possível ajudar, sem ganhar XP. [Regra](../../server/game/help.go)

## Níveis e presentes

A [curva de XP](progressao.md) não mudou no rebalanceamento e ninguém perde nível. O [calendário completo](100-requisitos.md#plano-de-100-níveis) termina no nível 100, com 367.559 XP.

Cada nível concede notas e um presente. As chances de comum, raro e épico começam em 68%, 26% e 6% e chegam a 10%, 40% e 50%. As quantidades acompanham o nível, em divisão inteira: as sementes são multiplicadas por 1 + nível ÷ 10 e os demais itens por 1 + nível ÷ 25.

| Faixa | Quantidade base | No nível 100 |
| --- | --- | --- |
| Comum | 4 espinafres, 3 amendoins, 1 arroz ou 2 morangos | 44, 33, 11 ou 22 |
| Raro | 4 abacaxis, 3 framboesas, 1 bananeira ou 1 porco | 44, 33, 5 ou 5 |
| Épico | 4 kiwis, 3 acerolas, 1 cavalo ou 1 égua | 44, 33, 5 ou 5 |

## Simulação de ritmo

Dia em que a fazenda chega aos níveis 10, 30, 45 e 100. A coluna "antes" usa a economia anterior, que não tinha feira.

| Canteiros em uso | Agora, 1 visita por dia | Agora, 2 visitas por dia | Antes, 2 visitas por dia |
| --- | --- | --- | --- |
| 12 | 11 / 74 / 145 / 545 | 9 / 54 / 102 / 334 | 4,5 / 36 / 92 / 736 |
| 30 | 5 / 38 / 75 / 366 | 5 / 30 / 63 / 250 | 2 / 15 / 37 / 295 |
| Todo o terreno | 3 / 12 / 23 / 47 | 3 / 11 / 16 / 46 | 1,5 / 4 / 6,5 / 21 |

Arando tudo no primeiro dia, a fazenda chega ao nível 4 nas primeiras 16 a 24 horas. Antes chegava ao 9.

A simulação descreve um jogador perfeito e serve como limite de velocidade, não como previsão. Ela supõe:

- visitas pontuais, às 20h ou às 8h e às 20h, com todos os canteiros colhidos e replantados;
- a cultura de melhor rendimento em cada visita, sem as sementes raras;
- duas encomendas entregues por visita, contando só o XP delas e sem conferir o estoque de cestas;
- nove quadrados ocupados pelas peças iniciais e expansões compradas assim que há saldo com folga;
- nenhum ganho com animais, adubo, máquinas ou visitas a amigos, nem com novas coletas das árvores.

A feira ajuda mais a fazenda pequena, porque o XP da entrega depende do nível e não da área plantada.

## Leitura pelas telas

A loja usa `GET /api/shop`. Os campos `level`, `price`, `currency`, `coinPrice`, `packSize` e `sellPrice` descrevem a oferta. `growSeconds`, `reward` e `xp` descrevem a produção. O campo `fair` traz os prazos e o prêmio da feira, e `rewards` traz o multiplicador dos presentes de cada nível. `GET /api/crops` atende a sementeira com os mesmos valores e o preço no campo `cost`. As encomendas abertas e o limite de ajuda do dia chegam no estado da fazenda, em `orders` e `help`.

## Pagamentos opcionais

Em uma instalação com pagamento habilitado, o jogador pode comprar **10 notas por R$ 2,49**, **25 por R$ 4,90**, **50 por R$ 8,90** ou **100 por R$ 15,90**. O crédito entra depois da confirmação do provedor pelo webhook. Uma conta com 8 notas que compre o pacote de 25 passa a 33, inclusive ao reabrir o jogo em outra sessão. [Operação dos pagamentos](../architecture/pagamentos.md)
