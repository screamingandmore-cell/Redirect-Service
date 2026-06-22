Sistema backend desenvolvido em Go para redirecionamento de links e rastreamento de cliques.

O projeto foi criado com o objetivo de organizar e distribuir links de promoções  enviados em um canal de WhatsApp, registrando cada acesso para análise posterior.

## 🚀 Arquitetura

A aplicação roda em ambiente AWS utilizando:

- EC2 para execução da aplicação Go
- RDS PostgreSQL para armazenamento dos dados
- Security Groups com acesso restrito

## ⚙️ Funcionalidades

- Exemplo de recebimento de ID via URL (`/l/{id}`)
- Consulta do link final no banco de dados
- Registro de cliques no PostgreSQL
- Redirecionamento HTTP para o destino final

## 🧠 Fluxo

Usuário acessa link → API busca destino no banco → registra clique → redireciona

## 🛠️ Tecnologias

- Go (Golang)
- PostgreSQL
- AWS EC2
- AWS RDS
- HTTP nativo (net/http)

## 🔐 Segurança e HTTPS

O projeto utiliza Caddy como reverse proxy na AWS, responsável por:

- Gerenciamento automático de certificado SSL 
- Redirecionamento de tráfego HTTP → HTTPS
- Proxy reverso para a aplicação Go

Isso garante comunicação segura entre cliente e servidor.

## 📌 Observação

O sistema está em ambiente de produção na AWS, porém o endpoint público não é exposto no repositório por motivos de segurança e controle de acesso.