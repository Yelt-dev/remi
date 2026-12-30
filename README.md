<div align="center">

<img src="remi-web/public/logo-192.png" alt="Remi" width="120" />

# Remi

**Tu asistente de recordatorios autoalojado: te escribe por Telegram, correo o WhatsApp para que no se te olvide nada.**

Lo configuras una vez —qué es, cuándo y hasta cuándo— y Remi redacta el mensaje con tu nombre.

`Go` · `SQLite` · `Vue 3 + Naive UI` · **un solo binario de ~12 MB**

![License: MIT](https://img.shields.io/badge/license-MIT-a855f7.svg)
![Go](https://img.shields.io/badge/Go-1.27-00ADD8.svg)
![Vue 3](https://img.shields.io/badge/Vue-3-42b883.svg)

[Arquitectura y decisiones →](docs/ARCHITECTURE.md) · [Arrancar](#arrancar-con-docker) · [Desarrollo](#desarrollo)

</div>

---

> 💊 Alex, ¿ya tomaste tu Ibuprofeno?
> 💸 Alex, no olvides pagar tu internet mañana ($450).
> 💪 Alex, ¿ya entrenaste pecho y tríceps hoy?
> 🎂 Alex, hoy es el cumpleaños de mamá, cumple 62. ¡No olvides felicitarle!

En el año se juntan muchos pendientes pequeños: pagos, cumpleaños, una pastilla
durante tres semanas, sacar la basura martes y jueves. Ninguno es difícil; el
problema es acordarse a tiempo. Remi no te pide abrir nada: **te escribe** en
el canal donde ya estás, a la hora que toca.

![Remi en modo claro](docs/screenshots/claro.png)

## Características

- **Tipos de recordatorio** — tarea, ejercicio, medicamento, llamada, pago,
  cumpleaños, aniversario, ahorro u otro. Eliges el tipo, llenas uno o dos
  campos y **Remi redacta el mensaje**, con vista previa en vivo.
- **Configurar una vez** — una vez, diario, ciertos días de la semana, mensual o
  anual; con **fecha de fin opcional** (un tratamiento de 21 días deja de
  avisar solo) y **varias horas** por recordatorio.
- **Avisos anticipados** — "mañana", "en 7 días" para pagos y fechas especiales.
  Calcula la edad en cumpleaños y los años en aniversarios.
- **Canales** — Telegram (chat, grupo o un tema del grupo), email (SMTP) y
  WhatsApp (CallMeBot), por recordatorio.
- **Web** — calendario mensual (los días llenos abren la lista completa),
  panel de hoy con el estado de cada envío, paneles laterales que se contraen
  para dar todo el ancho al calendario, modo claro y oscuro, glassmorphism.
  Pensada también para el celular.
- **Entrega exactamente una vez** — si el servidor se reinicia, nada se duplica;
  si estuvo apagado, lo atrasado sale hasta 1 h tarde.
- **Autoalojado y ligero** — un binario estático, SQLite en un archivo,
  ~25 MB de RAM. Imagen Docker `scratch`, sin root.

<table>
  <tr>
    <td><img src="docs/screenshots/oscuro.png" alt="Modo oscuro con los paneles laterales contraídos" /></td>
    <td width="28%"><img src="docs/screenshots/movil.png" alt="En el celular" /></td>
  </tr>
</table>

<table>
  <tr>
    <td width="50%"><img src="docs/screenshots/formulario.png" alt="Formulario con vista previa" /></td>
    <td width="50%"><img src="docs/screenshots/login.png" alt="Pantalla de login" /></td>
  </tr>
</table>

## Arrancar con Docker

```bash
git clone https://github.com/Yelt-dev/remi.git && cd remi
cp .env.example .env        # contraseña, zona horaria y los canales que uses
docker compose up -d --build
```

Abre `http://localhost:8000`, ve a **Ajustes** para poner tu nombre y pulsa
**Probar canales**: deberías recibir un mensaje en cada canal configurado.

El contenedor escucha solo en `127.0.0.1`. Para entrar desde fuera, ponlo detrás
de un proxy con HTTPS (la cookie de sesión se marca `Secure` detrás de él). Con
[Caddy](https://caddyserver.com):

```caddy
remi.tudominio.com {
	encode zstd gzip
	reverse_proxy 127.0.0.1:8000
}
```

## Configuración

Todo por variables de entorno (`.env`). Un canal se activa cuando su variable
principal tiene valor; el resto de canales simplemente no aparece como disponible.

| Variable | Para qué |
|---|---|
| `TZ` | Zona horaria de las horas de los recordatorios (p. ej. `America/Mexico_City`) |
| `REMI_PASSWORD` | Contraseña de la pantalla de login. Sin ella la web queda abierta (solo para local) |
| `REMI_TELEGRAM_BOT_TOKEN`, `REMI_TELEGRAM_CHAT_ID` | Telegram: bot de @BotFather y tu chat (o grupo) |
| `REMI_TELEGRAM_THREAD_ID` | Opcional: tema del grupo donde publicar |
| `REMI_SMTP_HOST`, `REMI_SMTP_PORT`, `REMI_SMTP_USER`, `REMI_SMTP_PASS`, `REMI_SMTP_FROM`, `REMI_EMAIL_TO` | Email. 587 = STARTTLS, 465 = TLS directo |
| `REMI_CALLMEBOT_PHONE`, `REMI_CALLMEBOT_APIKEY` | WhatsApp vía [CallMeBot](https://www.callmebot.com/blog/free-api-whatsapp-messages/) |
| `REMI_PORT`, `REMI_DB_PATH` | Puerto (8000) y ruta de la base (`/data/remi.db` en Docker) |

`.env.example` explica cómo obtener cada valor.

## Copias de seguridad

Todo vive en un archivo SQLite dentro del volumen `remi-data`:

```bash
docker compose cp remi:/data/remi.db ./remi-backup.db
```

## Actualizar

```bash
git pull && docker compose up -d --build
```

Las migraciones de la base se aplican solas al arrancar.

## Desarrollo

Requisitos: Go 1.27+, Node 24 con corepack (pnpm).

```bash
# servidor (API + scheduler) en :8000
cd remi-server && go run .

# web con recarga en caliente en :5173 (proxy de /api a :8000)
cd remi-web && pnpm install && pnpm dev
```

```bash
cd remi-server && go vet ./... && go test -race ./...   # tests del backend
cd remi-web && pnpm build                               # vue-tsc estricto + build
```

Compilar el binario con la web embebida:

```bash
cd remi-web && pnpm build          # genera remi-server/web/
cd ../remi-server && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o remi .
```

Cómo contribuir: [CONTRIBUTING.md](CONTRIBUTING.md).

## Arquitectura

Por qué Go y no Rust, cómo se garantiza que un aviso no se envíe dos veces, por
qué las plantillas viven en el servidor y qué se dejó fuera a propósito:
[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Licencia

[MIT](LICENSE) © 2026 Yeltsin López
