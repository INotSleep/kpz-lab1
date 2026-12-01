# Звіт до лабораторної роботи 1. Контейнеризація

| | |
|---|---|
| Студент (ПІБ) | Мунтян Владислав |
| Група | ІПЗ-3.01 |
| GitHub | INotSleep |
| Дата | 23.11.2026 |

## Варіант

```
LOGIN=inotsleep
STACK=go
DEPENDENCY=github.com/go-chi/chi/v5
SINGLE_BASE=golang:1.27
FINAL_BASE=alpine:3.20
APP_PORT=5179
ENV_NAME=KPZ_CHARLIE
TOKEN=091725af
CHANGE_FIELD=plum
MEM_LIMIT_MB=80
```

## Середовище

| | |
|---|---|
| ОС хоста | Windows 11 Pro 10.0.26300 |
| Docker (Engine / Desktop), версія | Docker Desktop 4.93.0 |
| Командний рядок (bash / PowerShell) | bash (Git Bash) |

---

## Завдання 0. Перевірка середовища

```
Client:
 Version:           29.8.1
 API version:       1.56
 Go version:        go1.26.8
 Git commit:        4a63305
 Built:             Tue Sep 15 16:28:39 2026
 OS/Arch:           windows/amd64
 Context:           desktop-linux

Server: Docker Desktop 4.93.0 (240920)
 Engine:
  Version:          29.8.1
  API version:      1.56 (minimum version 1.40)
  Go version:       go1.26.8
  Git commit:       464cd50
  Built:            Tue Sep 15 16:25:38 2026
  OS/Arch:          linux/amd64
  Experimental:     false
 containerd:
  Version:          v2.3.5
  GitCommit:        1294c24a7da8e5a793ed378161673abe94118892
 runc:
  Version:          1.5.1
  GitCommit:        v1.5.1-0-g8f2685a4
 docker-init:
  Version:          0.19.0
  GitCommit:        de40ad0
```

| | OS/Arch |
|---|---|
| Client | windows/amd64 |
| Server | linux/amd64 |

**Пояснення: чому Client і Server мають саме такі значення OS/Arch.**

> Client запущений як Windows застосунок. Server працює у Linux-віртуальній машині Docker Desktop (WSL2)

## Завдання 1. Контейнер зсередини і ззовні

```
$ docker run -d --name probe alpine:3.20 sleep 3600
99d113d18bd6510118230ffdaee9cc1bc001a334c49418a91bd9ea9974859b24
$ docker exec probe ps
PID   USER     TIME  COMMAND
    1 root      0:00 sleep 3600
    7 root      0:00 ps
$ docker top probe
UID                 PID                 PPID                C                   STIME               TTY                 TIME                CMD
root                452                 428                 0                   12:08               ?                   00:00:00            sleep 3600
$ docker inspect -f '{{.State.Pid}}' probe
452
$ docker exec probe hostname
99d113d18bd6
$ docker ps --filter name=probe
CONTAINER ID   IMAGE         COMMAND        CREATED         STATUS         PORTS     NAMES
99d113d18bd6   alpine:3.20   "sleep 3600"   3 seconds ago   Up 3 seconds             probe
$ docker rm -f probe
probe
```

| Джерело | PID процесу sleep |
|---|---|
| `docker exec probe ps` | 1 |
| `docker top probe` | 452 |
| `docker inspect` | 452 |

**Пояснення різниці номерів.**

> Контейнер запускається в окремому PID namespace, процес sleep в ньому перший, тому має PID 1. docker top і docker inspect показують номер того самого процесу в кореневому PID namespace, тому значення PID в них відрізняється від docker exec probe ps, який використовує той самий PID namespace 

**Звідки береться ім'я хоста контейнера.**

> Контейнер має власний UTS namespace, тому може мати своє ім'я хоста. Якщо --hostname не задано, Docker бере перші 12 символів ID контейнера

## Завдання 2. Застосунок і Dockerfile

Посилання на файли: [app/](app/), [Dockerfile](Dockerfile), [.dockerignore](.dockerignore)

```
$ docker run -d --name app -p 8080:5179 -e KPZ_CHARLIE=091725af kpz-app:single
1c453c114f251aa686c1e086f73392fc713f4af62bdf93668ae8600c9e661b18
$ curl -s http://localhost:8080/
{"hostname":"1c453c114f25","token":"091725af"}
```

```
$ docker image ls kpz-app
IMAGE            ID             DISK USAGE   CONTENT SIZE   EXTRA
kpz-app:single   a91ea09981a8       1.45GB          347MB    U 
```

```
$ docker history kpz-app:single
IMAGE          CREATED         CREATED BY                                      SIZE      COMMENT
a91ea09981a8   6 minutes ago   CMD ["/usr/local/bin/kpz-app"]                  0B        buildkit.dockerfile.v0
<missing>      6 minutes ago   EXPOSE [5179/tcp]                               0B        buildkit.dockerfile.v0
<missing>      6 minutes ago   RUN /bin/sh -c go build -o /usr/local/bin/kp…   113MB     buildkit.dockerfile.v0
<missing>      6 minutes ago   COPY app/ ./ # buildkit                         12.3kB    buildkit.dockerfile.v0
<missing>      6 minutes ago   RUN /bin/sh -c go mod download # buildkit       1MB       buildkit.dockerfile.v0
<missing>      6 minutes ago   COPY app/go.mod app/go.sum ./ # buildkit        16.4kB    buildkit.dockerfile.v0
<missing>      3 hours ago     WORKDIR /src                                    8.19kB    buildkit.dockerfile.v0
<missing>      6 days ago      WORKDIR /go                                     4.1kB     buildkit.dockerfile.v0
<missing>      6 days ago      RUN /bin/sh -c mkdir -p "$GOPATH/src" "$GOPA…   16.4kB    buildkit.dockerfile.v0
<missing>      6 days ago      COPY /target/ / # buildkit                      296MB     buildkit.dockerfile.v0
<missing>      6 days ago      ENV PATH=/go/bin:/usr/local/go/bin:/usr/loca…   0B        buildkit.dockerfile.v0
<missing>      6 days ago      ENV GOPATH=/go                                  0B        buildkit.dockerfile.v0
<missing>      6 days ago      ENV GOTOOLCHAIN=local                           0B        buildkit.dockerfile.v0
<missing>      6 days ago      ENV GOLANG_VERSION=1.27.4                       0B        buildkit.dockerfile.v0
<missing>      6 days ago      RUN /bin/sh -c set -eux;  apt-get update;  a…   287MB     buildkit.dockerfile.v0
<missing>      6 days ago      RUN /bin/sh -c set -eux;  apt-get update;  a…   202MB     buildkit.dockerfile.v0
<missing>      6 days ago      RUN /bin/sh -c set -eux;  apt-get update;  a…   65MB      buildkit.dockerfile.v0
<missing>      7 days ago      # debian.sh --arch 'amd64' out/ 'trixie' '@1…   134MB     debuerreotype 0.17
```

**Найбільший шар: яка інструкція, з чого складається.**

> Серед інструкцій мого Dockerfile найбільший шар дала `RUN go build -o /usr/local/bin/kpz-app .` У ньому лише 9.7 MB - сам бінарник, а 98 MB - кеш компілятора Go 

## Завдання 3. Кеш збірки

Посилання: [Dockerfile.bad](Dockerfile.bad)

**Прогноз до сценарію 3.3.**

> Змінюється лише `app/main.go`, а `go.mod` і `go.sum` ті самі, тому `WORKDIR`, `COPY app/go.mod app/go.sum ./` і `RUN go mod download` будуть `CACHED`. `COPY app/ ./` і все, що за ним виконається заново

**Прогноз до сценарію 3.4.**

> У `Dockerfile.bad` код копіюється до `go mod download`, тому після зміни `plum` на `false` змінюється вміст `COPY app/ ./`, тому з кешу буде лише `WORKDIR`, а все після виконається заново

| № | Кроки з кешу (CACHED) | Кроки виконано | Загальний час, с |
|---|---|---|---|
| 3.1 | WORKDIR | COPY go.mod go.sum, RUN go mod download, COPY app/, RUN go build, експорт | 12.2 с |
| 3.2 | Усі кроки | Експорт | 0.2 с |
| 3.3 | `[2/6] WORKDIR`, `[3/6] COPY go.mod go.sum`, `[4/6] RUN go mod download` | `[5/6] COPY app/`, `[6/6] RUN go build`, експорт | 11.3 с |
| 3.4 | `[2/5] WORKDIR` | `[3/5] COPY app/`, `[4/5] RUN go mod download`, `[5/5] RUN go build`, експорт | 11.9 с |

<details><summary>Вивід збірок</summary>

```
$ docker build --no-cache --progress=plain -t kpz-app:single .
#0 building with "desktop-linux" instance using docker driver

#1 [internal] load build definition from Dockerfile
#1 transferring dockerfile: 230B done
#1 DONE 0.0s

#2 [internal] load metadata for docker.io/library/golang:1.27
#2 DONE 0.1s

#3 [internal] load .dockerignore
#3 transferring context: 136B done
#3 DONE 0.0s

#4 [1/6] FROM docker.io/library/golang:1.27@sha256:5f1b98fa02fe396ebce2a0227a0e08309e11792915b9dd2e1f71053d7e7e6666
#4 resolve docker.io/library/golang:1.27@sha256:5f1b98fa02fe396ebce2a0227a0e08309e11792915b9dd2e1f71053d7e7e6666 0.0s done
#4 DONE 0.0s

#5 [2/6] WORKDIR /src
#5 CACHED

#6 [internal] load build context
#6 transferring context: 743B done
#6 DONE 0.0s

#7 [3/6] COPY app/go.mod app/go.sum ./
#7 DONE 0.1s

#8 [4/6] RUN go mod download
#8 DONE 0.9s

#9 [5/6] COPY app/ ./
#9 DONE 0.1s

#10 [6/6] RUN go build -o /usr/local/bin/kpz-app .
#10 DONE 7.5s

#11 exporting to image
#11 exporting layers
#11 exporting layers 2.7s done
#11 exporting manifest sha256:31ca81b432c2aabf9ad7cff933e7b826f4f148a7171a76ac1cfd6e19d72cf341 0.0s done
#11 exporting config sha256:0d00e3ea29eec569fb85efd13b1b34045514d12ffcc20a7dfe59d464df856ae6 0.0s done
#11 exporting attestation manifest sha256:bc4c6ba1f867368450d056e2e11967f322fc4c34b8f3c0365f0b04eb5b57b6e3 0.0s done
#11 exporting manifest list sha256:83549fe118021179407c475f58de5cafe5e4d152c613473f887ab652c3ff5b58
#11 exporting manifest list sha256:83549fe118021179407c475f58de5cafe5e4d152c613473f887ab652c3ff5b58 0.0s done
#11 naming to docker.io/library/kpz-app:single done
#11 unpacking to docker.io/library/kpz-app:single
#11 unpacking to docker.io/library/kpz-app:single 0.7s done
#11 DONE 3.6s
```

```
$ docker build --progress=plain -t kpz-app:single .
#0 building with "desktop-linux" instance using docker driver

#1 [internal] load build definition from Dockerfile
#1 transferring dockerfile: 230B done
#1 DONE 0.0s

#2 [internal] load metadata for docker.io/library/golang:1.27
#2 DONE 0.0s

#3 [internal] load .dockerignore
#3 transferring context: 136B done
#3 DONE 0.0s

#4 [internal] load build context
#4 DONE 0.0s

#5 [1/6] FROM docker.io/library/golang:1.27@sha256:5f1b98fa02fe396ebce2a0227a0e08309e11792915b9dd2e1f71053d7e7e6666
#5 resolve docker.io/library/golang:1.27@sha256:5f1b98fa02fe396ebce2a0227a0e08309e11792915b9dd2e1f71053d7e7e6666
#5 resolve docker.io/library/golang:1.27@sha256:5f1b98fa02fe396ebce2a0227a0e08309e11792915b9dd2e1f71053d7e7e6666 0.0s done
#5 DONE 0.0s

#4 [internal] load build context
#4 transferring context: 115B done
#4 DONE 0.0s

#6 [4/6] RUN go mod download
#6 CACHED

#7 [5/6] COPY app/ ./
#7 CACHED

#8 [2/6] WORKDIR /src
#8 CACHED

#9 [3/6] COPY app/go.mod app/go.sum ./
#9 CACHED

#10 [6/6] RUN go build -o /usr/local/bin/kpz-app .
#10 CACHED

#11 exporting to image
#11 exporting layers
#11 exporting layers done
#11 exporting manifest sha256:31ca81b432c2aabf9ad7cff933e7b826f4f148a7171a76ac1cfd6e19d72cf341 done
#11 exporting config sha256:0d00e3ea29eec569fb85efd13b1b34045514d12ffcc20a7dfe59d464df856ae6 done
#11 exporting attestation manifest sha256:849c788a88547c1f72853c14a0f22b8f9c30372029389d970ee4688edc95d1b5 0.0s done
#11 exporting manifest list sha256:0a3cd8bcb2b181918d68344acdf2a6880a89438ec42cf0646e2e1de4ea531cb9 0.0s done
#11 naming to docker.io/library/kpz-app:single
#11 naming to docker.io/library/kpz-app:single done
#11 unpacking to docker.io/library/kpz-app:single 0.0s done
#11 DONE 0.2s
```

```
$ docker build --progress=plain -t kpz-app:single .
#0 building with "desktop-linux" instance using docker driver

#1 [internal] load build definition from Dockerfile
#1 transferring dockerfile: 230B done
#1 DONE 0.0s

#2 [internal] load metadata for docker.io/library/golang:1.27
#2 DONE 0.0s

#3 [internal] load .dockerignore
#3 transferring context: 136B done
#3 DONE 0.0s

#4 [internal] load build context
#4 DONE 0.0s

#5 [1/6] FROM docker.io/library/golang:1.27@sha256:5f1b98fa02fe396ebce2a0227a0e08309e11792915b9dd2e1f71053d7e7e6666
#5 resolve docker.io/library/golang:1.27@sha256:5f1b98fa02fe396ebce2a0227a0e08309e11792915b9dd2e1f71053d7e7e6666
#5 resolve docker.io/library/golang:1.27@sha256:5f1b98fa02fe396ebce2a0227a0e08309e11792915b9dd2e1f71053d7e7e6666 0.0s done
#5 DONE 0.0s

#4 [internal] load build context
#4 transferring context: 745B done
#4 DONE 0.0s

#6 [2/6] WORKDIR /src
#6 CACHED

#7 [3/6] COPY app/go.mod app/go.sum ./
#7 CACHED

#8 [4/6] RUN go mod download
#8 CACHED

#9 [5/6] COPY app/ ./
#9 DONE 0.1s

#10 [6/6] RUN go build -o /usr/local/bin/kpz-app .
#10 DONE 7.7s

#11 exporting to image
#11 exporting layers
#11 exporting layers 2.6s done
#11 exporting manifest sha256:f50fdd7128db7a1d905c7f94c463cda7005429e6bc4f2f4fcd0f030419af7599 0.0s done
#11 exporting config sha256:2e7479547fe0fed9c383a52a62bd536557ba78ebfa6fa3958ec3d7c35077aa0d 0.0s done
#11 exporting attestation manifest sha256:f4eb8b46909b1bdec58c52f2ee8aa7c83c25ebc35bd68f65ed0d6bab9dd3469d 0.0s done
#11 exporting manifest list sha256:c40b993301809777355b0068755211f63f775be63740556bb316bc7755cf8f64
#11 exporting manifest list sha256:c40b993301809777355b0068755211f63f775be63740556bb316bc7755cf8f64 0.0s done
#11 naming to docker.io/library/kpz-app:single done
#11 unpacking to docker.io/library/kpz-app:single
#11 unpacking to docker.io/library/kpz-app:single 0.7s done
#11 DONE 3.5s
```

```
$ docker build --progress=plain -f Dockerfile.bad -t kpz-app:bad .
#0 building with "desktop-linux" instance using docker driver

#1 [internal] load build definition from Dockerfile.bad
#1 transferring dockerfile: 201B done
#1 DONE 0.0s

#2 [internal] load metadata for docker.io/library/golang:1.27
#2 DONE 0.0s

#3 [internal] load .dockerignore
#3 transferring context: 136B done
#3 DONE 0.0s

#4 [internal] load build context
#4 DONE 0.0s

#5 [1/5] FROM docker.io/library/golang:1.27@sha256:5f1b98fa02fe396ebce2a0227a0e08309e11792915b9dd2e1f71053d7e7e6666
#5 resolve docker.io/library/golang:1.27@sha256:5f1b98fa02fe396ebce2a0227a0e08309e11792915b9dd2e1f71053d7e7e6666
#5 resolve docker.io/library/golang:1.27@sha256:5f1b98fa02fe396ebce2a0227a0e08309e11792915b9dd2e1f71053d7e7e6666 0.0s done
#5 DONE 0.0s

#4 [internal] load build context
#4 transferring context: 745B done
#4 DONE 0.0s

#6 [2/5] WORKDIR /src
#6 CACHED

#7 [3/5] COPY app/ ./
#7 DONE 0.1s

#8 [4/5] RUN go mod download
#8 DONE 0.7s

#9 [5/5] RUN go build -o /usr/local/bin/kpz-app .
#9 DONE 7.5s

#10 exporting to image
#10 exporting layers
#10 exporting layers 2.7s done
#10 exporting manifest sha256:e7801041efc1929e73eb7d39f1bec91e2e959e309b1b7fcd8508f7f4a219038b 0.0s done
#10 exporting config sha256:7ba373a7a9b169f38b36936c8c56ab3a4ece252debd8a8bbdce10600a0083b36 0.0s done
#10 exporting attestation manifest sha256:a3b4816ee75485ffcbaea127f2700cead40e7bd15695e1f40ada41cff4388779 0.0s done
#10 exporting manifest list sha256:25de62e0ac5dcd1dcc32b7576040ccd6fe20d2c889f86d6c4f62a8ffd6fa8b84
#10 exporting manifest list sha256:25de62e0ac5dcd1dcc32b7576040ccd6fe20d2c889f86d6c4f62a8ffd6fa8b84 0.0s done
#10 naming to docker.io/library/kpz-app:bad done
#10 unpacking to docker.io/library/kpz-app:bad
#10 unpacking to docker.io/library/kpz-app:bad 0.7s done
#10 DONE 3.6s
```

</details>

**Порівняння прогнозу з результатом. Чим пояснюється різниця 3.3 і 3.4.**

> Обидва прогнози збіглися з результатом. Ключ кешу кожного кроку залежить від попереднього шару і від самої інструкції, а для COPY ще й від контрольних сум файлів, які копіюються. У 3.3 файли `go.mod`, `go.sum` не змінились, тому кеш спрацював аж до `COPY app/ ./` У 3.4 перший крок зі зміненими файлами - `COPY app/ ./`, і після нього інвалідуються всі кроки.

## Завдання 4. Багатоетапна збірка

Посилання: [Dockerfile.multi](Dockerfile.multi)

```
$ docker run -d --name app -p 8080:5179 -e KPZ_CHARLIE=091725af kpz-app:multi
7f915c977c94fd6b8c12330d5a059009044fb46b787b26b3bb98beb61f5d6108

$ curl -s http://localhost:8080/
{"hostname":"7f915c977c94","plum":false,"token":"091725af","version":2}
```

```
$ docker image ls kpz-app
IMAGE            ID             DISK USAGE   CONTENT SIZE   EXTRA
kpz-app:bad      25de62e0ac5d       1.45GB          347MB        
kpz-app:multi    c64bf94847a5       21.9MB         6.58MB        
kpz-app:single   c40b99330180       1.45GB          347MB  
```

```
$ docker history kpz-app:multi
IMAGE          CREATED         CREATED BY                                      SIZE      COMMENT
c64bf94847a5   2 minutes ago   CMD ["/usr/local/bin/kpz-app"]                  0B        buildkit.dockerfile.v0
<missing>      2 minutes ago   EXPOSE [5179/tcp]                               0B        buildkit.dockerfile.v0
<missing>      2 minutes ago   USER nobody                                     0B        buildkit.dockerfile.v0
<missing>      2 minutes ago   COPY /out/kpz-app /usr/local/bin/kpz-app # b…   6.87MB    buildkit.dockerfile.v0
<missing>      7 months ago    CMD ["/bin/sh"]                                 0B        buildkit.dockerfile.v0
<missing>      7 months ago    ADD alpine-minirootfs-3.20.10-x86_64.tar.gz …   8.47MB    buildkit.dockerfile.v0
```

| Образ | Базовий образ | Розмір |
|---|---|---|
| single | golang:1.27 | 1.45GB |
| multi | alpine:3.20 | 21.9MB |

**Що є в single і відсутнє в multi (кожен пункт з підтвердженням).**

| № | Що | Як перевірено |
|---|---|---|
| 1 | Go Toolchain | `docker run --rm kpz-app:single go version` - go1.27.4; `docker run --rm kpz-app:multi go version` - `exec: "go": executable file not found in $PATH` |
| 2 | Вихідний код | `docker run --rm kpz-app:single ls /src` - `go.mod go.sum main.go`; `docker run --rm kpz-app:multi ls /src` - `ls: /src: No such file or directory` |
| 3 | Кеші залежностей та компілятора | `docker run --rm kpz-app:single du -hs /go/pkg/mod` - `924K /go/pkg/mod`, `docker run --rm kpz-app:single du -hs /root/.cache/go-build` - `98M /root/.cache/go-build`; `docker run --rm kpz-app:multi du -hs /go/pkg/mod` - `du: /go/pkg/mod: No such file or directory`, `docker run --user root --rm kpz-app:multi du -hs /root/.cache/go-build` - `du: /root/.cache/go-build: No such file or directory` |

## Завдання 5. Ліміт пам'яті

Ліміт: 80 МБ

| N, МБ | Код завершення |
|---|---|
| ліміт / 2 = 40 | 0 |
| ліміт × 2 = 160 | 137 |

```
$ docker run --memory=80m --memory-swap=80m --name oom python:3.12-slim python -c "b = b'x' * (160*1024*1024)"; echo $?
137
$ docker inspect -f 'OOMKilled={{.State.OOMKilled}} Exit={{.State.ExitCode}}' oom
OOMKilled=true Exit=137
```

Пошук максимального N:


| Спроба | N, МБ | Код завершення |
|---|---|---|
| 1 | 100 | 137 |
| 2 | 70 | 0 |
| 3 | 85 | 137 |
| 4 | 77 | 137 |
| 5 | 73 | 0 |
| 6 | 75 | 0 |
| 7 | 76 | 137 |
| 8–10 | 75 | 0, 0, 0 |
| 11–13 | 76 | 137, 137, 137 |

<details><summary>Вивід спроб</summary>

```
$ docker run --rm --memory=80m --memory-swap=80m python:3.12-slim python -c "b = b'x' * (100*1024*1024)"; echo $?
137
$ docker run --rm --memory=80m --memory-swap=80m python:3.12-slim python -c "b = b'x' * (70*1024*1024)"; echo $?
0
$ docker run --rm --memory=80m --memory-swap=80m python:3.12-slim python -c "b = b'x' * (85*1024*1024)"; echo $?
137
$ docker run --rm --memory=80m --memory-swap=80m python:3.12-slim python -c "b = b'x' * (77*1024*1024)"; echo $?
137
$ docker run --rm --memory=80m --memory-swap=80m python:3.12-slim python -c "b = b'x' * (73*1024*1024)"; echo $?
0
$ docker run --rm --memory=80m --memory-swap=80m python:3.12-slim python -c "b = b'x' * (75*1024*1024)"; echo $?
0
$ docker run --rm --memory=80m --memory-swap=80m python:3.12-slim python -c "b = b'x' * (76*1024*1024)"; echo $?
137
$ docker run --rm --memory=80m --memory-swap=80m python:3.12-slim python -c "b = b'x' * (75*1024*1024)"; echo $?
0
$ docker run --rm --memory=80m --memory-swap=80m python:3.12-slim python -c "b = b'x' * (75*1024*1024)"; echo $?
0
$ docker run --rm --memory=80m --memory-swap=80m python:3.12-slim python -c "b = b'x' * (75*1024*1024)"; echo $?
0
$ docker run --rm --memory=80m --memory-swap=80m python:3.12-slim python -c "b = b'x' * (76*1024*1024)"; echo $?
137
$ docker run --rm --memory=80m --memory-swap=80m python:3.12-slim python -c "b = b'x' * (76*1024*1024)"; echo $?
137
$ docker run --rm --memory=80m --memory-swap=80m python:3.12-slim python -c "b = b'x' * (76*1024*1024)"; echo $?
137
```

</details>

Максимальне N, що завершується з кодом 0: 75 МБ

**Що означає код завершення і як його отримано.**

> 0 - Python виконав рядок і завершився сам. 137 = 128 + 9: процес убито сигналом 9 (SIGKILL). `--memory=80m` записує 80 MiB у `memory.max` cgroup контейнера. Коли Python торкається сторінок понад ліміт, ядро намагається звільнити пам'ять cgroup, не може, і OOM killer цієї cgroup надсилає SIGKILL. `docker run` без `-d` повертає код завершення контейнера як свій, тому його видно в `echo $?`.

**Чому максимальне N менше за ліміт, на що витрачається різниця.**

> Ліміт пам'яті враховує не лише виділений масив байтів, а й пам'ять інтерпретатора Python, його структур даних та інші витрати пам'яті, які враховує cgroup.

## Завдання 6. PID 1 і сигнали

**Прогноз часу зупинки.**

| Конфігурація | Прогноз, с |
|---|---|
| А. exec-форма | 0.5 |
| Б. через shell | 0.5 |
| В. з `--init` | 0.5    |

| Конфігурація | Дерево процесів (`docker top`) | Час зупинки, с | Код завершення |
|---|---|---|---|
| А | `19262` (ppid 19238) `/usr/local/bin/kpz-app` | 0.52 | 143 |
| Б | `19369` (ppid 19344) `sh -c /usr/local/bin/kpz-app` - `19383` (ppid 19369) `/usr/local/bin/kpz-app` | 3.54 | 137 |
| В | `19480` (ppid 19456) `/sbin/docker-init -- /usr/local/bin/kpz-app` - `19494` (ppid 19480) `/usr/local/bin/kpz-app` | 0.50 | 143 |

**Пояснення результату А.**

> Go Runtime ставить власний обробник на майже всі сигнали. Застосунок не викликав `signal.Notify`, і для SIGTERM рантайм Go виконує `dieFromSignal`, в якому при PID 1 виконується `exit(128 + sig)`

**Пояснення результату Б.**

> `sh` працює як PID 1, ігнорує SIGTERM та не пересилає його застосунку. Docker примусово зупиняє контейнер через SIGKILL, тому код завершення - 137 (128 + 9).

**Пояснення результату В.**

> З `--init` PID 1 - `docker-init` (tini 0.19.0) отримує SIGTERM і пересилає його `kpz-app`. Застосунок завершується, а `docker-init` повертає код 143 (128 + 15).

## Завдання 7. Публікація в registry

| | |
|---|---|
| Коміт | 28566c2 |
| Образ | `ghcr.io/inotsleep/kpz-app:28566c2` |
| Дайджест | c64bf94847a5e5ba8ad383d7874cd1100f388ef450fa348c221d8ac731af6f3f |
| Посилання на пакет | https://github.com/users/INotSleep/packages/container/package/kpz-app |

```
$ docker push ghcr.io/inotsleep/kpz-app:$TAG
The push refers to repository [ghcr.io/inotsleep/kpz-app]
1c854f3f69c3: Pushed 
44136fa355b3: Already exists 
893eaf84ef3c: Pushed 
25f1d6b1951a: Layer already exists 
28566c2: digest: sha256:c64bf94847a5e5ba8ad383d7874cd1100f388ef450fa348c221d8ac731af6f3f size: 855
```

| Публікація `demo` | Дайджест |
|---|---|
| перша | sha256:c64bf94847a5e5ba8ad383d7874cd1100f388ef450fa348c221d8ac731af6f3f |
| друга | sha256:2e227665a633b93c27166da88329c70cc5281edc79977429a3710738d32e331c |

```
$ docker pull ghcr.io/inotsleep/kpz-app@sha256:c64bf94847a5e5ba8ad383d7874cd1100f388ef450fa348c221d8ac731af6f3f
ghcr.io/inotsleep/kpz-app@sha256:c64bf94847a5e5ba8ad383d7874cd1100f388ef450fa348c221d8ac731af6f3f: Pulling from inotsleep/kpz-app
Digest: sha256:c64bf94847a5e5ba8ad383d7874cd1100f388ef450fa348c221d8ac731af6f3f
Status: Image is up to date for ghcr.io/inotsleep/kpz-app@sha256:c64bf94847a5e5ba8ad383d7874cd1100f388ef450fa348c221d8ac731af6f3f
ghcr.io/inotsleep/kpz-app@sha256:c64bf94847a5e5ba8ad383d7874cd1100f388ef450fa348c221d8ac731af6f3f
```

**Що отримає користувач за тегом demo і чому таке розгортання не відтворюване.**

> Тег у реєстрі - це змінне посилання на маніфест. Після другого `docker push` тег `demo` у GHCR вказує на `sha256:2e227665a633b93c27166da88329c70cc5281edc79977429a3710738d32e331c`, а перша версія `c64bf94847a5e5ba8ad383d7874cd1100f388ef450fa348c221d8ac731af6f3f` лишилась тільки з тегом `28566c2`, тому `docker pull ghcr.io/inotsleep/kpz-app:demo` зараз дасть `sha256:2e227665a633b93c27166da88329c70cc5281edc79977429a3710738d32e331c`. 
>
> Таке розгортання не є відтворюваним, оскільки тег можна перезаписати, і та сама команда `docker pull` у різний час може завантажити різні образи. Використання дайджесту замість тегу дозволяє завантажувати конкретну версію образу.

---

## Питання, яке лишилось без відповіді

| | |
|---|---|
| Питання | Чому в збірці з `--no-cache` крок `WORKDIR /src` позначено `CACHED`, хоча `COPY` і `RUN` у тій самій збірці виконуються заново? |
| До якого рядка звіту прив'язане | Завдання 3, таблиця, рядок 3.1 (`#5 [2/6] WORKDIR /src` → `#5 CACHED` у виводі 3.1) |
| Що зроблено, щоб відповісти | Перевірив, чи це не залишок попередніх збірок: зібрав Dockerfile з унікальним `WORKDIR /never-seen-463628545` двічі з `--no-cache`. Перша збірка: `WORKDIR` — `DONE 0.1s`; друга: `WORKDIR` — `CACHED`, а `RUN` в обох виконався. Тобто `--no-cache` не впливає на результат `WORKDIR`, якщо такий самий крок уже колись виконувався на тому ж базовому образі. Довідка `docker build --help` описує `--no-cache` лише як «Do not use cache when building the image». |
| Де зупинились | Гіпотеза: BuildKit перетворює `WORKDIR` на окрему файлову операцію `mkdir`, а прапорець ігнорування кешу додається тільки до `RUN`/`COPY`. У вихідному коді BuildKit (перетворення Dockerfile в LLB) це не перевіряв і в документації підтвердження не знайшов. |


## Декларація використання ШІ

| Завдання | ШІ використовувався (так / ні) | Інструмент | Для чого |
|---|---|---|---|
| 0–1 | ні | | |
| 2 | ні | | |
| 3 | так | Claude Opus 5.5 | Пошук інформації щодо кешування кроку WORKDIR та асистування з цією проблемою |
| 4 | ні | | |
| 5 | ні | | |
| 6 | ні | | |
| 7 | ні | | |
| Текст звіту | так | Claude Opus 5.5 | Об'єднання зібраної інформації та результатів експериментів у розділ "Питання, яке лишилось без відповіді" |
