package printer

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

// Receipt es el puerto de ParsedReceipt: los datos del recibo que el frontend
// embebe en el HTML como comentario <!--receipt_data:{...}-->.
type Receipt struct {
	ID            string
	MemberID      string
	MemberName    string
	PlanName      string
	Amount        float64
	Discount      float64
	DateFormatted string
	ExpiryDate    string
	NextDayName   string
	NextDayFull   string
	Weight        string
	Items         []ReceiptItem
	LogoBase64    string
}

// ReceiptItem equivale a ParsedReceiptItem.
type ReceiptItem struct {
	Quantity    int
	Description string
	Total       float64
}

// Settings equivale a ParsedSettings (nombre del gimnasio, cabecera, pie...).
type Settings struct {
	GymName    string
	HeaderText string
	Address    string
	Phone      string
	FooterText string
}

// Las tablas de español sustituyen los match de chrono sobre nombres en inglés.
var monthsShort = [...]string{"ENE", "FEB", "MAR", "ABR", "MAY", "JUN", "JUL", "AGO", "SEP", "OCT", "NOV", "DIC"}

var monthsFull = [...]string{
	"ENERO", "FEBRERO", "MARZO", "ABRIL", "MAYO", "JUNIO",
	"JULIO", "AGOSTO", "SEPTIEMBRE", "OCTUBRE", "NOVIEMBRE", "DICIEMBRE",
}

// weekdaysSpanish está indexado por time.Weekday (0 = domingo), igual que el
// match de Rust sobre "%A".
var weekdaysSpanish = [...]string{
	"DOMINGO", "LUNES", "MARTES", "MIERCOLES", "JUEVES", "VIERNES", "SABADO",
}

// spanishMonth equivale a format_spanish_month.
func spanishMonth(month int) string {
	if month >= 1 && month <= 12 {
		return monthsShort[month-1]
	}
	return "MES"
}

// formatDateSpanish porta format_date_spanish: "DD/MON/AAAA hh:mm AM|PM"
// (chrono %d, %I:%M %p y %Y).
func formatDateSpanish(t time.Time) string {
	hour12 := t.Hour() % 12
	if hour12 == 0 {
		hour12 = 12
	}
	ampm := "AM"
	if t.Hour() >= 12 {
		ampm = "PM"
	}
	return t.Format("02") + "/" + spanishMonth(int(t.Month())) + "/" + t.Format("2006") +
		" " + pad2(hour12) + ":" + pad2(t.Minute()) + " " + ampm
}

func pad2(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

// ParseReceiptFromHTML porta parse_receipt_from_html, incluidas las constantes
// de respaldo cuando el comentario no está o algún campo falta.
func ParseReceiptFromHTML(html string) (*Receipt, *Settings) {
	receipt := &Receipt{
		ID:            "UNKNOWN",
		MemberID:      "---",
		MemberName:    "---",
		PlanName:      "Personalizado",
		DateFormatted: formatDateSpanish(time.Now().Local()),
	}

	settings := &Settings{
		GymName:    "MALPAISILLO GYM",
		HeaderText: "RECIBO",
		Address:    "Ferreteria Narvaez 2C. al Oeste.",
		Phone:      "Tel.: 8624 - 2306",
		FooterText: "¡GRACIAS POR TU PREFERENCIA!",
	}

	start := strings.Index(html, "<!--receipt_data:")
	if start < 0 {
		return receipt, settings
	}
	after := html[start+len("<!--receipt_data:"):]
	end := strings.Index(after, "-->")
	if end < 0 {
		return receipt, settings
	}

	var val map[string]any
	if err := json.Unmarshal([]byte(after[:end]), &val); err != nil {
		return receipt, settings
	}

	if logo, ok := jsonString(val, "logo"); ok {
		receipt.LogoBase64 = logo
	}

	if s, ok := jsonObject(val, "settings"); ok {
		if v, ok := jsonString(s, "gymName"); ok {
			settings.GymName = v
		}
		if v, ok := jsonString(s, "headerText"); ok {
			settings.HeaderText = v
		}
		if v, ok := jsonString(s, "address"); ok {
			settings.Address = v
		}
		if v, ok := jsonString(s, "phone"); ok {
			settings.Phone = v
		}
		if v, ok := jsonString(s, "footerText"); ok {
			settings.FooterText = v
		}
	}

	d, ok := jsonObject(val, "data")
	if !ok {
		return receipt, settings
	}

	if v, ok := jsonString(d, "id"); ok {
		receipt.ID = v
	}
	if v, ok := jsonString(d, "memberId"); ok {
		receipt.MemberID = v
	}
	if v, ok := jsonString(d, "memberName"); ok {
		receipt.MemberName = v
	}
	if v, ok := jsonString(d, "planName"); ok {
		receipt.PlanName = v
	}
	if v, ok := jsonNumber(d, "amount"); ok {
		receipt.Amount = v
	}
	if v, ok := jsonNumber(d, "discount"); ok {
		receipt.Discount = v
	}

	if v, ok := jsonString(d, "date"); ok {
		if dt, err := time.Parse(time.RFC3339, v); err == nil {
			receipt.DateFormatted = formatDateSpanish(dt.Local())
		} else if dt, err := time.Parse("2006-01-02T15:04:05", v); err == nil {
			receipt.DateFormatted = formatDateSpanish(dt)
		}
	}

	if v, ok := jsonString(d, "expiryDate"); ok {
		receipt.ExpiryDate = v
		datePart := v
		if len(datePart) > 10 {
			datePart = datePart[:10]
		}
		if expiry, err := time.Parse("2006-01-02", datePart); err == nil {
			next := expiry.AddDate(0, 0, 1)
			receipt.NextDayName = weekdaysSpanish[int(next.Weekday())]
			receipt.NextDayFull = pad2(next.Day()) + "/" + monthFullName(int(next.Month())) +
				"/" + strconv.Itoa(next.Year())
		}
	}

	// weight: número (se formatea como Rust: 70 → "70", 70.5 → "70.5") o texto.
	if v, ok := jsonNumber(d, "weight"); ok {
		receipt.Weight = strconv.FormatFloat(v, 'g', -1, 64)
	} else if v, ok := jsonString(d, "weight"); ok {
		receipt.Weight = v
	}

	if items, ok := d["items"].([]any); ok {
		for _, raw := range items {
			item := ReceiptItem{Quantity: 1, Description: "Producto"}
			if m, ok := raw.(map[string]any); ok {
				if q, ok := jsonNumber(m, "quantity"); ok {
					item.Quantity = int(int64(q))
				}
				if desc, ok := jsonString(m, "description"); ok {
					item.Description = desc
				}
				if t, ok := jsonNumber(m, "total"); ok {
					item.Total = t
				}
			}
			receipt.Items = append(receipt.Items, item)
		}
	}

	return receipt, settings
}

func monthFullName(month int) string {
	if month >= 1 && month <= 12 {
		return monthsFull[month-1]
	}
	return "MES"
}

func jsonObject(m map[string]any, key string) (map[string]any, bool) {
	inner, ok := m[key].(map[string]any)
	return inner, ok
}

func jsonString(m map[string]any, key string) (string, bool) {
	v, ok := m[key].(string)
	return v, ok
}

func jsonNumber(m map[string]any, key string) (float64, bool) {
	v, ok := m[key].(float64)
	return v, ok
}
