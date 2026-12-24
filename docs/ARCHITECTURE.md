# Arquitectura de Remi

> Documento de diseño: qué decisiones se tomaron, por qué, y qué se descartó.
> Pensado para quien quiera entender el proyecto a fondo (o evaluar el criterio
> de ingeniería detrás). El "cómo usarlo" está en el [README](../README.md).

## TL;DR

Remi es un servicio de recordatorios personales construido como **un solo
binario estático**: un servidor **Go** que sirve la API, la web **Vue 3**
embebida con `go:embed` y un **scheduler** que corre cada minuto. Persistencia
en **SQLite** (un archivo, driver en Go puro). Sin cron externo, sin colas, sin
proceso aparte para el front. Un solo usuario, a propósito.

```mermaid
flowchart LR
    subgraph bin["binario remi (un proceso)"]
        HTTP["net/http<br/>/api/* + web embebida"]
        SCH["scheduler<br/>cada minuto"]
        CH["canales<br/>Telegram · SMTP · CallMeBot"]
        HTTP --> DB[("remi.db<br/>SQLite WAL")]
        SCH --> DB
        SCH --> CH
        HTTP -->|Enviar ahora / Probar| CH
    end
    Browser["navegador"] -->|HTTPS vía Caddy| HTTP
    CH --> TG["Telegram"]
    CH --> SMTP["servidor SMTP"]
    CH --> WA["CallMeBot → WhatsApp"]
```

## Por qué este stack

La meta es **operación trivial en un VPS pequeño** que ya corre otras cosas.

| Capa | Elección | Razón |
|---|---|---|
| Servidor | Go 1.27, `net/http` de la stdlib | Binario estático de ~12 MB; ~25 MB de RSS medidos tras servir la web y correr el scheduler. El enrutador de la stdlib ya soporta `GET /api/reminders/{id}`: no hace falta framework. |
| Base de datos | SQLite con `modernc.org/sqlite` | Go puro, sin CGO: compila estático y corre en `scratch`. Backup = copiar un archivo. Cuesta algo más de memoria que el SQLite en C (`mattn/go-sqlite3`); se acepta a cambio de builds sin toolchain de C. |
| Scheduler | goroutine + `time.After` hasta el siguiente minuto | Ni cron ni colas. Ver [el motor](#el-motor-de-avisos). |
| Front | Vue 3 + Vite + Naive UI, TypeScript estricto | Componentes de librería (calendario, pickers, modales) con tema claro/oscuro y locale `es`. |
| Tipografía | Dosis 700/800 vía `@fontsource` | Autoalojada en el binario: la app no llama a Google Fonts. |

### Lo que se descartó (y por qué)

- **Rust (como mi otro proyecto, Dueo).** Es lo más ligero, pero para una app de
  este tamaño Go da casi el mismo footprint con mucho menos costo de cambio.
- **Python/Flask, Bun/Node.** Funcionaban, pero 3–4× más RAM y una imagen mayor
  por un runtime que no aporta nada aquí.
- **PrimeVue 5.** Desde la v5 exige una clave de licencia (gratuita para
  individuos, pero con renovación anual y aviso en pantalla si falta). Naive UI
  es MIT y cubre lo mismo.
- **FullCalendar / HTML a mano.** El calendario de Naive basta para una vista
  mensual y mantiene una sola librería de UI.

## Mapa del código

```
remi-server/
  main.go        arranque, http.Server con timeouts, apagado ordenado, auth, healthcheck
  api.go         handlers REST; errores 4xx en español, 5xx genéricos (el detalle va al log)
  scheduler.go   bucle por minuto, reclamo + envío, poda del historial
  schedule.go    recurrencias, avisos del día, ventana de gracia (funciones puras)
  kinds.go       catálogo de tipos + Compose(): de campos a mensaje
  notify.go      Telegram, SMTP, CallMeBot; redacción de secretos en errores
  store.go       SQLite: migraciones, recordatorios, registro de envíos, ajustes
  *_test.go      tests de reglas, almacenamiento y API (httptest)
remi-web/src/
  api.ts types.ts   cliente tipado (fetch nativo) que espeja el JSON del servidor
  store.ts          estado compartido mínimo (reactive, sin Pinia)
  theme.ts app.css  tokens del design system, tema Naive claro/oscuro, glass
  components/       Header, Calendar, Today, ReminderList, ReminderModal, Settings
```

## El motor de avisos

Las reglas viven en funciones puras sobre fechas civiles, lo que las hace
fáciles de testear sin reloj real.

1. **¿Ocurre el evento el día D?** (`OccursOn`) — una vez, diario, semanal con
   días elegidos, mensual, anual. Nunca antes de la fecha de inicio; la fecha
   de fin es inclusiva. El día 31 cae el último día del mes y el 29-feb cae el
   28 en años no bisiestos.
2. **¿Qué se avisa hoy?** (`Notices`) — el evento de hoy o un aviso anticipado
   (`before = [7, 1, 0]`). Como máximo uno por recordatorio y día: gana la
   antelación mayor.
3. **¿A qué horas?** (`Slots`) — cada hora del recordatorio es un aviso
   independiente (un medicamento a las 08:00, 16:00 y 24:00).
4. **¿Ya toca?** (`Due`) — la hora llegó y no pasó más de la **ventana de
   gracia** (1 h).

Las fechas se manejan como medianoche UTC aunque representen días locales:
sumar días a un `time.Time` en una zona con horario de verano puede saltar o
repetir horas; con fechas civiles en UTC, `AddDate(0, 0, 1)` siempre es "mañana".

### Exactamente una vez… o como mucho una vez

El scheduler **reclama** cada aviso antes de enviarlo:

```sql
INSERT OR IGNORE INTO sent (reminder_id, date, time, ...) VALUES (?, ?, ?, ...)
```

Si la fila ya existía, no envía. La clave primaria `(reminder_id, date, time)`
hace que reinicios, dos ticks en el mismo minuto o un despliegue a mitad de
envío **nunca dupliquen un mensaje**.

El costo es deliberado: si Telegram falla, ese aviso **no se reintenta**. Se
eligió *at-most-once* sobre *at-least-once* porque para recordatorios personales
un duplicado molesta más que un fallo puntual, y el fallo queda visible en el
panel Hoy ("falló: telegram"). Reintentos con backoff están en las decisiones
diferidas.

### La ventana de gracia

Sin ventana, dos casos se comportan mal:

- El servidor estuvo apagado de 07:50 a 08:20 → el aviso de las 08:00 **se
  perdería**. Con gracia de 1 h sale a las 08:20.
- Creas a las 15:00 un recordatorio diario para las 08:00 → sin límite
  **saldría de inmediato**, lo cual sorprende. Con gracia no sale hasta mañana.

El panel Hoy muestra ese estado ("No se envió") calculado **en el servidor**,
que es quien conoce la ventana; la UI solo pone la etiqueta.

## Mensajes: plantillas en un solo lugar

El usuario no escribe mensajes: elige un tipo y llena campos. `Compose()` arma el
texto ("💸 Alex, no olvides pagar tu internet mañana ($450).") y calcula
edades y años a partir del año de la fecha de inicio.

La vista previa del formulario **no reimplementa las plantillas en TypeScript**:
llama a `POST /api/preview`, que corre el mismo `Compose()` sobre el borrador sin
guardarlo. Una sola fuente de verdad para el texto, y el catálogo de tipos
(etiquetas, campos, sugerencias) también viene del servidor en `/api/config`:
agregar un tipo no toca el front.

## Datos

- **Migraciones versionadas** con `PRAGMA user_version`: cada migración corre en
  una transacción junto con el cambio de versión. Nunca se edita una aplicada.
- **WAL + `busy_timeout` + una sola conexión.** Un usuario no necesita
  concurrencia de escritura; serializar evita `SQLITE_BUSY` entre el scheduler y
  los handlers.
- **Listas como JSON en columnas TEXT** (horas, días, canales). Son pequeñas,
  siempre se leen con su recordatorio y nunca se consultan por dentro: tablas
  hijas solo añadirían joins.
- **`ON DELETE CASCADE`** del historial de envíos, y poda diaria de lo que tenga
  más de 90 días.

## Frontend: decisiones de UI

- **Kawaii + glassmorphism, claro y oscuro.** Tokens en `app.css` y overrides de
  Naive en `theme.ts`, ambos desde el design system del proyecto.
- **Contraste AA medido, no supuesto.** El morado de marca `#A855F7` con texto
  blanco da 3,96:1; en claro los botones usan `#9333EA` (5,38:1) y en oscuro el
  morado de marca con texto oscuro (4,54:1). La lavanda, que en claro funciona
  de fondo, en oscuro lavaba el texto: los fondos de burbujas y hover son tokens
  por tema.
- **Accesibilidad del vidrio:** superficies opacas con
  `prefers-reduced-transparency` o sin soporte de `backdrop-filter`; sin
  animaciones con `prefers-reduced-motion`; blur menor en móvil.
- **Un bug de build que vale contar:** el minificador CSS fusionaba
  `backdrop-filter` y `-webkit-backdrop-filter` y conservaba **solo el último**,
  que era el prefijado; Chrome actual ignora el prefijo, así que el vidrio
  nunca se aplicaba. Se detectó leyendo el estilo computado en un Chrome
  headless (no a ojo) y se corrigió poniendo el prefijado primero.
- **Sin Pinia ni router.** Una pantalla y cuatro listas: un `reactive()`
  compartido basta.
- **Íconos Phosphor *duotone*** en la web; los emojis quedan solo en los
  mensajes enviados, porque Telegram/email/WhatsApp no pintan íconos. Se
  importan uno a uno (tree-shaking).
- **Un bundle de ~210 KB gzip**, casi todo Naive UI. Para una app de una
  pantalla que se carga una vez, partirlo no aporta.

## Seguridad

- **Login propio con sesión sin estado** (`auth.go`). Empezó como Basic Auth y
  se cambió: el diálogo del navegador no tiene "salir", no se ve como la app y
  en el móvil se olvida.
  - Cookie `expira.firma` con HMAC-SHA256. La clave sale de un secreto
    aleatorio guardado en `settings` **y** de la contraseña: cambiar
    `REMI_PASSWORD` invalida todas las sesiones, sin tabla de sesiones.
  - Trade-off: "Salir" borra la cookie, pero no revoca una copia robada antes
    de que expire (30 días). Con un solo usuario detrás de HTTPS es aceptable;
    la revocación total es cambiar la contraseña.
  - `HttpOnly`, `SameSite=Strict` (cubre CSRF: la API solo se llama desde el
    mismo sitio) y `Secure` cuando llega por HTTPS (`X-Forwarded-Proto`).
  - Tras 5 fallos seguidos, 429 durante un minuto. Es global a propósito:
    detrás de Caddy todas las peticiones traen la IP del proxy.
  - La web estática es pública (no tiene datos) para poder pintar el login;
    se protege `/api/*`. Sin contraseña, el servidor lo avisa en el log.
- **Secretos fuera de los errores.** Telegram lleva el token en la ruta y
  CallMeBot la API key en el query; los errores de `net/http` incluyen la URL y
  terminarían en el log, la base y la UI. `redact()` los quita y hay un test
  que lo garantiza.
- **5xx sin detalles** hacia el cliente; el error real va al log.
- **Límites:** cuerpo JSON de 64 KB máximo, longitudes de campos, rangos del
  calendario de 400 días, timeouts de lectura/escritura del servidor.
- **Cabeceras:** `nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy`.
- **Contenedor:** imagen `scratch` (sin shell), usuario sin privilegios, puerto
  publicado solo en `127.0.0.1`.

## Distribución

- **Dockerfile en tres etapas:** Node construye la web → Go la embebe y compila
  con `CGO_ENABLED=0` → `scratch` con el binario y los certificados CA.
- **Zona horaria:** `scratch` no trae zoneinfo; se embebe con `time/tzdata` y
  se elige con `TZ`.
- **HEALTHCHECK sin curl:** el propio binario tiene el subcomando
  `remi healthcheck`.
- **Volumen con nombre, no bind mount:** el contenedor corre sin root, y una
  carpeta `./data` creada por Docker quedaría de root y sin permisos de
  escritura. El volumen se inicializa con el `/data` de la imagen, que ya
  pertenece al usuario.
- **Apagado ordenado:** `SIGTERM` (lo que envía `docker stop`) detiene el
  scheduler y drena las peticiones en curso.

## Pruebas

- **Reglas** (`schedule_test.go`): cada recurrencia, meses cortos, bisiestos,
  fecha de fin, ventana de gracia, antelación y "uno por día", y cada plantilla
  de mensaje con su texto exacto.
- **Almacenamiento** (`store_test.go`): migraciones idempotentes, ida y vuelta,
  reclamo único de un aviso, borrado en cascada, validación.
- **API** (`api_test.go`, `httptest`): ciclo de vida, 400/404, auth, estado de
  los avisos de hoy, redacción de secretos.
- **De punta a punta, a mano antes de publicar:** binario real con un token de
  Telegram falso; el scheduler procesó el aviso del minuto, registró
  `falló: telegram` y el token no apareció en el log.

CI corre `gofmt`, `go vet`, `go test -race`, `vue-tsc` + build, y construye la
imagen Docker.

## Decisiones diferidas (a propósito)

- **Varios usuarios.** Es una herramienta personal; multiusuario implica
  sesiones, aislamiento por usuario y canales por persona (Dueo ya lo resuelve
  así, y se puede portar si hace falta).
- **Reintentos con backoff** de envíos fallidos (ver *at-most-once*).
- **Respuestas desde Telegram** ("Sí, ya" / "en 1 h") con webhook del bot.
- **Push del navegador** (service worker + Web Push).
- **CSP estricta:** Naive UI inyecta estilos en línea, así que exigiría
  `style-src 'unsafe-inline'` o nonces; se dejó para cuando haya contenido de
  terceros que lo justifique.
- **i18n:** la UI y los mensajes están en español.
