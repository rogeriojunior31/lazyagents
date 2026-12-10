# Skills
<!-- source: d39104d846da -->

Uma skill é uma pasta com um `SKILL.md`: instruções que um agente carrega quando a tarefa corresponde à descrição. Cada agente lê skills do próprio diretório, por isso a mesma skill costuma acabar copiada em vários lugares. O lazyagents mantém uma única cópia numa biblioteca central e a disponibiliza aos agentes por links simbólicos. Você instala e atualiza uma vez e escolhe em quais agentes ativar. A aba Skills mostra uma matriz de skill × agente; as mesmas operações estão disponíveis na CLI.

![A matriz Skills: ativação por agente, leitura do documento, filtro e revisão dos destinos em lote](../../assets/demos/skills.gif)

[Abrir vídeo na resolução original](../../assets/demos/skills.mp4).

<a id="concepts"></a>

## Conceitos

**Biblioteca.** Pasta das skills gerenciadas pelo lazyagents: `~/.local/share/lazyagents/skills/` por padrão, ou `libraryDir` em `config.yaml` ([Configuração](#configuration)). Cada skill ocupa uma subpasta com seu nome.

**Ativação cria um link de diretório.** Ativar liga `<diretório de skills do agente>/<skill> → <biblioteca>/<skill>` usando uma junction no Windows ou um link simbólico nas outras plataformas. Desativar remove o link. Como o agente lê a pasta da biblioteca, editar ou atualizar uma skill vale para todos os agentes ao mesmo tempo. Os diretórios lidos por cada agente estão na [referência dos agentes](../reference/agents.md#skills).

**Skills locais.** Uma pasta real no diretório de um agente, ou um link criado por outra ferramenta, é uma skill *local*. O lazyagents a mostra, mas nunca a apaga nem desativa. Para gerenciá-la, *incorpore-a* à biblioteca ([Incorporar skills locais](#adopt-local-skills)).

**Diretórios compartilhados.** Codex, Gemini CLI, OpenCode, Pi e Crush leem `~/.agents/skills`. Ao ativar uma skill para um só agente, o lazyagents cria o link no diretório próprio dele (`~/.codex/skills`, `~/.gemini/skills`…). Somente quando todos os agentes instalados que leem o diretório compartilhado têm a skill ativada é criado um único link ali. Desativar para um deles move os links de volta aos diretórios próprios dos demais. A exceção é `~/.claude/skills`, diretório do Claude Code também lido por OpenCode e Crush: uma skill ativada no Claude Code também aparece neles.

**Marcadores da matriz.** Cada célula indica o estado da skill em um agente:

| Marcador | Significado |
|---|---|
| `●` | ativada pelo lazyagents, com link no diretório próprio deste agente |
| `◆` | visível pelo diretório de outro agente, como OpenCode lendo `~/.claude/skills`; não pode ser alternada apenas neste agente |
| `▪` | local: conteúdo real não gerenciado pelo lazyagents |
| `○` | não visível para este agente |

**Perfis.** Um perfil salva um estado nomeado da matriz: quais skills da biblioteca estão ativadas em quais agentes. Aplicá-lo restaura esse estado, por exemplo para alternar entre conjuntos de trabalho e pessoais.

**Backups.** Antes de remover, substituir, restaurar sobre, incorporar ou migrar uma pasta de skill, o lazyagents salva um `.tar.gz` em `~/.local/share/lazyagents/backups/`. São mantidos os 20 backups mais recentes de cada skill.

<a id="in-the-tui"></a>

## Na TUI

A matriz tem uma linha por skill e uma coluna por agente instalado com diretório de skills. `←/→` escolhe a coluna. O detalhe da skill selecionada (descrição, origem, estado por agente e avisos de validação) aparece ao lado ou abaixo da tabela. A lista completa de teclas está na [referência de teclas](../reference/keys.md#skills-tab); `?` a mostra na TUI.

<a id="browse-and-read"></a>

### Navegar e ler

Numa instalação vazia, a matriz mostra **Get started** com as próximas ações. Pressione `i` ou escolha `skills install` em `:` para importar do GitHub, de pasta local ou ZIP. Revise as skills descobertas, escolha destinos de agentes para ativar as novas cópias, depois revise e confirme a importação. Somente biblioteca é uma escolha válida; depois selecione a skill da biblioteca, escolha a coluna do agente com esquerda/direita e pressione espaço para ativar. Sem agente compatível detectado, instale sua CLI e use `agents refresh` antes de escolher o destino.

Use `R` ou `skills sources` para cadastrar repositórios reutilizáveis, ou `S`/`skills search` para buscar no GitHub sob demanda. Abrir essas entradas não busca conteúdo. Uma skill local encontrada num agente já está visível nele; `o` faz backup, incorpora à biblioteca e substitui a pasta local por um link gerenciado. Não é necessário ativá-la novamente no agente original. Selecione outras colunas para ativar a cópia da biblioteca em outros agentes. Preferências de apresentação ficam em [settings](../configuration.md#edit-preferences-from-the-tui), independentemente da instalação.

Percorra o inventário e digite `/` para buscar nome, descrição, pasta/caminho e origem registrada, incluindo repositório e subpasta de origem. A busca é aproximada e não distingue maiúsculas/minúsculas; por exemplo, procure uma finalidade como `database` ou um repositório como `everything-claude-code`. `enter` mantém a consulta, inclusive sem resultados; `esc` limpa o texto e preserva os filtros de estado. `enter` abre o `SKILL.md` renderizado como Markdown; no leitor, `e` abre o arquivo no editor e `esc` volta. `r` verifica novamente a biblioteca e os diretórios dos agentes. O contador da aba cobre todo o inventário; a matriz também conta as linhas locais visíveis fora da biblioteca.

<a id="combine-text-and-state-filters"></a>

### Combinar texto e filtros de estado

Pressione `f` para escolher um conjunto pequeno e fixo de filtros. `↑/↓` seleciona o campo e `←/→` ou `space` alterna o valor. Localização inclui todo o inventário, só biblioteca ou só skills locais. Agente inclui qualquer estado de ativação, ativada em algum agente, em nenhum ou em um agente instalado específico; visibilidade local e compartilhada também conta como ativada. Metadados podem incluir tudo ou apenas frontmatter inválido/problemas de validação. Atualizações podem incluir tudo, disponíveis, editadas localmente, em dia ou não verificadas/desconhecidas.

`enter` aplica esses filtros junto com o texto; `esc` cancela o rascunho. `r` no painel redefine os filtros de estado do rascunho, preservando o texto. `F` na matriz limpa texto e filtros de estado. O cabeçalho mostra a contagem visível/total e os filtros de estado ativos. A seleção acompanha a mesma pasta se ela continuar visível, inclusive quando nomes de exibição se repetem; caso contrário, vai para uma linha visível válida. Um resultado vazio não tem seleção acionável. Os detalhes sempre acompanham essa linha.

Os filtros usam apenas a varredura e a validação já carregadas: digitar ou alterar filtros não lê arquivos, clona repositórios nem faz requisições de rede. `r` na matriz atualiza metadados/ativação preservando os filtros. Filtros de atualização usam a última verificação explícita com `U`, que pode estar desatualizada; não verificada/desconhecida também inclui skills sem uma verificação Git utilizável. Atualizar uma skill invalida os estados de atualização armazenados; use `U` novamente quando necessário. Um filtro de atualizações vazio não comprova que o inventário está em dia.

Filtros alteram as linhas visíveis e descartam marcas ocultas. Use o [fluxo de linhas marcadas](#act-on-selected-rows) para ações em lote com filtros. `space`, `a`, `x`, `u` e `d` continuam atuando na skill visível selecionada. `A` (incorporar todas), `U` (verificar/atualizar todas de origem Git) e operações de perfis mantêm o escopo de todo o inventário, conforme suas confirmações existentes. Veja [perfis](#profiles) antes de salvar ou aplicar uma matriz.

<a id="act-on-selected-rows"></a>

### Ações nas linhas marcadas

Use `m` ou clique na caixa de uma linha para marcar sua pasta. `v` substitui a seleção por todas as linhas que correspondem ao texto e aos filtros de estado atuais, inclusive fora da tela; `V` limpa as marcas. O cabeçalho distingue contagens de marcadas, visíveis e totais. Alterar filtros ou recarregar desmarca automaticamente linhas ocultas ou removidas; limpar filtros não recupera essas marcas. Para selecionar todo o inventário, limpe os filtros com `F` e use `v`.

Pressione `c` para abrir **Selected skill actions**. Escolha ativar, desativar, atualizar ou remover. Na ativação, o destino inicial é a coluna de agente atual: alterne agentes individuais no painel, selecione todos com `a` ou nenhum com `x`. É necessário pelo menos um destino. `enter` abre uma confirmação listando todas as pastas canônicas, as contagens de marcadas/visíveis/totais e os agentes de destino. As pastas e os caminhos dos agentes revisados ficam fixos; uma varredura posterior não acrescenta linhas nem destinos. Cancelar volta ao rascunho sem gravar. Os atalhos de linha única continuam atuando em uma só linha mesmo com outras marcadas.

Ativar/desativar aplica apenas aos pares skill/agente listados, preservando os demais estados de ativação onde os leitores nativos permitem. Links compartilhados podem ser movidos para manter a visibilidade; um agente que também lê a pasta própria de outro ainda pode enxergar suas skills, como explicado em [diretórios compartilhados](#concepts). Pastas locais e links externos continuam protegidos.

Atualizar e remover atuam nas **cópias da biblioteca** selecionadas, afetando todos os agentes que leem essas cópias, em vez de um subconjunto de agentes. A confirmação explicita esse alcance. Atualizações buscam as origens Git registradas, mostram diferenças e confirmam a substituição exata em staging; edições locais, hashes de instalação ausentes, skills sem Git e links externos na biblioteca são ignorados. Uma origem registrada que mudou exige nova revisão. A remoção arquiva cada cópia antes de apagá-la e limpar seus links gerenciados; uma falha na limpeza dos links mantém a cópia na biblioteca para nova tentativa. Nenhuma dessas operações apaga cópias locais/externas dos agentes. O [relatório em lote](#bulk-results) persistente identifica cada par skill/agente, ou operação skill/biblioteca, e repete apenas as entradas com falha quando oferecido. Atualizações exigem nova revisão do diff antes de outra tentativa.

<a id="enable-and-disable"></a>

### Ativar e desativar

- `space` alterna a skill selecionada no agente sob o cursor (`←/→` escolhe a coluna).
- `a` ativa em todos os agentes instalados com diretório de skills; `x` desativa onde o lazyagents a gerencia.

Uma célula `▪` ou `◆` não pode ser alternada pela coluna: o aviso explica o motivo. Incorpore uma skill local com `o`, ou use `x` se ela chega ao agente pelo diretório de outro. Só skills da biblioteca podem ser ativadas.

<a id="install-from-github-a-folder-or-a-zip"></a>

### Instalar do GitHub, de uma pasta ou de um ZIP

Pressione `i` e informe a origem:

- `owner/repo` ou uma URL Git (`https://…`, `git@…`, `….git`): clonada com `git clone --depth 1` numa pasta temporária; exige `git` no `PATH`.
- Caminho de um arquivo `.zip`.
- Pasta local (`~` é expandido).

O lazyagents procura pastas com `SKILL.md` em qualquer profundidade. Se a raiz tiver um, ela própria é a skill. `.git`, `node_modules` e `vendor` são ignorados. Para nomes repetidos, vence a pasta fora de diretórios ocultos e mais próxima da raiz. O seletor mostra os itens encontrados mesmo quando há uma única skill. Skills começam marcadas e hooks desmarcados: `space` alterna um item, enquanto `a` alterna apenas skills e preserva a escolha individual de cada hook. `enter` avança para destinos; `esc` cancela e limpa o clone ou ZIP temporário.

A etapa de destinos oferece **Library only** (somente biblioteca) ou agentes instalados explícitos. Use `space` para alternar um destino, `a` para todos/nenhum e `0` para somente biblioteca. `tab` alterna entre itens e destinos; `esc` nos destinos volta aos itens. `enter` revisa as skills/hooks exatas e os nomes dos agentes, e pede confirmação com No selecionado por padrão. Cancelar a confirmação volta aos destinos sem gravar arquivos nem preferências. As etapas ocupadas de descoberta/instalação bloqueiam envios duplicados.

A primeira instalação usa somente biblioteca por padrão. Uma instalação de skills confirmada lembra os IDs explícitos em `skills.installTargets` no `config.yaml`; instalações seguintes pré-selecionam apenas os que continuam instalados e compatíveis. IDs salvos indisponíveis geram avisos na origem e não expandem a escolha para outros agentes. Escolher somente biblioteca salva explicitamente uma lista vazia. Importações só de hooks preservam a preferência de skills. Essa preferência não se aplica à CLI nem a ações em lote.

A instalação copia as skills escolhidas para a biblioteca e registra a origem em `.origin.json`, depois ativa apenas as recém-instaladas nos destinos revisados pela operação existente de distribuição de links. Somente biblioteca não cria links de ativação; agentes que leem a pasta da biblioteca diretamente continuam vendo seu conteúdo. Leitores nativos têm as mesmas [restrições de diretórios compartilhados](#concepts) da matriz. Um nome já presente na biblioteca falha sem sobrescrever nem ativar essa cópia existente; os demais itens selecionados continuam.

O relatório persistente separa resultados de `install`, `import hook` e ativação skill/agente. Uma falha de ativação mantém os arquivos instalados; `r` confirma repetir apenas pares de ativação ou gravações de preferência com falha, sem baixar/copiar a origem nem importar hooks novamente. Falhas de cópia/importação continuam visíveis e exigem corrigir a origem/colisão e iniciar outra instalação. Falhas ao salvar preferências não desfazem a instalação nem a ativação, e configurações malformadas são preservadas. Dispense o relatório para ajustar a ativação na matriz.

**Marketplaces.** Se a origem tiver um manifesto de marketplace do Claude Code (`.claude-plugin/marketplace.json`) declarando skills, o lazyagents usa o manifesto em vez da varredura. O seletor prefixa cada skill com o nome do plugin. Plugins vindos de outro repositório ou pacote não são buscados; aparecem como notas.

**Hooks na mesma origem.** Se houver `hooks/hooks.json` no formato de plugin do Claude Code, os hooks aparecem no mesmo seletor, desmarcados: um hook executa comandos de terceiros a cada evento do agente. Marque cada hook individualmente. Hooks selecionados são apenas importados para a biblioteca de hooks; os destinos de skills nunca os ativam nos agentes. Veja o [guia de hooks](hooks.md).

<a id="saved-source-repositories"></a>

### Repositórios de origem salvos

Pressione `R` ou escolha `skills sources` na paleta para gerenciar a lista de repositórios. ECC é uma origem opcional; nenhuma é cadastrada, verificada ou baixada automaticamente. Adicione nome único, URL Git (ou `owner/repo`), branch/tag opcional e subpasta opcional. Salvar o cadastro faz validação local, inclusive da sintaxe da ref pelo Git, sem buscar o repositório. Editar muda as próximas varreduras; o nome permanece fixo. Remover um cadastro após confirmação mantém todas as skills instaladas e seus links.

`enter` verifica apenas o repositório escolhido, clonando-o uma vez na branch/tag solicitada e resolvendo seu commit. Ref vazia acompanha a branch padrão remota. Branches e tags são aceitas; expressões arbitrárias de commit não. A existência da ref e o commit observado são conferidos pelo Git, sem verificação de assinatura nem fixação imutável: uma branch ou tag movida na origem pode mudar em outra varredura/atualização explícita. Subpastas usam barras normais e precisam permanecer dentro do repositório, inclusive após resolver links simbólicos. A varredura reaproveita a descoberta de marketplace ou de `SKILL.md` aninhados nesse escopo; repositórios externos declarados no marketplace continuam sem ser buscados.

A lista guarda a última tentativa, commit/contagem ou erro de cada cadastro **somente na sessão atual**. Recarregar a lista lê a configuração sem buscar repositórios. Role os detalhes para ler URLs/erros longos. Uma varredura bem-sucedida abre o mesmo fluxo de itens/destinos/revisão da instalação direta; cancelar limpa o clone e volta às origens. Skills com o mesmo nome permanecem em linhas separadas com caminhos de origem e marca `!`. Selecione um caminho por nome de destino antes de continuar; seleções em colisão são bloqueadas, e o serviço também recusa instalar um vencedor arbitrário. Nomes já existentes na biblioteca nunca são sobrescritos nem ativados por uma colisão.

Skills instaladas guardam sua própria URL, branch/tag, commit observado e caminho exato relativo ao repositório em `.origin.json`. Editar/remover uma origem salva nunca altera esses campos. Atualizações e verificações usam a URL/ref instalada, não o cadastro atual; verificações agrupam por URL e ref. Atualizações de origens cadastradas recusam caminhos registrados ausentes, em vez de substituir por outra pasta de mesmo nome. Arquivos de origem antigos continuam legíveis com o comportamento de descoberta existente. Os detalhes mostram ref, commit e caminho; `list --json` adiciona campos opcionais `ref` e `revision`. A lista fica em [`skills.sources`](../configuration.md#skills), separada das preferências de destinos de instalação.

<a id="search-github"></a>

### Buscar no GitHub

`S` busca arquivos `SKILL.md` com seu termo no código do GitHub e lista os repositórios com descrições. `enter` inicia a instalação do repositório escolhido. A busca usa `gh api`, portanto exige a [CLI do GitHub](https://cli.github.com/) instalada e autenticada. Ela só ocorre quando você solicita.

<a id="create-and-edit"></a>

### Criar e editar

`n` pede um nome em kebab-case (letras minúsculas, dígitos e hífens, até 64 caracteres) e cria `<biblioteca>/<nome>/SKILL.md` a partir de um modelo com `name` e `description` preenchidos. `e` abre o arquivo da skill selecionada em `$EDITOR` (`vi` se não definido), suspendendo a TUI até o editor sair.

<a id="adopt-local-skills"></a>

### Incorporar skills locais

`o` incorpora a skill local selecionada: copia a pasta à biblioteca, faz backup da original e a substitui por um link simbólico para a cópia. O agente continua vendo a skill; outros agentes passam a poder ativá-la. `A` incorpora todas após uma confirmação que as lista.

Não é possível incorporar um link criado por outra ferramenta: gerencie-o com a ferramenta que o criou. Nomes já presentes na biblioteca também são recusados.

<a id="update-from-source"></a>

### Atualizar a partir da origem

Skills instaladas de origens Git podem ser atualizadas. Skills de ZIP, pasta ou criadas manualmente não podem.

- `u` busca a URL/ref registrada da skill selecionada e abre **Review skill updates**. Permite substituir explicitamente edições locais ou conteúdo sem hash-base após o diff e a confirmação final.
- `U` verifica todas as skills Git do inventário, compartilhando um clone por URL/ref. Atualizar linhas marcadas (`c`) abre a mesma revisão apenas para as pastas selecionadas. Atualizações em lote ignoram edições locais, bases ausentes e verificações com erro.

A revisão separa edições locais e mudanças da origem pelo hash salvo na instalação; sem ele, informa que a base é desconhecida. `←/→` troca o item e `↑/↓` ou `pgup/pgdn` rola identidade da origem, arquivos alterados e diff do conteúdo local para a origem. A prévia lista até 200 arquivos alterados e cerca de 24 KiB de diff; textos acima de 8 KiB, arquivos binários/UTF-8 inválido, linhas e diffs longos têm omissão ou truncamento indicados. Arquivos ocultos ficam fora da comparação e da substituição pela origem. A validação por hash ainda cobre todos os arquivos regulares visíveis e distingue os limites entre arquivos binários. Bases de instalações antigas continuam legíveis; uma instalação/atualização bem-sucedida registra a impressão de conteúdo atual.

`enter` revisa o escopo elegível; a confirmação final começa em Não. A aplicação usa a revisão exata em staging, sem novo download. Antes de cada substituição, lazyagents verifica novamente conteúdo local, origem registrada e staging, salva um backup e prepara arquivos e metadados de origem antes de trocar a pasta da biblioteca. Mudanças locais/de origem posteriores à revisão são recusadas, inclusive na substituição explícita individual. Os links dos agentes continuam apontando para o mesmo caminho.

Clone, extração, descoberta, verificação e aplicação de atualizações mostram progresso por origem/item e aceitam `esc` para cancelar. Aguarde a limpeza antes de iniciar outra ação. Cancelar antes da substituição mantém aquela skill intacta; uma troca atômica já iniciada termina, e itens concluídos anteriormente mantêm seus backups. O relatório persistente lista atualizações aplicadas, ignoradas e com falha. Substituições canceladas/com falha exigem nova revisão por `u`/`U` ou linhas marcadas, evitando repetir uma escrita com diff antigo. Fechar revisão/seletor ou encerrar normalmente limpa clones/arquivos temporários; processos Git/busca cancelados e seus filhos são encerrados. Instalação/ativação já confirmada mantém seu fluxo de resultado/repetição existente.

<a id="profiles"></a>

### Perfis

`p` abre a lista de perfis:

- `s` salva a matriz atual. Apenas ativações controladas pelo lazyagents são registradas; skills locais e visíveis por diretórios de outros agentes ficam de fora.
- `enter` mostra as mudanças da aplicação (`+` ativar, `−` desativar, por skill e agente) e pede confirmação.
- `d` apaga o perfil após confirmação. As skills permanecem como estão.

Aplicar ativa as skills listadas nos agentes indicados e desativa as outras skills da biblioteca onde o lazyagents as ativou. Skills locais nunca são tocadas. Um perfil que cita uma skill ausente da biblioteca é recusado. A confirmação identifica as pastas canônicas, inclusive para skills com o mesmo nome de exibição. Se perfil, inventário ou destinos mudarem após a prévia, a aplicação é recusada; faça outra prévia. A entrada fica bloqueada durante a aplicação.

Os perfis ficam em `~/.local/share/lazyagents/profiles.json`.

<a id="backups-and-restore"></a>

### Backups e restauração

`B` ou `: skills backups` abre todos os backups de skills, dos mais novos aos mais antigos, incluindo skills removidas da biblioteca. `b` abre os backups da skill selecionada; sem seleção, também abre todos. Isso funciona após remover a última skill e reabrir uma biblioteca vazia.

Cada item mostra o nome original da pasta e a data local. Pressione `/` para filtrar por nome ou data (`YYYY-MM-DD`); todos os termos da busca devem corresponder, sem diferenciar maiúsculas e minúsculas. `enter` aplica o filtro; outro `enter` pede confirmação para restaurar o arquivo selecionado. `esc` durante a edição limpa o filtro; fora dela, volta a Skills. Cancelar uma restauração mantém a lista filtrada aberta.

A pasta atual, se existir, recebe backup antes da substituição, permitindo desfazer a restauração. O backup é extraído e verificado numa pasta temporária antes da troca; um backup corrompido mantém a skill intacta. Restaurar recupera apenas arquivos da biblioteca: links existentes nos agentes continuam funcionando, mas links removidos ao excluir uma skill não são recriados. Ative a skill restaurada explicitamente nos agentes desejados.

O CLI oferece o mesmo inventário em [`backups`](../reference/cli.md#backups), incluindo saída JSON, e restaura pelo nome exato de arquivo ou caminho listado em [`restore`](../reference/cli.md#restore).

<a id="skillmd-lint"></a>

### Validação de SKILL.md

Cada skill é validada contra o formato [Agent Skills](https://agentskills.io). Problemas aparecem nos detalhes e em `lazyagents doctor`:

- `name` deve existir, estar em kebab-case e coincidir com o nome da pasta;
- `description` deve ser não vazia e ter até 1024 caracteres;
- deve haver instruções depois do front matter.

Um front matter que não pode ser interpretado torna o `SKILL.md` inválido.

<a id="from-the-cli"></a>

## Pela CLI

A CLI cobre as operações diárias. Cada comando é descrito na [referência da CLI](../reference/cli.md#list); `lazyagents help <comando>` imprime a ajuda correspondente.

```sh
lazyagents install anthropics/skills             # instalar todas as skills do repositório
lazyagents install ./my-skills.zip --hooks       # instalar também os hooks incluídos
lazyagents install anthropics/skills pdf docx    # apenas estas skills
lazyagents install DietrichGebert/ponytail --all # instalar e ativar em todos os agentes
lazyagents list                                  # skills, número de agentes, biblioteca ou local
lazyagents enable pdf --agent claude-code        # ativar em um agente
lazyagents disable pdf --agent codex
lazyagents enable pdf                            # todos os agentes instalados, como a na TUI
lazyagents adopt my-notes --agent claude-code    # incorporar uma skill local
lazyagents remove pdf                            # remover da biblioteca, com backup
lazyagents skills backups --query pdf            # encontrar backups mesmo após remover
lazyagents skills backups --json
lazyagents skills restore pdf.20261017T120000.tar.gz  # usar o nome exato listado em backups
lazyagents list --json | jq '.[] | select(.valid | not) | .dir'
```

`lazyagents skills <comando>` mantém os aliases de biblioteca acima. Varreduras de origens, atualizações e perfis também têm comandos próprios em `skills`; veja [`help skills`](../reference/cli.md#skills) ou `lazyagents skills help sources|updates|profiles` para a sintaxe completa. Busca no registro do GitHub e criação de skills continuam na TUI.

<a id="scripted-maintenance"></a>

### Manutenção por scripts

`skills sources list --json` lê cadastros de repositório sem buscar conteúdo nem detectar agentes. `skills sources scan <nome> --json` verifica apenas a URL/ref/subpasta salva e retorna commit, caminhos relativos das entradas, tipos, validade/colisões e notas. Não instala nada nem altera configuração/estado de varredura da sessão. O seletor da TUI instala origens cadastradas com proveniência de caminho exato; `install` mantém o fluxo avulso de URL/pasta/arquivo.

`skills updates check [diretório...] --json` revisa nomes canônicos de pastas da biblioteca; sem seleção, verifica todas as skills Git. Reaproveita o diff limitado da TUI, as evidências da base e as regras de origem/ref/caminho exato. Os estados são `up_to_date`, `available`, `locally_edited`, `skipped` e `unknown`. O objeto contém `items` (sempre uma lista), `review` para a seleção inteira e um identificador por item verificado. Cada item inclui origem, revisão verificada, hashes visíveis local/remoto, `exact_path`, `baseline_known`, `local_changed`/`upstream_changed` anuláveis, `files`, `diff` limitado e `error` opcional. Sem base utilizável, os indicadores de mudança são nulos. Verificações com falha retornam código 1 e não fornecem identificador utilizável para esse escopo; itens saudáveis ainda podem ser selecionados individualmente.

`skills updates apply <diretório...> --review <identificador> --json` exige seleção explícita e exata. Use o identificador global para exatamente aquelas pastas ou o identificador de um item para atualizar só sua pasta. A aplicação prepara novamente a origem e compara a revisão antes de substituir: mudança de seleção, conteúdo local, origem registrada, localização da biblioteca ou commit remoto exige nova verificação. O lote ignora edições locais/bases ausentes; `--replace-local` permite substituir explicitamente uma pasta com diff revisado e backup. Não ignora revisão antiga. Pastas desconhecidas/repetidas, aliases de exibição e opções fora do escopo não causam gravações.

```sh
lazyagents skills updates check --json > /tmp/skill-updates.json
review=$(jq -r '.items[] | select(.dir == "pdf") | .review' /tmp/skill-updates.json)
lazyagents skills updates apply pdf --review "$review" --json
lazyagents skills profiles save work
lazyagents skills profiles preview work --json > /tmp/skill-profile.json
review=$(jq -r '.review' /tmp/skill-profile.json)
lazyagents skills profiles apply work --review "$review" --json
```

`skills profiles list`, `show <nome>`, `save <nome>`, `preview <nome>`, `apply <nome> --review <identificador>` e `remove <nome>` compartilham os serviços de perfis da TUI. Salvar registra a matriz gerenciada atual e pode sobrescrever o nome salvo. Show retorna a especificação; preview retorna nome, especificação, IDs dos destinos instalados compatíveis com skills, mudanças com pasta canônica/nome de exibição e identificador de revisão. Aplicar usa o mesmo escopo de **matriz completa** da TUI, inclusive desativando links gerenciados omitidos do perfil; cópias locais/externas e restrições de leitores compartilhados continuam preservadas. IDs indisponíveis aparecem na especificação salva e não são ativados. Mudanças no perfil/inventário/destinos após a prévia são recusadas. Listas legadas continuam legíveis; metadados JSON alheios sobrevivem ao salvar/remover. Remover um perfil ausente é idempotente e nunca altera links.

Todos os comandos aceitam `--json`. Listas de origens/perfis são listas, inclusive `[]` quando vazias; show retorna `{name, spec}`; salvar/remover retorna `{name, action}`. Resultados de aplicação contêm `targets` com `id`, `outcome` (`succeeded`, `failed`, `skipped`), `detail`, `state` e `error` opcional da operação. Código 0 indica ausência de destinos com falha; código 1 cobre argumentos inválidos, falhas de verificação, revisões antigas, cancelamento/escritas parciais e erros de E/S. Falhas de pré-validação podem deixar stdout vazio; diagnósticos vão para stderr. Scripts precisam verificar o código de saída antes de consumir a saída. A estabilidade do JSON não transforma revisão em credencial ou declaração de confiança: o identificador vincula conteúdo/escopo, não permissão.

Interromper varreduras/verificações/aplicação de atualizações encerra o Git e seus filhos e limpa o staging. Substituições concluídas mantêm backups; itens posteriores ficam intactos e outra tentativa exige nova verificação. Nenhum comando de manutenção da CLI altera `skills.installTargets` ou cadastros de origens. Salvar/remover perfil grava apenas `profiles.json`; aplicar ajusta a ativação pelo serviço existente de distribuição de links.

<a id="configuration"></a>

## Configuração

```yaml
# ~/.config/lazyagents/config.yaml
libraryDir: ~/.agents/skills
```

`libraryDir` altera a localização da biblioteca. Defini-lo manualmente só muda onde o lazyagents procura; as skills existentes e os links continuam no lugar antigo. Para movê-los também, use [`lazyagents migrate-library <dir>`](../reference/cli.md#migrate-library): faz backup e copia cada skill, redireciona os links, salva `libraryDir` e só então remove as cópias antigas. O comando recusa nomes já existentes no destino (incluindo links) ou diretórios contidos um no outro. Resolva o conflito e execute novamente.

Usar `~/.agents/skills` como biblioteca torna todas as skills visíveis para Codex, Gemini CLI, OpenCode, Pi e Crush sem links, pois eles leem essa pasta. Em troca, perde-se a ativação por agente. Outras opções estão no [guia de configuração](../configuration.md).

<a id="files"></a>

## Arquivos

| Caminho | Quando é escrito |
|---|---|
| `~/.local/share/lazyagents/skills/<name>/` | instalação, criação, incorporação, atualização, restauração e remoção |
| `~/.local/share/lazyagents/skills/<name>/.origin.json` | instalação e atualização: tipo de origem, URL ou caminho, subpasta e hash |
| diretório de skills de cada agente | ativação e desativação (só links), incorporação (original vira link) e remoção (links à biblioteca) |
| `~/.local/share/lazyagents/backups/<name>.<timestamp>.tar.gz` | remoção, atualização, incorporação, restauração e migração; modo 0600, 20 por skill |
| `~/.local/share/lazyagents/profiles.json` | ao salvar um perfil |
| `~/.config/lazyagents/config.yaml` | `migrate-library`, no campo `libraryDir` |

Clones Git e ZIPs extraídos usam pastas temporárias. A instalação as remove depois de copiar; varreduras de origem e verificação/aplicação de atualizações na CLI limpam tudo antes de retornar, inclusive ao cancelar.

<a id="limits"></a>

## Limitações

- Links simbólicos dentro de uma skill não são copiados na instalação, incorporação ou migração; uma skill não pode importar arquivos externos à própria pasta. Entradas de ZIP que são links ou escapam da raiz são ignoradas. Um ZIP acima dos limites falha antes de chegar à biblioteca: entrada maior que 64 MB, mais de 512 MB descompactados no total ou mais de 10.000 entradas.
- Manifests de hooks que são links são ignorados na descoberta da origem, impedindo a leitura de comandos por um manifest externo à árvore copiada.
- No Windows, a ativação cria junctions de diretório em unidades NTFS locais, bastando permissão comum de escrita no diretório de skills do agente. Links simbólicos já existentes continuam sendo reconhecidos.
- Os diretórios de skills por projeto do Hermes Agent (`<projeto>/.hermes/skills`, após `hermes skills trust`) não são lidos; `external_dirs` são.
- Skills incluídas em plugins do Claude Code não são gerenciadas.
- A TUI não monitora o sistema de arquivos: pressione `r` após mudanças manuais.

<a id="bulk-results"></a>

## Resultados em lote

Ativar/desativar uma skill em todos os agentes e aplicar um perfil de skills mostra resultados `succeeded`, `failed` e `skipped` por agente. Cópias locais ou externas são preservadas, agentes indisponíveis são ignorados e o estado é relido após cada tentativa. Alguns links podem já ter mudado quando outro caminho falha; links antigos permanecem até ser possível criar seus substitutos com segurança.

O relatório permanece até ser dispensado. Role o conteúdo, use `r` para confirmar uma nova tentativa apenas nos IDs com falha, `b` para abrir backups de skills ou `esc`/`enter` para voltar à matriz atualizada. A repetição relê o estado atual e o perfil salvo. A distribuição de links compartilhados continua conjunta para preservar a visibilidade dos outros agentes; pode mover links compartilhados mantendo o estado solicitado. Consulte a [referência de teclas](../reference/keys.md#skills-tab).

Ativar/desativar em lote e `install --all` pela CLI imprime o resultado de cada agente em stderr, preservando códigos de saída e campos JSON das listagens. Corrija a falha e use `enable <skill> --agent <id-com-falha>` ou `disable <skill> --agent <id-com-falha>` para repetir apenas nesse agente. Para `install --all`, repita a ativação com `enable`, sem reinstalar a skill. A ativação só altera links: [arquivos de backup](#backups-and-restore) restauram o conteúdo da biblioteca, enquanto `space` ou enable/disable ajusta a visibilidade.

O inventário também aceita pastas legadas com pontos no nome, preservando o nome original durante a restauração.

Tentativas de gravação concluídas também aparecem no [histórico de Recovery](recovery.md#recent-operation-history), inclusive após reiniciar. Confira o estado atual antes de repetir; limpar o histórico mantém os backups.

<a id="drafts-cancellation-and-results"></a>

## Rascunhos, cancelamento e resultados

Formulários de origem mantêm os valores ao navegar com Tab/Shift+Tab. Escape pede confirmação antes de descartar mudanças; No mantém campo e foco. Falhas de validação ou gravação preservam o rascunho para correção. Inputs de nova skill e nome de perfil de ativação também pedem confirmação antes de descartar edições não vazias. Salvar/criar/remover/restaurar aceita uma gravação por vez e bloqueia teclado, colagem e navegação pelo cabeçalho das abas até o resultado.

Falhas de descoberta/busca retornam ao input original mantendo origem/consulta. Escape durante operações canceláveis de origem/atualização espera a limpeza do worker; substituições atômicas já iniciadas terminam, e destinos concluídos mantêm seus backups. Relatórios permanecem até serem dispensados. O carregamento de um documento de skill, lista/prévia de perfis de ativação ou inventário de backups mantém o controle da entrada até concluir, impedindo outro formulário ou gravação durante essa navegação. Uma navegação atrasada para recuperação não substitui um rascunho ativo. Abrir backups de skills suspende o relatório; fechar o inventário retoma o mesmo resultado. Inventário vazio/indisponível retorna ao relatório com aviso. Restaurar um backup não repete a operação original. Falhas que exigem ação ficam visíveis até outra ação ou navegação.

A primeira varredura mostra carregamento e depois distingue inventário vazio de erro. Atualização com falha mantém linhas anteriores com indicação de desatualização e opção explícita de recarregar. A lista de origens preserva a seleção pela identidade e distingue leitura/erro de lista vazia. Rascunhos e estados temporários existem só no processo atual; não há arquivo de rascunhos nem repetição automática.
