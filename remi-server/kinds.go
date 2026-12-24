package main

import (
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Kind describes a reminder type: which fields the form asks for and which
// defaults it starts with. Compose builds the message from those fields, so the
// user never writes it. User-facing strings are Spanish on purpose.
type Kind struct {
	ID          string `json:"id"`
	Emoji       string `json:"emoji"`
	Label       string `json:"label"`
	Subject     string `json:"subject"`     // label of the main field
	Placeholder string `json:"placeholder"` // example value for that field
	Required    bool   `json:"required"`
	Amount      bool   `json:"amount"` // asks for an amount
	Before      bool   `json:"before"` // supports "N days before" notices
	Repeat      string `json:"repeat"` // suggested repetition
	Time        string `json:"time"`   // suggested time of day
	Color       string `json:"color"`  // see context/09_Design_System §2
}

var Kinds = []Kind{
	{ID: "tarea", Emoji: "🧹", Label: "Tarea", Subject: "¿Qué tienes que hacer?", Placeholder: "sacar la basura", Required: true, Repeat: "weekly", Time: "19:00", Color: "#A855F7"},
	{ID: "ejercicio", Emoji: "💪", Label: "Ejercicio", Subject: "¿Qué toca entrenar?", Placeholder: "pecho y tríceps", Repeat: "weekly", Time: "20:00", Color: "#60A5FA"},
	{ID: "medicamento", Emoji: "💊", Label: "Medicamento", Subject: "¿Qué medicamento?", Placeholder: "Ibuprofeno", Required: true, Repeat: "daily", Time: "08:00", Color: "#34D399"},
	{ID: "llamada", Emoji: "📞", Label: "Llamada", Subject: "¿A quién?", Placeholder: "mamá", Required: true, Repeat: "weekly", Time: "18:00", Color: "#FDBA74"},
	{ID: "pago", Emoji: "💸", Label: "Pago", Subject: "¿Qué hay que pagar?", Placeholder: "internet", Required: true, Amount: true, Before: true, Repeat: "monthly", Time: "09:00", Color: "#FFD43B"},
	{ID: "cumpleanos", Emoji: "🎂", Label: "Cumpleaños", Subject: "¿De quién?", Placeholder: "mamá", Required: true, Before: true, Repeat: "yearly", Time: "09:00", Color: "#FF9DB5"},
	{ID: "aniversario", Emoji: "💞", Label: "Aniversario", Subject: "¿Con quién? (opcional)", Placeholder: "Ana", Before: true, Repeat: "yearly", Time: "09:00", Color: "#FB7DA1"},
	{ID: "ahorro", Emoji: "🐷", Label: "Ahorro", Subject: "¿Para qué? (opcional)", Placeholder: "el viaje", Amount: true, Repeat: "monthly", Time: "09:00", Color: "#F0ABFC"},
	{ID: "otro", Emoji: "🔔", Label: "Otro", Subject: "Mensaje", Placeholder: "revisar el aceite del coche", Required: true, Before: true, Repeat: "none", Time: "09:00", Color: "#C4B5FD"},
}

func kindByID(id string) (Kind, bool) {
	for _, k := range Kinds {
		if k.ID == id {
			return k, true
		}
	}
	return Kind{}, false
}

// Title is the short label for the calendar and lists.
func (r Reminder) Title() string {
	s := r.Subject
	switch r.Kind {
	case "ejercicio":
		if s == "" {
			return "Ejercicio"
		}
		return "Entrenar " + s
	case "llamada":
		return "Llamar a " + s
	case "pago":
		return "Pagar " + s
	case "cumpleanos":
		return "Cumpleaños de " + s
	case "aniversario":
		if s == "" {
			return "Aniversario"
		}
		return "Aniversario con " + s
	case "ahorro":
		return "Ahorro" + prefixed(" para ", s)
	}
	return capitalize(s) // tarea, medicamento, otro
}

// Compose builds the message that gets sent. daysBefore is how early the notice
// goes out (0 = on the event day) and day is the day it is sent.
func (r Reminder) Compose(name string, daysBefore int, day time.Time) string {
	event := day.AddDate(0, 0, daysBefore)
	s, amount := r.Subject, prefixed(" (", r.Amount)
	if amount != "" {
		amount += ")"
	}
	when := "hoy"
	switch {
	case daysBefore == 1:
		when = "mañana"
	case daysBefore > 1:
		when = fmt.Sprintf("en %d días (%s)", daysBefore, event.Format("02/01"))
	}
	// For birthdays and anniversaries the start year is the year it happened (R8).
	years := event.Year() - r.start().Year()

	var text string
	switch r.Kind {
	case "tarea":
		text = fmt.Sprintf("no olvides %s hoy.", s)
	case "ejercicio":
		if s == "" {
			text = "¿ya hiciste ejercicio hoy?"
		} else {
			text = fmt.Sprintf("¿ya entrenaste %s hoy?", s)
		}
	case "medicamento":
		text = fmt.Sprintf("¿ya tomaste tu %s?", s)
	case "llamada":
		text = fmt.Sprintf("¿ya llamaste a %s hoy?", s)
	case "pago":
		if daysBefore == 0 {
			text = fmt.Sprintf("hoy toca pagar tu %s%s.", s, amount)
		} else {
			text = fmt.Sprintf("no olvides pagar tu %s %s%s.", s, when, amount)
		}
	case "cumpleanos":
		age := ""
		if years > 0 {
			age = fmt.Sprintf(", cumple %d", years)
		}
		if daysBefore == 0 {
			text = fmt.Sprintf("hoy es el cumpleaños de %s%s. ¡No olvides felicitarle!", s, age)
		} else {
			text = fmt.Sprintf("el cumpleaños de %s es %s%s.", s, when, age)
		}
	case "aniversario":
		with, count := prefixed(" con ", s), ""
		if years > 0 {
			count = fmt.Sprintf(" (%d %s)", years, plural(years, "año", "años"))
		}
		if daysBefore == 0 {
			text = fmt.Sprintf("hoy es tu aniversario%s%s.", with, count)
		} else {
			text = fmt.Sprintf("tu aniversario%s es %s%s.", with, when, count)
		}
	case "ahorro":
		text = fmt.Sprintf("hoy toca apartar tu ahorro%s%s.", prefixed(" para ", s), amount)
	default: // otro: the subject is the message itself
		if daysBefore == 0 {
			text = s
		} else {
			text = fmt.Sprintf("%s: %s.", when, strings.TrimRight(s, "."))
		}
	}
	if name = strings.TrimSpace(name); name != "" {
		text = name + ", " + text
	}
	return strings.TrimSpace(r.emoji() + " " + capitalize(text))
}

func (r Reminder) emoji() string {
	k, _ := kindByID(r.Kind)
	return k.Emoji
}

func prefixed(prefix, s string) string {
	if s == "" {
		return ""
	}
	return prefix + s
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// capitalize upper-cases the first letter, skipping a leading "¿" or "¡".
func capitalize(s string) string {
	for i, c := range s {
		if c == '¿' || c == '¡' {
			continue
		}
		_, size := utf8.DecodeRuneInString(s[i:])
		return s[:i] + string(unicode.ToUpper(c)) + s[i+size:]
	}
	return s
}
