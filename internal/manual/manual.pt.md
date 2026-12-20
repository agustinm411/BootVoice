# Manual do usuário do Speech-Enabled Boot

Versão 0.0.1, dezembro de 2026.

O Speech-Enabled Boot é um seletor falado para pendrives com Ventoy. Ao ligar o computador pelo pendrive, uma voz lê a lista de imagens (ISO, IMG, VHD, WIM, EFI) e você escolhe pelo teclado qual iniciar. Não é preciso ver a tela.

Você pode ouvir este manual dentro do programa: pressione H ou F1. Seta para baixo e seta para cima leem o parágrafo seguinte e o anterior. Seta para a direita e seta para a esquerda pulam para a seção seguinte e a anterior. Escape fecha o manual.

## O que você precisa

- Um pendrive com Ventoy. Testado com o Ventoy 1.1.19. Se o seu pendrive ainda não tem Ventoy, o instalador para Windows pode instalá-lo.
- Um computador de 64 bits (x86_64) que inicie em modo UEFI ou BIOS tradicional.
- Para ouvir a voz: uma placa de som, fones de ouvido USB, ou um monitor ou TV com som ligado por HDMI ou DisplayPort. Sem som, o programa usa bipes do alto-falante interno do computador, se ele tiver um.

## Instalar pelo Windows

O instalador é um programa de console em espanhol ou inglês; em um Windows em português, ele usa o inglês. Funciona com o NVDA e o Narrador: escreve frases curtas, uma por linha, e você responde com um número e Enter.

1. Baixe o arquivo speech-enabled-boot-0.0.1-windows-x86_64.zip na página de versões (Releases) do projeto no GitHub.
2. Extraia com "Extrair tudo".
3. Se o pendrive não tem Ventoy, baixe também o ZIP do Ventoy para Windows em github.com/ventoy/Ventoy/releases e extraia dentro da pasta speech-enabled-boot-0.0.1.
4. Conecte o pendrive e abra speech-enabled-boot.exe.
5. Escolha uma opção com o número e Enter. Opção 1: instalar em um pendrive que já tem Ventoy. Opção 2: preparar um pendrive com Ventoy e instalar; apaga tudo o que há no pendrive e pede que você digite ERASE para confirmar. Opção 3: remover o Speech-Enabled Boot. Opção 4: ver o estado dos pendrives.
6. Ao terminar, você ouvirá "Done". Já pode copiar imagens para o pendrive.

Se o Windows avisar "O Windows protegeu o computador", o programa não está assinado: escolha "Mais informações" e depois "Executar assim mesmo".

Instalar ou remover não precisa de permissão de administrador. Só são oferecidos pendrives com Ventoy; o disco do Windows nunca aparece. A opção 2 pede permissão de administrador, porque instala o Ventoy.

## Instalar pelo Linux

1. Baixe speech-enabled-boot-0.0.1-linux-x86_64.zip e o arquivo .sha256 na página de versões do projeto.
2. Verifique o download e extraia. Em um terminal:

```bash
sha256sum -c speech-enabled-boot-0.0.1-linux-x86_64.zip.sha256
unzip speech-enabled-boot-0.0.1-linux-x86_64.zip
```

3. Descubra o nome do disco do pendrive, por exemplo com o comando lsblk. Geralmente é /dev/sdb ou /dev/sdc.
4. Entre na pasta e execute o instalador, trocando /dev/sdX pelo disco do seu pendrive:

```bash
cd speech-enabled-boot-0.0.1
sudo ./install.sh /dev/sdX
```

O instalador verifica se o disco tem Ventoy. Não formata nada nem apaga suas imagens. Copia o programa para a pasta speech-enabled-boot do pendrive e acrescenta à configuração do Ventoy a linha que o inicia, com uma cópia de segurança.

## Atualizar a partir de uma versão anterior

Para atualizar, instale a versão nova no mesmo pendrive, pelo Windows ou pelo Linux, como em uma instalação normal.

Se o pendrive tem a versão anterior, quando o programa se chamava Bootvoice, o instalador a reconhece e a substitui. Mantém suas preferências (idioma, velocidade, volume, nomes próprios das imagens) e a configuração anterior do Ventoy, e apaga a pasta bootvoice.

## Primeira inicialização

1. Conecte o pendrive e ligue o computador.
2. Abra o menu de inicialização do computador e escolha o pendrive. A tecla depende do fabricante; as mais comuns são F12, F11, F10, F8 e Escape. Em muitos computadores também é possível colocar o pendrive em primeiro lugar na ordem de inicialização.
3. Espere o bipe. Alguns segundos depois, a voz dá as boas-vindas.
4. Se o computador tem outros discos com imagens, a voz pergunta em qual disco procurar. Se não, diz quantas imagens encontrou e lê a primeira.

Se em um minuto você não ouvir nada, veja a seção "Se não houver som".

## Escolher o disco

Quando o computador tem mais de um disco, a voz pergunta: "Em qual disco devo procurar as imagens?". Cada disco é nomeado pelo tipo, modelo e tamanho, por exemplo "Disco interno, Samsung SSD 970, 512 gigabytes".

- Seta para cima e seta para baixo: percorrer os discos.
- Enter: procurar no disco escolhido.
- A última opção é "Todos os discos": procura em todos.

A primeira opção é sempre o pendrive do Ventoy. Na próxima vez, a pergunta começa no disco que você escolheu.

Na lista de imagens, a tecla Backspace volta a esta pergunta para trocar de disco.

Se só há o pendrive do Ventoy, não há pergunta: o programa procura no pendrive e avisa.

## Escolher e iniciar uma imagem

A voz diz quantas imagens encontrou, as instruções e a imagem atual, por exemplo "1 de 12, Ubuntu 24.04 desktop, 64 bits".

1. Percorra a lista com seta para cima e seta para baixo.
2. Pressione Enter na imagem desejada. A voz pergunta "Iniciar Ubuntu 24.04 desktop, 64 bits? Enter para sim, Escape para não".
3. Pressione Enter de novo para confirmar. O computador reinicia e inicia essa imagem uma única vez.
4. Na inicialização seguinte o Speech-Enabled Boot volta, na última imagem escolhida. Assim, se um instalador reiniciar o computador, basta pressionar Enter para voltar a ele.

## Teclas

- Seta para cima e seta para baixo: percorrer a lista.
- Home e End: ir para a primeira ou a última entrada.
- Enter: escolher. Na pergunta de confirmação, Enter quer dizer sim.
- Escape: na pergunta de confirmação, quer dizer não. Na lista, abre o menu normal do Ventoy.
- Uma letra: ir para a próxima entrada que começa com essa letra. Para H, L e R, que são comandos, segure Shift e pressione a letra.
- R: repetir a entrada atual.
- H ou F1: abrir este manual.
- Backspace: voltar à pergunta do disco.
- Mais e menos: aumentar e diminuir a velocidade da voz.
- Page Up e Page Down: aumentar e diminuir o volume.
- L: mudar o idioma. É anunciado no idioma novo. Os idiomas são espanhol, francês, português e inglês.

Se nenhuma tecla for pressionada por 30 segundos, a voz repete as instruções.

Com Caps Lock ativado, H, L e R pulam para entradas em vez de serem comandos. F1 sempre abre o manual.

## Ler este manual

- H ou F1: abrir o manual. É anunciado quantas seções ele tem e o título da primeira.
- Seta para baixo: parágrafo seguinte. No fim de uma seção, passa ao título da seguinte.
- Seta para cima: parágrafo anterior.
- Seta para a direita: seção seguinte.
- Seta para a esquerda: seção anterior.
- Home: início do manual. End: último parágrafo.
- R ou Enter: repetir o parágrafo atual.
- Escape, H, F1 ou Backspace: fechar o manual e voltar para onde você estava.

Dentro do manual também funcionam as teclas de velocidade e volume.

O mesmo manual está na pasta docs do arquivo ZIP baixado, em espanhol, inglês, português e francês.

## Imagens em outros discos

O Speech-Enabled Boot pode iniciar imagens guardadas nos discos internos do computador ou em outros pendrives e discos USB, não só no pendrive do Ventoy. Na lista elas terminam com "em outro disco", por exemplo "4 de 6, Ubuntu 24.04, em outro disco".

- Lê discos com NTFS, exFAT, FAT, ext4 e XFS.
- Abre-os somente para leitura: não muda nada neles.
- Procura até quatro pastas de profundidade, por exemplo Usuários, Ana, Downloads, e pula as pastas do sistema, como Windows, Arquivos de Programas ou AppData.
- Uma partição com um arquivo .ventoyignore na pasta principal não é verificada.
- Só funciona no modo UEFI. Na BIOS tradicional, o Ventoy não consegue iniciar imagens de outro disco, por isso só o pendrive é oferecido.
- Não são lidos discos criptografados com BitLocker, nem a partição do Windows se ela ficou em hibernação.

## Iniciar o sistema do disco interno

A última entrada da lista é "Iniciar pelo disco interno". Inicia o sistema instalado no computador (Windows ou Linux) sem tirar o pendrive. Serve, por exemplo, quando um instalador reinicia e é preciso continuar com o sistema recém-instalado.

Se não há nada para iniciar no disco interno, o Speech-Enabled Boot volta.

## Leitor de tela do sistema escolhido

O Speech-Enabled Boot inicia a imagem como ela é. O leitor de tela dela é ativado do jeito que esse sistema indicar. Alguns atalhos comuns:

- Instalação e área de trabalho do Windows: Control, Windows e Enter ativa o Narrador.
- Ubuntu, Fedora e outras áreas de trabalho GNOME: Super, Alt e S ativa o Orca.
- Instalador do Debian: no menu de inicialização dele, a tecla S e depois Enter escolhe a instalação com síntese de voz.

## Se não houver som

O programa nunca fica em silêncio de propósito. Se não encontrar placa de som, usa bipes do alto-falante interno do computador. Muitos notebooks não têm esse alto-falante.

- Experimente outros fones de ouvido ou caixas de som, ou fones USB.
- Se houver um monitor ou TV ligado por HDMI ou DisplayPort, a voz sai também por ele.
- Aumente o volume com Page Up.

Se um computador ficar em silêncio, o programa deixa um relatório no pendrive, no arquivo speech-enabled-boot/diag.log. Você pode enviá-lo ao projeto para pedir ajuda; o guia de teste de hardware, na pasta docs, explica como.

## Sinais de bipe

Sem placa de som, os bipes indicam o que acontece:

- Ao percorrer a lista: um tom, mais grave perto do início e mais agudo perto do fim.
- Início ou fim da lista: dois tons graves.
- Pergunta de confirmação: dois tons que sobem.
- Escolha aceita: três tons que sobem.
- Erro: um tom grave e longo.

## Configuração

As preferências ficam no arquivo speech-enabled-boot.json, na pasta principal do pendrive. As mudanças feitas pelo teclado (idioma, velocidade, volume, último disco e última imagem) são salvas sozinhas. Para mudar outras opções, abra o arquivo com um editor de texto.

- language: idioma: es, en, pt ou fr.
- voice: voz do espeak-ng. Vazio usa a voz do idioma.
- rate: velocidade da voz, de 80 a 400 palavras por minuto. Valor inicial: 160.
- volume: volume, de 10 a 100. Valor inicial: 80.
- idle_repeat_seconds: segundos sem teclas antes de repetir as instruções. 0 desativa a repetição.
- local_disk_entry: true mostra a entrada "Iniciar pelo disco interno"; false a remove.
- remember_last: true começa a lista na última imagem escolhida.
- other_drives: true procura imagens também em outros discos; false só no pendrive, sem perguntar.
- hdmi_audio: true fala também por HDMI ou DisplayPort.
- aliases: um nome próprio para cada imagem. Por exemplo, "/iso/Win11_24H2_BrazilianPortuguese_x64.iso": "Windows 11 para reinstalar".

O programa também usa os nomes de menu_alias do arquivo ventoy.json do Ventoy. Se uma imagem tem nome nos dois arquivos, vale o de speech-enabled-boot.json.

## Como os nomes são lidos

Sem um nome próprio, o nome do arquivo vira um texto fácil de ouvir. Por exemplo, ubuntu-24.04.1-desktop-amd64.iso é lido "Ubuntu 24.04.1 desktop, 64 bits".

Se um nome soar mal, dê a ele um nome próprio em aliases.

## Solução de problemas

- O computador inicia o Windows ou outro sistema em vez do pendrive: escolha o pendrive no menu de inicialização do computador. Na BIOS tradicional, o pendrive deve ser o primeiro na ordem de inicialização.
- Você escolheu uma imagem e o Speech-Enabled Boot volta com o aviso "não foi possível iniciar a imagem escolhida": a imagem pode estar danificada. Copie-a de novo para o pendrive. Se o aviso disser que a inicialização não consegue gravar no pendrive, formate o pendrive com exFAT, o formato normal do Ventoy, usando o Ventoy.
- A voz diz "Não encontro o pendrive do Ventoy": o pendrive foi desconectado ou o computador não o reconhece. Conecte-o em outra porta, de preferência direto no computador.
- Um disco não aparece na pergunta: ele não tem um sistema de arquivos que o Ventoy consiga ler, está criptografado, ou o computador iniciou em BIOS tradicional.
- Uma imagem copiada não está na lista: verifique se a extensão é .iso, .img, .vhd, .vhdx, .wim, .vtoy ou .efi, e se ela não está em uma pasta do sistema.
- Para usar o menu normal do Ventoy, pressione Escape na lista.

## Desinstalar

Pelo Windows: abra speech-enabled-boot.exe e escolha a opção 3.

Pelo Linux, na pasta do ZIP:

```bash
sudo ./install.sh --uninstall /dev/sdX
```

A configuração do Ventoy fica como estava antes da instalação. Suas imagens e o arquivo speech-enabled-boot.json não são apagados.

## Privacidade

O Speech-Enabled Boot não usa a Internet nem envia dados. Só grava no pendrive do Ventoy: suas preferências, o pedido de inicialização e o relatório de som diag.log, que tem dados técnicos do computador e não é enviado a lugar nenhum. Os outros discos são abertos somente para leitura.

## Glossário

- Ventoy: programa livre que permite iniciar muitas imagens a partir de um único pendrive.
- Imagem: arquivo com um sistema completo, por exemplo um instalador do Windows ou do Linux. A mais comum é a ISO.
- UEFI e BIOS: os dois tipos de inicialização dos computadores. Os recentes usam UEFI; os antigos, BIOS.
- Menu de inicialização: menu do computador para escolher por qual disco iniciar. Abre com uma tecla ao ligar, como F12.
- Secure Boot: proteção da UEFI que só deixa iniciar programas assinados. O Speech-Enabled Boot funciona com ela.
- espeak-ng: o sintetizador de voz que o programa usa.

## Ajuda e contato

Para relatar um problema ou sugerir uma melhoria, abra uma "issue" na página do projeto no GitHub: github.com/agustinm411/speech-enabled-boot. Se o problema for de som, anexe o arquivo diag.log.

O Speech-Enabled Boot é software livre, com licença GPL versão 3.
