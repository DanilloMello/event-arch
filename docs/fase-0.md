# Fase 0 — Scaffold e infraestrutura

Atualizado em 02/12/2026. Cópia do guia de trabalho da fase 0.

A fase 0 termina quando `up` sobe os 5 serviços e a infra local no kind e `down` desmonta tudo. Cada passo traz o que é, o código, os comandos e o checklist. Rode tudo no Git Bash, na raiz do repositório, salvo quando o passo disser outra coisa.

## 0. Ferramentas

Instale nesta ordem no PowerShell. Depois feche e abra o terminal antes de conferir as versões.

```powershell
winget install GoLang.Go
winget install EclipseAdoptium.Temurin.25.JDK
winget install Hashicorp.Terraform
winget install Kubernetes.kind
winget install Kubernetes.kubectl
winget install Amazon.AWSCLI
```

O Docker precisa estar em cgroup v2, senão o kubelet não sobe e o kind falha no passo 5. Crie `C:\Users\Danil\.wslconfig` com:

```ini
[wsl2]
kernelCommandLine = cgroup_no_v1=all
```

```powershell
wsl --update
wsl --shutdown
```

Abra o Docker Desktop de novo e confira tudo no Git Bash:

```bash
go version
java -version
terraform version
kind version
kubectl version --client
aws --version
docker info --format '{{.CgroupVersion}}'
```

- [x] Go instalado
- [x] Java 25: se aparecer o 21, ajuste `JAVA_HOME` e `PATH` para a pasta do JDK 25
- [x] Terraform mostra `windows_amd64`
- [x] kind instalado
- [x] kubectl recente: se aparecer 1.27, rode `where.exe kubectl` e apague as cópias antigas
- [x] AWS CLI v2: é a CLI oficial, que fala com o emulador por `--endpoint-url`
- [x] Docker em cgroup v2: o último comando mostra `2`

## 1. Módulos Go e go.work

Quatro módulos Go (api, bff, integration, projection), cada um com o seu `go.mod`, enxergados juntos pelo `go.work` da raiz. O `go.work` só lista módulos locais; as dependências continuam no `go.mod` de cada um.

```bash
rm -rf app/api/internal app/integration/internal

mkdir -p app/projection/cmd/projection
(cd app/projection && go mod init github.com/DanilloMello/event-arch/app/projection)

go work init ./app/api ./app/bff ./app/integration ./app/projection

for m in api bff integration projection; do
  (cd app/$m && go mod edit -go=$(go env GOVERSION | sed 's/go//'))
done

(cd app/api && go mod tidy)
(cd app/bff && go mod tidy)

go vet .../app/...
```

No modo workspace, `./app/...` não funciona a partir da raiz; use `.../app/...`.

- [x] Pastas `internal` de api e integration apagadas
- [x] Módulo projection criado com o prefixo `github.com/DanilloMello/event-arch/app/`
- [x] `go.work` na raiz com os 4 módulos
- [x] Linha `go` de cada `go.mod` na versão instalada
- [x] `go mod tidy` em api e bff
- [x] `go vet .../app/...` não reclama

## 2. Rota /health e testes

Cada serviço Go ganha um `cmd/<serviço>/main.go` com `GET /health` e um `main_test.go`. A rota com método (`GET /health`) exige Go 1.22 ou mais na linha `go` do `go.mod`, por isso o passo 1 vem antes. Portas: api 8080, bff 8081, integration 8082, projection 8083.

`app/api/cmd/api/main.go`:

```go
package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health)
	return mux
}

func health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "OK"})
}

func main() {
	log.Println("api ouvindo em :8080")
	log.Fatal(http.ListenAndServe(":8080", newMux()))
}
```

`app/api/cmd/api/main_test.go`:

```go
package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {
	tests := []struct {
		name   string
		method string
		want   int
	}{
		{"GET retorna 200", http.MethodGet, http.StatusOK},
		{"POST retorna 405", http.MethodPost, http.StatusMethodNotAllowed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/health", nil)
			rec := httptest.NewRecorder()

			newMux().ServeHTTP(rec, req)

			if rec.Code != tt.want {
				t.Errorf("status = %d, esperado %d", rec.Code, tt.want)
			}
		})
	}
}
```

Os outros três serviços usam os mesmos dois arquivos, trocando a porta e o texto do log.

```bash
go test -count=1 .../app/...

go run ./app/api/cmd/api
curl -i localhost:8080/health   # em outro terminal
```

- [x] api na porta 8080
- [x] bff na porta 8081
- [x] integration na porta 8082
- [x] projection na porta 8083
- [x] Nenhum `main.go` importa mais o `chi` (se importar, remova e rode `go mod tidy`)
- [x] `go test -count=1 .../app/...` passa
- [x] `curl` responde `{"status":"OK"}`

## 3. Spring Batch em Kotlin

O motor de fluxos vive em `app/batch`, na porta 8084, com Kotlin, Gradle (Kotlin DSL) e JVM 25. Nesta fase ele só precisa subir e responder `/actuator/health`; os jobs vêm depois.

No Spring Initializr (start.spring.io): projeto **Gradle - Kotlin**, linguagem **Kotlin**, Spring Boot padrão, grupo `com.danillomello`, artefato `batch`, empacotamento **Jar**, **Java 25**. Dependências: Spring Batch, Spring Web, Spring Boot Actuator e H2 Database (provisório, até o PostgreSQL entrar). Extraia o zip dentro de `app/batch`.

O Spring Web traz o servidor HTTP embutido. Sem ele o Actuator não responde, e o `bootRun` sobe e encerra na hora. Se o projeto já foi gerado sem ele, adicione ao bloco `dependencies` do `build.gradle.kts`: `implementation("org.springframework.boot:spring-boot-starter-webmvc")` (no Spring Boot 4 o antigo `starter-web` passou a se chamar `webmvc`).

`app/batch/gradle/libs.versions.toml` (o nome do arquivo tem que ser exatamente este):

```toml
[versions]
kotlin = "2.4.21"
spring-boot = "4.2.0"
spring-dependency-management = "1.1.7"

[plugins]
kotlin-jvm = { id = "org.jetbrains.kotlin.jvm", version.ref = "kotlin" }
kotlin-spring = { id = "org.jetbrains.kotlin.plugin.spring", version.ref = "kotlin" }
spring-boot = { id = "org.springframework.boot", version.ref = "spring-boot" }
spring-dependency-management = { id = "io.spring.dependency-management", version.ref = "spring-dependency-management" }
```

`app/batch/settings.gradle.kts` (o bloco `plugins` fica no topo, com chaves):

```kotlin
plugins {
    id("org.gradle.toolchains.foojay-resolver-convention") version "1.0.0"
}

rootProject.name = "batch"
```

`app/batch/build.gradle.kts`, partes que mudam:

```kotlin
plugins {
    alias(libs.plugins.kotlin.jvm)
    alias(libs.plugins.kotlin.spring)
    alias(libs.plugins.spring.boot)
    alias(libs.plugins.spring.dependency.management)
}

// desliga o jar "-plain", para o build/libs ter um jar só
tasks.named<Jar>("jar") {
    enabled = false
}
```

As dependências do Spring ficam sem versão, porque o Spring Boot já as gerencia. O `kotlin-spring` abre as classes para os proxies do Spring, já que em Kotlin elas são `final` por padrão.

`app/batch/src/main/resources/application.properties`:

```properties
server.port=8084
management.endpoints.web.exposure.include=health
spring.batch.job.enabled=false
```

A última linha impede o Spring Batch de executar jobs sozinho ao subir.

```bash
cd app/batch
./gradlew bootRun
curl localhost:8084/actuator/health   # em outro terminal
```

- [x] Projeto gerado pelo Initializr dentro de `app/batch`
- [x] Dependências Spring Batch, Actuator e H2
- [x] `build.gradle.kts` com os plugins do Kotlin e toolchain Java 25
- [x] Versões no `libs.versions.toml` e plugins por `alias`
- [x] Plugin foojay no `settings.gradle.kts`
- [x] Jar `-plain` desligado
- [x] `application.properties` com as três linhas
- [x] `curl` responde `{"status":"UP"}`

## 4. Dockerfiles

Cada serviço tem o seu `Dockerfile` na própria pasta, e essa pasta é o contexto do build. Nos serviços Go a imagem final é distroless, sem shell nem gerenciador de pacotes.

`app/api/Dockerfile` (os outros Go trocam `api` pelo nome deles e a porta do `EXPOSE`; `1.XX` é a versão da linha `go` do `go.mod`):

```dockerfile
FROM golang:1.XX AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/api ./cmd/api

FROM gcr.io/distroless/static-debian12
COPY --from=build /out/api /api
EXPOSE 8080
ENTRYPOINT ["/api"]
```

`app/batch/Dockerfile`:

```dockerfile
FROM eclipse-temurin:25-jdk AS build
WORKDIR /src
COPY gradlew settings.gradle.kts build.gradle.kts ./
COPY gradle ./gradle
RUN chmod +x gradlew && ./gradlew --no-daemon dependencies
COPY src ./src
RUN ./gradlew --no-daemon bootJar

FROM eclipse-temurin:25-jre
COPY --from=build /src/build/libs/*.jar /app.jar
EXPOSE 8084
ENTRYPOINT ["java", "-jar", "/app.jar"]
```

`.dockerignore` em cada pasta de serviço:

```text
.git
build
.gradle
target
*.md
```

Sempre a partir da raiz:

```bash
for svc in api bff integration projection batch; do
  docker build -t event-arch/$svc:dev app/$svc
done

docker run --rm -p 8080:8080 event-arch/api:dev
curl localhost:8080/health   # em outro terminal; Ctrl+C derruba o container
```

- [x] Dockerfile da api, imagem `event-arch/api:dev`
- [x] Dockerfile do bff (8081), imagem `event-arch/bff:dev`
- [x] Dockerfile do integration (8082), imagem `event-arch/integration:dev`
- [x] Dockerfile do projection (8083), imagem `event-arch/projection:dev`
- [x] Dockerfile do batch (8084), imagem `event-arch/batch:dev`
- [x] `.dockerignore` em cada pasta
- [x] Pasta `app/batch/target` apagada (sobra de quando era Maven)
- [x] Cada imagem responde no health check

## 5. Cluster kind (infra/terraform/00-cluster)

Cada pasta de `infra/terraform` é um módulo independente, com estado próprio, aplicado na ordem 00, 10, 20, 30. Kafka, PostgreSQL, MongoDB e Redis não entram na fase 0.

O estado local não vai para o Git. No `.gitignore` da raiz:

```text
.terraform/
*.tfstate
*.tfstate.*
```

O `.terraform.lock.hcl` de cada módulo é versionado.

`infra/terraform/00-cluster/main.tf`. O cluster liga portas da sua máquina a portas fixas do nó (`NodePort`): 9297 → 30297 para o emulador e 8080–8084 → 30080–30084 para os serviços.

```hcl
terraform {
  required_version = ">= 1.9"

  required_providers {
    kind = {
      source  = "tehcyx/kind"
      version = "0.13.0"
    }
  }
}

resource "kind_cluster" "this" {
  name           = "event-arch"
  wait_for_ready = true

  kind_config {
    kind        = "Cluster"
    api_version = "kind.x-k8s.io/v1alpha4"

    node {
      role = "control-plane"

      extra_port_mappings {
        container_port = 30297
        host_port      = 9297
      }
      extra_port_mappings {
        container_port = 30080
        host_port      = 8080
      }
      extra_port_mappings {
        container_port = 30081
        host_port      = 8081
      }
      extra_port_mappings {
        container_port = 30082
        host_port      = 8082
      }
      extra_port_mappings {
        container_port = 30083
        host_port      = 8083
      }
      extra_port_mappings {
        container_port = 30084
        host_port      = 8084
      }
    }
  }
}
```

O provider grava o kubeconfig num arquivo próprio (`event-arch-config`, na pasta do módulo), não no `~/.kube/config`. Os módulos seguintes usam o contexto `kind-event-arch` do `~/.kube/config`, então ele precisa ser registrado com `kind export kubeconfig --name event-arch` depois do `apply`.

```bash
cd infra/terraform/00-cluster
terraform init
terraform validate
terraform apply
kind export kubeconfig --name event-arch
kubectl --context kind-event-arch get nodes
```

Se o `apply` falhar, o provider apaga o nó e os logs somem. Reproduza pela CLI, que mantém o nó, e leia o kubelet:

```bash
kind create cluster --name event-arch --retain
kind export logs /tmp/kind-logs --name event-arch
grep -iE "error|failed" /tmp/kind-logs/*/kubelet.log | tail -n 20
kind delete cluster --name event-arch
```

- [x] `.gitignore` da raiz com `.terraform/`, `*.tfstate` e `*.tfstate.*`
- [x] Cluster kind criado pelo Terraform
- [x] `kubectl get nodes` mostra o nó como `Ready`
- [x] `terraform destroy` remove o cluster sem deixar container

## 6. AWS Emulator (infra/terraform/10-platform)

O emulador roda no cluster com `-a off` (sem autenticação, então as credenciais podem ser de mentira) e telemetria desligada. Ele serve HTTPS com certificado autoassinado e guarda tudo em memória: reiniciar o pod apaga bucket e filas.

`infra/terraform/10-platform/main.tf`:

```hcl
terraform {
  required_providers {
    kubernetes = {
      source  = "hashicorp/kubernetes"
      version = "~> 2.38"
    }
  }
}

provider "kubernetes" {
  config_path    = "~/.kube/config"
  config_context = "kind-event-arch"
}

resource "kubernetes_namespace_v1" "platform" {
  metadata {
    name = "platform"
  }
}

resource "kubernetes_deployment_v1" "aws_emulator" {
  metadata {
    name      = "aws-emulator"
    namespace = kubernetes_namespace_v1.platform.metadata[0].name
  }

  spec {
    replicas = 1

    selector {
      match_labels = { app = "aws-emulator" }
    }

    template {
      metadata {
        labels = { app = "aws-emulator" }
      }

      spec {
        container {
          name              = "aws-emulator"
          image             = "event-arch/aws-emulator:dev"
          image_pull_policy = "Never"
          args              = ["-a", "off"]

          env {
            name  = "EMULATOR_TELEMETRY"
            value = "off"
          }

          port {
            container_port = 9297
          }

          readiness_probe {
            http_get {
              scheme = "HTTPS"
              path   = "/__admin/health"
              port   = 9297
            }
          }

          resources {
            limits = { memory = "2Gi" }
          }
        }
      }
    }
  }
}

resource "kubernetes_service_v1" "aws_emulator" {
  metadata {
    name      = "aws-emulator"
    namespace = kubernetes_namespace_v1.platform.metadata[0].name
  }

  spec {
    type     = "NodePort"
    selector = { app = "aws-emulator" }

    port {
      port        = 9297
      target_port = 9297
      node_port   = 30297
    }
  }
}
```

`image_pull_policy = "Never"` faz o cluster usar a imagem carregada com `kind load`, sem tentar baixar de um registry. O build baixa uns 190 MB e a imagem passa de 1 GB, então a primeira vez demora.

```bash
docker build -t event-arch/aws-emulator:dev infra/aws-emulator
kind load docker-image --name event-arch event-arch/aws-emulator:dev

cd infra/terraform/10-platform
terraform init
terraform apply

kubectl --context kind-event-arch -n platform get pods
curl -ks https://127.0.0.1:9297/__admin/health
```

O `-k` ignora a verificação do certificado autoassinado.

- [x] Imagem `event-arch/aws-emulator:dev` construída e carregada no kind
- [x] Pod `aws-emulator` em `Running` e `Ready` no namespace `platform`
- [x] `curl` responde `ok`

## 7. Bucket e fila (infra/terraform/20-aws, spike SP-01)

É o passo de maior risco da fase: se a notificação do S3 para o SQS não funcionar no emulador, a escolha do emulador volta para a mesa. Duas coisas aqui vêm de relatos de quem testou, não de teste nosso: o provider AWS **6.x trava ao criar bucket**, por isso fixamos a série 5.x; e o certificado autoassinado exige `insecure = true`.

`infra/terraform/20-aws/main.tf`:

```hcl
terraform {
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.100"
    }
  }
}

variable "emulator_endpoint" {
  type    = string
  default = "https://127.0.0.1:9297"
}

provider "aws" {
  region     = "us-east-1"
  access_key = "test"
  secret_key = "test"

  insecure          = true
  s3_use_path_style = true

  skip_credentials_validation = true
  skip_metadata_api_check     = true
  skip_requesting_account_id  = true
  skip_region_validation      = true

  endpoints {
    s3  = var.emulator_endpoint
    sqs = var.emulator_endpoint
    sts = var.emulator_endpoint
    iam = var.emulator_endpoint
  }
}

resource "aws_s3_bucket" "cargas" {
  bucket = "event-arch-cargas"
}

resource "aws_sqs_queue" "cargas_dlq" {
  name = "cargas-notificacoes-dlq"
}

resource "aws_sqs_queue" "cargas" {
  name = "cargas-notificacoes"

  redrive_policy = jsonencode({
    deadLetterTargetArn = aws_sqs_queue.cargas_dlq.arn
    maxReceiveCount     = 3
  })
}

resource "aws_sqs_queue_policy" "cargas" {
  queue_url = aws_sqs_queue.cargas.id

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect    = "Allow"
      Principal = { Service = "s3.amazonaws.com" }
      Action    = "sqs:SendMessage"
      Resource  = aws_sqs_queue.cargas.arn
    }]
  })
}

resource "aws_s3_bucket_notification" "cargas" {
  bucket     = aws_s3_bucket.cargas.id
  depends_on = [aws_sqs_queue_policy.cargas]

  queue {
    queue_arn = aws_sqs_queue.cargas.arn
    events    = ["s3:ObjectCreated:*"]
  }
}
```

A fila precisa de uma política autorizando o S3 a escrever nela, como na AWS de verdade. Sem ela, o emulador recusa a notificação com `Unable to validate the following destination configurations`; foi o que o spike mostrou. O `depends_on` garante que a política exista antes da notificação.

```bash
cd infra/terraform/20-aws
terraform init
terraform apply
```

Teste: suba um arquivo no bucket e leia a fila.

```bash
export AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_REGION=us-east-1
ep="--endpoint-url https://127.0.0.1:9297 --no-verify-ssl"

echo "linha de teste" > /tmp/teste.txt
aws $ep s3 cp /tmp/teste.txt s3://event-arch-cargas/F1/teste.txt

url=$(aws $ep sqs get-queue-url --queue-name cargas-notificacoes --query QueueUrl --output text)
aws $ep sqs receive-message --queue-url "$url" --max-number-of-messages 10 --wait-time-seconds 5
```

Resultado do spike: passou. Além da mensagem do upload (`ObjectCreated:Put` com a chave `F1/teste.txt`), a fila recebe um `s3:TestEvent` toda vez que a notificação é configurada. Isso é comportamento da AWS, e o consumidor da Integração precisará ignorar esse evento. Após o teste, a fila fica com mensagens: se quiser limpá-la, `aws $ep sqs purge-queue --queue-url "$url"`.

- [x] Provider AWS apontando para o emulador
- [x] Bucket, fila e fila morta (DLQ) com redrive criados
- [x] Notificação de objeto criado do bucket para a fila
- [x] Mensagem com `F1/teste.txt` aparece na fila

## 8. Os 5 serviços no cluster (infra/terraform/30-apps)

Um `for_each` sobre um mapa cria o Deployment e o Service de cada serviço, sem repetir o bloco cinco vezes. A verificação de saúde é o `/health` dos serviços Go e o `/actuator/health` do batch.

`infra/terraform/30-apps/main.tf`:

```hcl
terraform {
  required_providers {
    kubernetes = {
      source  = "hashicorp/kubernetes"
      version = "~> 2.38"
    }
  }
}

provider "kubernetes" {
  config_path    = "~/.kube/config"
  config_context = "kind-event-arch"
}

locals {
  apps = {
    api         = { port = 8080, node_port = 30080, health = "/health" }
    bff         = { port = 8081, node_port = 30081, health = "/health" }
    integration = { port = 8082, node_port = 30082, health = "/health" }
    projection  = { port = 8083, node_port = 30083, health = "/health" }
    batch       = { port = 8084, node_port = 30084, health = "/actuator/health" }
  }
}

resource "kubernetes_namespace_v1" "apps" {
  metadata {
    name = "apps"
  }
}

resource "kubernetes_deployment_v1" "app" {
  for_each = local.apps

  metadata {
    name      = each.key
    namespace = kubernetes_namespace_v1.apps.metadata[0].name
  }

  spec {
    replicas = 1

    selector {
      match_labels = { app = each.key }
    }

    template {
      metadata {
        labels = { app = each.key }
      }

      spec {
        container {
          name              = each.key
          image             = "event-arch/${each.key}:dev"
          image_pull_policy = "Never"

          port {
            container_port = each.value.port
          }

          readiness_probe {
            http_get {
              path = each.value.health
              port = each.value.port
            }
          }
        }
      }
    }
  }
}

resource "kubernetes_service_v1" "app" {
  for_each = local.apps

  metadata {
    name      = each.key
    namespace = kubernetes_namespace_v1.apps.metadata[0].name
  }

  spec {
    type     = "NodePort"
    selector = { app = each.key }

    port {
      port        = each.value.port
      target_port = each.value.port
      node_port   = each.value.node_port
    }
  }
}
```

```bash
for svc in api bff integration projection batch; do
  docker build -t event-arch/$svc:dev app/$svc
  kind load docker-image --name event-arch event-arch/$svc:dev
done

cd infra/terraform/30-apps
terraform init
terraform apply

kubectl --context kind-event-arch -n apps get pods
curl localhost:8080/health
curl localhost:8084/actuator/health
```

O batch leva uns 20 a 30 segundos para ficar `Ready`, bem mais que os serviços Go. Dentro do cluster os serviços se enxergam pelo nome, como `api.apps.svc`.

Depois de mudar o código de um serviço: `docker build`, `kind load` e `kubectl --context kind-event-arch -n apps rollout restart deployment/<serviço>`. Com a mesma tag, o Kubernetes não percebe sozinho que a imagem mudou.

- [x] As 5 imagens carregadas no kind
- [x] Um Deployment e um Service por serviço
- [x] Os 5 pods em `Running` e `Ready`
- [x] `curl` nas portas 8080 a 8084 responde o health

## 9. Scripts up e down

`up` junta os passos 5 a 8 na ordem certa: as imagens entram no kind antes do módulo 10, e o emulador precisa responder antes do módulo 20. Ele começa conferindo o cgroup, para falhar em segundos com uma mensagem clara, e se o cluster não subir mostra o erro do kubelet.

Os scripts ficam em `infra/scripts/` e rodam de qualquer pasta, porque o `cd` leva para a pasta do próprio script. Por isso os caminhos são relativos a ela: módulos em `../terraform`, emulador em `../aws-emulator`, serviços em `../../app`.

`infra/scripts/up.sh`:

```bash
#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"

tf() { terraform -chdir="../terraform/$1" "${@:2}"; }

if [ "$(docker info --format '{{.CgroupVersion}}')" != "2" ]; then
  echo "Docker em cgroup v1: o kubelet não sobe. Ajuste o .wslconfig (passo 0)." >&2
  exit 1
fi

# Sem cluster no kind, o estado de todos os módulos está velho e o refresh falha.
if ! kind get clusters 2>/dev/null | grep -qx event-arch; then
  rm -f ../terraform/*/terraform.tfstate*
fi

diagnose() {
  echo ">> cluster não subiu; reproduzindo com --retain para ler o kubelet" >&2
  kind delete cluster --name event-arch 2>/dev/null || true
  kind create cluster --name event-arch --retain >/dev/null 2>&1 || true
  kind export logs /tmp/kind-logs --name event-arch >/dev/null
  grep -iE "cgroup|failed to run|not healthy|timed out" /tmp/kind-logs/*/kubelet.log | tail -n 20 >&2 || true
  kind delete cluster --name event-arch
}

tf 00-cluster init -input=false
tf 00-cluster apply -auto-approve -input=false || { diagnose; exit 1; }
kind export kubeconfig --name event-arch

docker build -t event-arch/aws-emulator:dev ../aws-emulator
images=(event-arch/aws-emulator:dev)
for svc in api bff integration projection batch; do
  docker build -t "event-arch/$svc:dev" "../../app/$svc"
  images+=("event-arch/$svc:dev")
done
kind load docker-image --name event-arch "${images[@]}"

tf 10-platform init -input=false
tf 10-platform apply -auto-approve -input=false
curl -ksf --retry 30 --retry-delay 2 --retry-connrefused https://127.0.0.1:9297/__admin/health

tf 20-aws init -input=false
tf 20-aws apply -auto-approve -input=false

tf 30-apps init -input=false
tf 30-apps apply -auto-approve -input=false

kubectl --context kind-event-arch -n apps get pods
```

Cinco cuidados que vieram de erros reais:

- **Estado velho.** O `diagnose` apaga o cluster por fora do Terraform. Na execução seguinte o estado ainda lista o cluster, o refresh falha com `could not locate any control plane nodes` e o `apply` nem começa. O bloco logo depois do cgroup resolve: sem cluster no kind, apaga o estado dos módulos, porque tudo o que eles descrevem estava dentro do cluster. Apagar estado só é seguro quando o cluster não existe mais; com ele de pé, deixa recursos órfãos (foi o caso do namespace `apps`).
- **Ruído no log do kubelet.** Mensagens como `node not found`, `no PriorityClass` e `crio.sock` aparecem em todo cluster kind durante a subida e não indicam falha. O filtro do `diagnose` procura só sinais reais: cgroup, kubelet que não sobe, não saudável ou timeout.
- **Typos em flags.** `-auto-aprove` ou `-input-false` derrubam o `apply` com `flag provided but not defined`, e o `diagnose` entra em ação sem necessidade. Quando o `apply` falhar, leia a primeira mensagem de erro antes de olhar o kubelet.
- **`|| true` no `grep` do `diagnose`.** O `grep` devolve 1 quando não acha nada e, com `set -e` e `pipefail`, isso aborta a função antes do `kind delete cluster` final. O cluster de diagnóstico, criado pela CLI e sem as portas do `main.tf`, fica de pé, e o `up` seguinte o reaproveita: o pod sobe, mas o `curl` na 9297 dá `connection refused`. Sintoma para conferir: `docker port event-arch-control-plane` mostrando só a 6443. Conserto: `kind delete cluster --name event-arch` e `up` de novo.
- **Contexto do kubectl.** O provider do kind não registra `kind-event-arch` no `~/.kube/config`, e o `kind delete cluster` do `diagnose` remove o contexto. Sem o `kind export kubeconfig` depois do `apply`, o módulo 10 falha com `context "kind-event-arch" does not exist`.

`down` destrói só o cluster, que leva tudo o que está dentro, e apaga o estado dos outros módulos. Destruir 10, 20 e 30 um a um não serviria: o 20 tentaria falar com um emulador que já não existe.

`infra/scripts/down.sh`:

```bash
#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"

terraform -chdir=../terraform/00-cluster destroy -auto-approve -input=false
rm -f ../terraform/10-platform/terraform.tfstate* \
      ../terraform/20-aws/terraform.tfstate* \
      ../terraform/30-apps/terraform.tfstate*
```

Os arquivos precisam estar com fim de linha LF, não CRLF; um `.gitattributes` com `*.sh text eol=lf` garante isso no Windows.

```bash
chmod +x infra/scripts/up.sh infra/scripts/down.sh
./infra/scripts/up.sh
./infra/scripts/down.sh
./infra/scripts/down.sh   # a segunda vez não pode dar erro
./infra/scripts/up.sh
```

- [ ] `up` aplica 00, 10, 20 e 30 e termina com os 5 serviços `Ready`
- [ ] `down` desmonta tudo e pode rodar duas vezes sem erro
- [ ] Depois de `down` e `up` de novo, tudo volta ao mesmo estado

## 10. Commit

Dois commits: primeiro os docs (este guia em `docs/fase-0.md`, o `arquitetura.html` e o backlog), depois o código da fase. A troca dos docs para Kotlin já foi commitada. Antes, confira no `git status` que não aparecem `terraform.tfstate`, `.terraform/`, `build/`, `target/` nem `kind-logs`.

```bash
git status

git add docs
git commit -m "docs: guia da fase 0, estado da arquitetura e backlog"

git add .gitignore go.work app infra
git commit -m "feat: fase 0 - módulos Go, batch em Kotlin, Dockerfiles e infra local"

git push
```

- [ ] `git status` limpo de estado e lixo de build
- [ ] Commit dos docs
- [ ] Commit da fase 0 e push

## Pronto quando

- [x] Todas as ferramentas na versão certa e o Docker em cgroup v2
- [x] `go test -count=1 .../app/...` passa e `go vet .../app/...` não reclama
- [x] As 5 imagens constroem e respondem no health check
- [x] Uma mensagem aparece na fila quando um arquivo cai no bucket (SP-01)
- [ ] `up` deixa os 5 serviços `Ready` no kind e `down` desmonta tudo
- [ ] Commits feitos; depois eu atualizo o roteiro e o estado do repositório no `arquitetura.html`
