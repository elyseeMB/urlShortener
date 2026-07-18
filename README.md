# Micro-service URL Shortener – AWS Lambda (Go + SAM)

Ce projet est un **service de raccourcissement d'URL** écrit en **Go**, déployé sur **AWS Lambda** à l'aide de **AWS SAM (Serverless Application Model)**.  
Il expose une API HTTP locale pour générer des liens raccourcis.

---

## Structure du projet

```
urlShortener/
│
├── .aws-sam/
│   └── build/                     # Dossier généré par SAM (ignoré par Git)
│
├── internal/
│   └── adapters/
│       └── functions/
│           ├── generate/          # Fonction Lambda pour générer des URLs courtes
│           │   ├── main.go
│           │   └── bootstrap      # Binaire compilé pour AWS Lambda
│           └── handlers/          # Handlers HTTP
│               ├── generate.go
│               └── helpers.go
│
├── template.yaml                  # Template AWS SAM (déclaration des Lambdas)
├── Makefile                       # Automatisation des builds et du lancement local
├── go.mod                         # Dépendances Go
├── go.sum
└── README.md                      # Ce fichier
```


## Commandes disponibles

Le fichier `Makefile` simplifie le développement :

| Commande              | Description                                                      |
|-----------------------|------------------------------------------------------------------|
| `make clean`          | Supprime les binaires et le dossier `.aws-sam/build`           |
| `make build-generate` | Compile uniquement la fonction `generate` (Linux AMD64)         |
| `make build`      | Compile toutes les fonctions présentes dans `internal/adapters/functions/` |
| `make sam-build`      | Reconstruit le projet SAM                                       |
| `make dev`            | Nettoie, compile et démarre SAM local en une seule commande     |

---

## Exemple de workflow local

### 1. Compiler la fonction

```bash
make build-generate
```

### 2. Construire le projet SAM

```bash
make sam-build
```

### 3. Lancer l'API localement

```bash
make start
```

Ton API sera accessible sur :

```
http://127.0.0.1:3000/generate
```

### 4. Tester l'API

```bash
curl -X POST http://127.0.0.1:3000/generate \
  -H "Content-Type: application/json" \
  -d '{"url": "https://example.com/very/long/url"}'
```

---

## Execution avec Docker

SAM utilise un conteneur Docker pour exécuter les fonctions Go dans un environnement identique à AWS Lambda. Assure-toi que Docker est lancé avant d'exécuter :

```bash
sam local start-api
```

---

## Deploiement sur AWS

Une fois testé localement, tu peux déployer ta fonction sur AWS :

```bash
sam deploy --guided
```

Ce mode te posera les questions nécessaires :
- Nom du stack CloudFormation
- Région AWS (ex: `eu-west-1`)
- Nom de la table DynamoDB
- Permissions IAM

Pour les déploiements suivants, utilise simplement :

```bash
sam deploy
```

---

## Astuces developpeur

- Le binaire généré (`bootstrap`) est obligatoirement compilé pour **Linux AMD64**, même si tu développes sur Windows
- Ne tente pas d'exécuter `bootstrap` localement sous Windows : il ne s'exécutera pas (binaire Linux)
- Pour tester la logique Go sans AWS SAM, exécute simplement ton code avec :

```bash
cd internal/adapters/functions/generate
go run main.go
```

- Le fichier `template.yaml` se trouve dans `.aws-sam/build/template.yaml` après compilation

---

## Architecture

```
Client
  │
  └─> API Gateway (POST /generate)
        │
        └─> Lambda Function (GenerateLinkFunction)
              │
              └─> DynamoDB (UrlShortenerTable)
```

---

## Auteur

Emmanuelito Elysee  
Projet développé avec Go, AWS SAM et Docker.
