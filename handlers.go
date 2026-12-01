package main

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type API struct {
	store *Store
	loc   *time.Location // hora de Nicaragua, para saber qué es "hoy"
}

// ---------- helpers ----------

func fail(c *gin.Context, status int, msg string) {
	c.AbortWithStatusJSON(status, gin.H{"error": msg})
}

func (a *API) serverError(c *gin.Context, err error) {
	log.Printf("ERROR %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
	fail(c, http.StatusInternalServerError, "error interno, intenta de nuevo")
}

// bindErrors convierte errores del validador en {"campos": {"correo": "..."}},
// usando los mismos nombres de campo que el formulario del sitio.
func bindErrors(c *gin.Context, err error) {
	var ve validator.ValidationErrors
	if !errors.As(err, &ve) {
		fail(c, http.StatusBadRequest, "cuerpo inválido: envía JSON o un formulario")
		return
	}
	campos := map[string]string{}
	for _, fe := range ve {
		campos[fe.Field()] = fieldMsg(fe)
	}
	c.AbortWithStatusJSON(http.StatusUnprocessableEntity, gin.H{"error": "revisa los campos marcados", "campos": campos})
}

func fieldMsg(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "Este campo es obligatorio."
	case "email":
		return "Escribe un correo válido."
	case "max":
		return "Es demasiado largo (máximo " + fe.Param() + ")."
	case "min":
		return "El mínimo es " + fe.Param() + "."
	case "datetime":
		return "Usa el formato AAAA-MM-DD."
	}
	return "Valor inválido."
}

func fieldErr(c *gin.Context, field, msg string) {
	c.AbortWithStatusJSON(http.StatusUnprocessableEntity, gin.H{"error": msg, "campos": gin.H{field: msg}})
}

// parseStay valida entrada/salida y devuelve las fechas y el número de noches.
func (a *API) parseStay(c *gin.Context, entrada, salida string) (time.Time, time.Time, int, bool) {
	arr, err1 := time.Parse(time.DateOnly, entrada)
	dep, err2 := time.Parse(time.DateOnly, salida)
	if err1 != nil {
		fieldErr(c, "entrada", "Usa el formato AAAA-MM-DD.")
		return arr, dep, 0, false
	}
	if err2 != nil {
		fieldErr(c, "salida", "Usa el formato AAAA-MM-DD.")
		return arr, dep, 0, false
	}
	today, _ := time.Parse(time.DateOnly, time.Now().In(a.loc).Format(time.DateOnly))
	if arr.Before(today) {
		fieldErr(c, "entrada", "La entrada no puede ser en el pasado.")
		return arr, dep, 0, false
	}
	nights := int(dep.Sub(arr).Hours() / 24)
	if nights < 1 {
		fieldErr(c, "salida", "La salida debe ser posterior a la entrada.")
		return arr, dep, 0, false
	}
	if nights > 30 {
		fieldErr(c, "salida", "La estancia máxima es de 30 noches.")
		return arr, dep, 0, false
	}
	return arr, dep, nights, true
}

// ---------- contenido ----------

// GET /api/contenido — mismo formato que contenido.json del sitio.
func (a *API) content(c *gin.Context) {
	ctx := c.Request.Context()
	h, err := a.store.Hotel(ctx)
	if err != nil {
		a.serverError(c, err)
		return
	}
	rooms, err := a.store.Rooms(ctx)
	if err != nil {
		a.serverError(c, err)
		return
	}
	services, err := a.store.Services(ctx)
	if err != nil {
		a.serverError(c, err)
		return
	}
	offers, err := a.store.Offers(ctx)
	if err != nil {
		a.serverError(c, err)
		return
	}
	c.Header("Cache-Control", "public, max-age=60")
	c.JSON(http.StatusOK, Content{Hotel: h, Rooms: rooms, Services: services, Offers: offers})
}

func (a *API) hotel(c *gin.Context) {
	h, err := a.store.Hotel(c.Request.Context())
	if err != nil {
		a.serverError(c, err)
		return
	}
	c.JSON(http.StatusOK, h)
}

func (a *API) rooms(c *gin.Context) {
	rooms, err := a.store.Rooms(c.Request.Context())
	if err != nil {
		a.serverError(c, err)
		return
	}
	c.JSON(http.StatusOK, rooms)
}

func (a *API) room(c *gin.Context) {
	r, err := a.store.Room(c.Request.Context(), c.Param("id"))
	if errors.Is(err, ErrNotFound) {
		fail(c, http.StatusNotFound, "habitación no encontrada")
		return
	}
	if err != nil {
		a.serverError(c, err)
		return
	}
	c.JSON(http.StatusOK, r)
}

func (a *API) services(c *gin.Context) {
	s, err := a.store.Services(c.Request.Context())
	if err != nil {
		a.serverError(c, err)
		return
	}
	c.JSON(http.StatusOK, s)
}

func (a *API) offers(c *gin.Context) {
	o, err := a.store.Offers(c.Request.Context())
	if err != nil {
		a.serverError(c, err)
		return
	}
	c.JSON(http.StatusOK, o)
}

// ---------- disponibilidad ----------

// GET /api/disponibilidad?entrada=2026-12-10&salida=2026-12-12&huespedes=2
// Es lo que usa el buscador rápido del inicio ("Planear mi estancia").
func (a *API) availability(c *gin.Context) {
	arr, dep, nights, ok := a.parseStay(c, c.Query("entrada"), c.Query("salida"))
	if !ok {
		return
	}
	guests, err := strconv.Atoi(c.DefaultQuery("huespedes", "1"))
	if err != nil || guests < 1 {
		fieldErr(c, "huespedes", "Indica al menos 1 huésped.")
		return
	}
	rooms, err := a.store.AvailableRooms(c.Request.Context(), arr, dep, guests)
	if err != nil {
		a.serverError(c, err)
		return
	}
	type item struct {
		Room
		Quote
	}
	out := make([]item, 0, len(rooms))
	for _, r := range rooms {
		q, _ := quote(r, guests, nights, nil)
		out = append(out, item{r, q})
	}
	c.JSON(http.StatusOK, gin.H{
		"entrada": c.Query("entrada"), "salida": c.Query("salida"),
		"noches": nights, "huespedes": guests, "habitaciones": out,
	})
}

// ---------- reservas ----------

// Campos idénticos al formulario de /reservas del sitio.
type reservaReq struct {
	Habitacion  string `json:"habitacion"  form:"habitacion"  binding:"required,max=50"`
	Entrada     string `json:"entrada"     form:"entrada"     binding:"required,datetime=2006-01-02"`
	Salida      string `json:"salida"      form:"salida"      binding:"required,datetime=2006-01-02"`
	Huespedes   int    `json:"huespedes"   form:"huespedes"   binding:"required,min=1,max=10"`
	Nombre      string `json:"nombre"      form:"nombre"      binding:"required,max=120"`
	Correo      string `json:"correo"      form:"correo"      binding:"required,email,max=254"`
	Telefono    string `json:"telefono"    form:"telefono"    binding:"required,max=30"`
	Solicitudes string `json:"solicitudes" form:"solicitudes" binding:"max=1000"`
	Oferta      string `json:"oferta"      form:"oferta"      binding:"max=50"`
}

func (r *reservaReq) trim() {
	for _, p := range []*string{&r.Habitacion, &r.Entrada, &r.Salida, &r.Nombre, &r.Correo, &r.Telefono, &r.Solicitudes, &r.Oferta} {
		*p = strings.TrimSpace(*p)
	}
}

// POST /api/reservas
func (a *API) createReservation(c *gin.Context) {
	var req reservaReq
	if err := c.ShouldBind(&req); err != nil {
		bindErrors(c, err)
		return
	}
	req.trim()
	ctx := c.Request.Context()

	arr, dep, nights, ok := a.parseStay(c, req.Entrada, req.Salida)
	if !ok {
		return
	}
	room, err := a.store.Room(ctx, req.Habitacion)
	if errors.Is(err, ErrNotFound) {
		fieldErr(c, "habitacion", "Esa habitación no existe.")
		return
	} else if err != nil {
		a.serverError(c, err)
		return
	}
	if req.Huespedes > room.Guests {
		fieldErr(c, "huespedes", "Esta habitación admite hasta "+strconv.Itoa(room.Guests)+" huéspedes.")
		return
	}

	var offer *Offer
	var offerID *string
	if req.Oferta != "" {
		o, err := a.store.Offer(ctx, req.Oferta)
		if errors.Is(err, ErrNotFound) {
			fieldErr(c, "oferta", "Esa promoción no existe.")
			return
		} else if err != nil {
			a.serverError(c, err)
			return
		}
		offer, offerID = &o, &o.ID
	}
	q, err := quote(room, req.Huespedes, nights, offer)
	if err != nil {
		fieldErr(c, "oferta", err.Error())
		return
	}

	res, err := a.store.CreateReservation(ctx, NewReservation{
		Room: room, OfferID: offerID, Arrival: arr, Departure: dep, Guests: req.Huespedes,
		Name: req.Nombre, Email: req.Correo, Phone: req.Telefono, Requests: req.Solicitudes, Quote: q,
	})
	if errors.Is(err, ErrUnavailable) {
		fail(c, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		a.serverError(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

// GET /api/reservas/:codigo  (requiere ?correo= para no exponer datos con solo adivinar el código)
func (a *API) getReservation(c *gin.Context) {
	res, ok := a.ownedReservation(c)
	if ok {
		c.JSON(http.StatusOK, res)
	}
}

// DELETE /api/reservas/:codigo?correo=...
func (a *API) cancelReservation(c *gin.Context) {
	res, ok := a.ownedReservation(c)
	if !ok {
		return
	}
	if err := a.store.CancelReservation(c.Request.Context(), res.Code); errors.Is(err, ErrNotFound) {
		fail(c, http.StatusConflict, "la reserva ya estaba cancelada")
		return
	} else if err != nil {
		a.serverError(c, err)
		return
	}
	res.Status = "cancelada"
	c.JSON(http.StatusOK, res)
}

func (a *API) ownedReservation(c *gin.Context) (Reservation, bool) {
	code := strings.ToUpper(strings.TrimSpace(c.Param("codigo")))
	res, err := a.store.Reservation(c.Request.Context(), code)
	if err == nil && !strings.EqualFold(res.Email, strings.TrimSpace(c.Query("correo"))) {
		err = ErrNotFound // mismo mensaje: no revelamos si el código existe
	}
	if errors.Is(err, ErrNotFound) {
		fail(c, http.StatusNotFound, "reserva no encontrada (revisa el código y el correo)")
		return res, false
	}
	if err != nil {
		a.serverError(c, err)
		return res, false
	}
	return res, true
}

// ---------- contacto ----------

type contactoReq struct {
	Nombre  string `json:"nombre"  form:"nombre"  binding:"required,max=120"`
	Correo  string `json:"correo"  form:"correo"  binding:"required,email,max=254"`
	Mensaje string `json:"mensaje" form:"mensaje" binding:"required,max=1000"`
}

// POST /api/contacto
func (a *API) contact(c *gin.Context) {
	var req contactoReq
	if err := c.ShouldBind(&req); err != nil {
		bindErrors(c, err)
		return
	}
	req.Nombre, req.Correo, req.Mensaje = strings.TrimSpace(req.Nombre), strings.TrimSpace(req.Correo), strings.TrimSpace(req.Mensaje)
	if req.Nombre == "" {
		fieldErr(c, "nombre", "Este campo es obligatorio.")
		return
	}
	if req.Mensaje == "" {
		fieldErr(c, "mensaje", "Este campo es obligatorio.")
		return
	}
	m, err := a.store.CreateContact(c.Request.Context(), req.Nombre, req.Correo, req.Mensaje)
	if err != nil {
		a.serverError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"ok": true, "id": m.ID, "mensaje": "¡Gracias! Te responderemos pronto."})
}

// ---------- admin (token simple) ----------

func (a *API) adminReservations(c *gin.Context) {
	list, err := a.store.Reservations(c.Request.Context())
	if err != nil {
		a.serverError(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}

func (a *API) adminMessages(c *gin.Context) {
	list, err := a.store.ContactMessages(c.Request.Context())
	if err != nil {
		a.serverError(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}
