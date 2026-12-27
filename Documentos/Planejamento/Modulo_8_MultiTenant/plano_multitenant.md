# Módulo Multi-Tenant - Estratégia de Isolamento entre Clientes da Lumini Hub

Este módulo trata do isolamento de dados entre **clientes/tenants diferentes** da Lumini Hub (cliente A vs. cliente B) — decisão já tomada informalmente: **cada cliente terá um banco de dados físico separado**. O *como* implementar isso (roteamento de conexão, provisionamento, deploy) ainda não foi desenhado; hoje o sistema roda com um único banco, um único cliente.

**Importante — isso é ortogonal ao Módulo 0 / Empresa**: `Company` (Matriz + empresas vinculadas, ver `Modulo_0_Configuracao/plano_empresa.md`) é a estrutura **dentro** do banco de um único tenant (um cliente da Lumini Hub pode ter várias empresas/CNPJs geridas pelo mesmo gestor, todas no mesmo banco). Multi-tenant é o isolamento **entre** bancos de clientes diferentes. Os dois conceitos não se sobrepõem e não devem ser modelados juntos.

---

## Decisões de 27/12/2026

- **Público:** varejo, com foco em construção civil. Porte dos clientes ainda desconhecido e nenhum cliente com data prevista.
- **O Lumini Hub não gerencia os bancos.** Isso fica num **sistema de gestão separado**, a ser criado. Divisão inicial, confirmada pelo usuário:

| Sistema de gestão (separado) | Lumini Hub |
|---|---|
| Criar banco, domínio e HTTPS do cliente | Funcionar com a configuração que recebe (banco, domínio, chaves) |
| Backup, restauração e aviso de falha de cada banco | Dizer o que precisa ser guardado junto (chave de criptografia, versão) |
| Decidir quando atualizar cada cliente e controlar a versão de cada banco | Migrações versionadas e recusa de subir com o banco atrasado |
| Alertas reunidos de todos os clientes | Rota de saúde e versão, para ser consultada |
| Assinatura, aceite comercial e encerramento do cliente (exportar e apagar o banco) | Aceite de cada usuário e pedidos de titulares dentro do cliente |

- **Backup, requisitos do sistema de gestão:** padrão de uma cópia por dia, guardada por 7 dias, por nossa conta; o cliente pode baixar a cópia para a estrutura dele; intervalo menor é serviço pago. Uma chave de criptografia própria para cada cliente.
- **Pergunta 3** (quem cria o banco), respondida: o sistema de gestão. O como ainda não foi desenhado.
- **Pergunta 5** (instalação por cliente ou serviços compartilhados), **em aberto**: o usuário está mais inclinado aos serviços compartilhados, trocando a conexão de banco, e decide ao montar o plano deste módulo. Até lá, o sistema segue como está. As demais perguntas continuam abertas.

---

## ❓ Perguntas em aberto (sem decisão tomada, sem desenho de solução — revisitar quando um segundo cliente real estiver no horizonte)

Registradas em 2026-09-13, movidas de `plano_empresa.md` pra este módulo próprio. Não é escopo de nenhum módulo ainda — desenhar a solução agora seria prematuro.

1. **Onde fica a fronteira entre "banco de controle" e "banco por tenant"?** O `api.auth` (usuários/login) também vira um banco por cliente, ou existe um banco central compartilhado que sabe resolver "esse usuário é de qual tenant" antes de rotear pro banco certo?
2. **Como o login descobre qual banco conectar antes mesmo de autenticar?** Por subdomínio (`clienteA.luminihub.com`), por um campo extra no formulário de login, por um diretório central de tenants consultado primeiro?
3. **Como provisionar um banco novo pra um cliente novo?** Quem roda o `AutoMigrate` e os seeders (menu_items, roles, permissions default) em cada banco novo — processo manual, script, endpoint administrativo?
4. **O que muda na infraestrutura de conexão atual?** Hoje `common/database` mantém um único pool de conexão fixo por microsserviço (config vinda do `.env`) — isso teria que virar um pool resolvido em runtime por request, por tenant.
5. **Deploy é uma instância só servindo todos os tenants** (mesmos processos, trocando a conexão de banco em runtime) **ou uma instância de infraestrutura inteira por cliente** (containers/processos separados)?
6. **Como aplicar uma migration nova em N bancos ao mesmo tempo** quando o schema evoluir, sem um ficar pra trás?
