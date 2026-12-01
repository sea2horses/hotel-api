# API Bruma del Pacífico

Backend en **Go + Gin + PostgreSQL** para el sitio <https://stemt323.github.io/ProyectoHotelero/>.
Los datos y los nombres de campo son los mismos que usa el sitio, así se conecta sin adaptar nada.

## Arrancar

```bash
createdb hotel                      # o: psql -c 'create database hotel'
cp .env-example .env                # y ajusta DATABASE_URL, ADMIN_TOKEN, etc.
go run .                            # lee .env, crea las tablas y carga el contenido solo
```

Variables: ver `.env-example` (`DATABASE_URL`, `PORT`, `CORS_ORIGINS`, `ADMIN_TOKEN`, `GIN_MODE`).
Las variables del sistema tienen prioridad sobre el `.env`.
Pruebas: `go test ./...`

## Endpoints

| Método | Ruta | Para qué |
|---|---|---|
| GET | `/health` | Estado + ping a la BD |
| GET | `/api/contenido` | **Mismo JSON que `contenido.json`** (hotel, rooms, services, offers) |
| GET | `/api/hotel` · `/api/habitaciones` · `/api/habitaciones/:id` · `/api/servicios` · `/api/ofertas` | Partes sueltas |
| GET | `/api/disponibilidad?entrada=AAAA-MM-DD&salida=AAAA-MM-DD&huespedes=2` | Buscador "Planear mi estancia": habitaciones libres + precio |
| POST | `/api/reservas` | Formulario de reserva |
| GET | `/api/reservas/:codigo?correo=...` | Consultar reserva (pide el correo) |
| DELETE | `/api/reservas/:codigo?correo=...` | Cancelar reserva |
| POST | `/api/contacto` | Formulario "Escríbenos" |
| GET | `/api/admin/reservas` · `/api/admin/mensajes` | Solo con `Authorization: Bearer $ADMIN_TOKEN` |

`POST` acepta JSON o `application/x-www-form-urlencoded`.

### Reserva

```json
POST /api/reservas
{ "habitacion": "suite-terraza", "entrada": "2026-12-10", "salida": "2026-12-12",
  "huespedes": 2, "nombre": "Ana", "correo": "ana@correo.com", "telefono": "+505 8888 8888",
  "solicitudes": "Cuna, por favor", "oferta": "escapada-pacifico" }
```

`201` → `{ "codigo": "BP-6697UU", ..., "noches": 2, "subtotal": 350, "descuento": 35, "total": 315, "estado": "confirmada" }`

### Errores

Siempre `{"error": "..."}`. Los de validación (`422`) incluyen `campos` con la misma clave que el
input del formulario, para pintarlos debajo de cada campo:

```json
{ "error": "revisa los campos marcados", "campos": { "correo": "Escribe un correo válido." } }
```

`409` = fechas ocupadas o reserva ya cancelada · `404` = no existe.

## Conectar el front

```js
const API = "http://localhost:8080";
fetch(`${API}/api/contenido`)                       // en vez de contenido.json
fetch(`${API}/api/reservas`, { method: "POST",
  headers: { "Content-Type": "application/json" }, body: JSON.stringify(datos) })
```

## Reglas de negocio

- Cada tipo de habitación cuenta como **una unidad** (hotel boutique). Las reservas no se pueden
  solapar; la creación bloquea la fila de la habitación para evitar dobles reservas simultáneas.
- Entrada no puede ser pasada (hora de Nicaragua), máximo 30 noches, huéspedes ≤ capacidad.
- Ofertas: se valida habitación, noches mínimas y nº de huéspedes.
  *Escapada al Pacífico* = 10 % sobre toda la estancia; *Tercera noche* = 20 % solo en la 3.ª noche.
  Las exclusiones por fecha (Semana Santa, 24 dic–2 ene, solo domingo a jueves) **no** se validan.

## Seguridad (lo justo)

Consultas parametrizadas, validación de entrada, CORS limitado, cuerpos de máx. 64 KB,
timeouts en el servidor, consultar/cancelar exige código + correo, admin con token opcional.
No hay usuarios, ni rate limiting, ni pagos.
