# Contribuir a Remi

Gracias por el interés. Remi es pequeño a propósito: antes de una función grande,
abre un issue para conversarla.

## Ramas (trunk-based)

- `master` siempre está desplegable.
- Trabaja en ramas cortas desde `master`: `feature/…`, `fix/…`, `docs/…`,
  `chore/…`, en kebab-case (`feature/telegram-buttons`).
- Abre un Pull Request hacia `master`. La CI debe estar en verde.

## Commits: Conventional Commits

```
feat: avisar N días antes en aniversarios
fix(scheduler): no enviar avisos de recordatorios pausados
docs: explicar la ventana de gracia
```

Tipos habituales: `feat`, `fix`, `docs`, `refactor`, `test`, `chore`, `ci`.

## Convenciones del código

- **Comentarios en inglés**; textos que ve el usuario (UI, mensajes, errores de
  la API) en español.
- Comenta el **porqué** no obvio, no lo que la línea ya dice.
- Backend: `gofmt`, sin dependencias nuevas salvo que lo justifiquen. Las reglas
  de fechas van en funciones puras con su test.
- Frontend: TypeScript estricto, componentes de Naive UI antes que controles a
  mano, colores y radios desde los tokens de `app.css`/`theme.ts`.
- ¿Un tipo de recordatorio nuevo? Entrada en `Kinds`, casos en `Title()` y
  `Compose()`, y un caso en `TestCompose`. La web no se toca.
- ¿Un cambio de esquema? Agrega una migración nueva en `store.go`; nunca
  edites una existente.

## Antes de abrir el PR

```bash
cd remi-server && gofmt -l . && go vet ./... && go test -race ./...
cd remi-web && pnpm build
```

Si tocaste la UI, revísala en claro, oscuro y a 390 px de ancho.
