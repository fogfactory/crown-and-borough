package engine

import (
	"math"
	"strconv"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

// tinctureCatalog is the twelve tinctures of the graphic charter, in catalog
// order, with the hex value published in players[].color. The first eight are
// the hotseat seat tinctures, in seat order. Gold is never a tincture: it only
// appears as a metal.
var tinctureCatalog = [...]struct {
	tincture models.Tincture
	color    string
}{
	{models.TinctureGules, "#b3322b"},
	{models.TinctureAzure, "#2b5c9e"},
	{models.TinctureVert, "#3f7d3c"},
	{models.TincturePurpure, "#6e3f8f"},
	{models.TinctureSable, "#2f2b27"},
	{models.TinctureTenne, "#c8651b"},
	{models.TinctureCeleste, "#4fa3c7"},
	{models.TinctureMurrey, "#8c2f5a"},
	{models.TincturePers, "#14285a"},
	{models.TinctureRose, "#c24a86"},
	{models.TinctureSanguine, "#6e1a1a"},
	{models.TinctureTurquoise, "#0e5f66"},
}

// seatTinctureCount is how many tinctures the hotseat seats cycle through.
const seatTinctureCount = 8

// seatTinctures are the eight hotseat seat tinctures, in seat order.
var seatTinctures = tinctureCatalog[:seatTinctureCount]

// TinctureColor is the hex color of a catalog tincture, or "" for an unknown
// one.
func TinctureColor(tincture models.Tincture) string {
	for _, entry := range tinctureCatalog {
		if entry.tincture == tincture {
			return entry.color
		}
	}
	return ""
}

// Hex values of the metals.
const (
	metalOrColor     = "#d8ab35"
	metalArgentColor = "#f1ede3"
)

// metalMinContrast is the WCAG contrast ratio a gold charge must reach on its
// field to be drawn in gold.
const metalMinContrast = 3.0

// MetalFor derives the metal of a field from its hex color: gold when it
// contrasts with the field by at least metalMinContrast (WCAG relative
// luminance ratio), silver otherwise.
func MetalFor(fieldColor string) models.Metal {
	if contrastRatio(fieldColor, metalOrColor) >= metalMinContrast {
		return models.MetalOr
	}
	return models.MetalArgent
}

// ArmsChoice is what a house's arms are built from. ChargeColor and
// MeubleColor are optional (empty: derived from the field).
type ArmsChoice struct {
	Field       models.Tincture
	Charge      models.Charge
	ChargeColor models.ChargeColor
	Meuble      models.Meuble
	MeubleColor models.ChargeColor
}

// PlayerArms builds the arms of a house from its choice. Metal is derived from the field. The charge keeps the
// chosen color unless there is no charge, the color is the derived metal
// already, or it is the field itself (a charge must differ from its field): it
// is then left out and the charge takes Metal. A meuble follows the same rule
// with its own color. It panics on an unknown tincture: callers pass catalog values.
func PlayerArms(choice ArmsChoice) models.Arms {
	color := TinctureColor(choice.Field)
	if color == "" {
		panic("engine: unknown tincture " + string(choice.Field))
	}
	arms := models.Arms{Field: choice.Field, Metal: MetalFor(color), Charge: choice.Charge, Meuble: choice.Meuble}
	if choice.Charge != "" && choice.ChargeColor.IsValid() &&
		choice.ChargeColor != models.ChargeColor(choice.Field) && choice.ChargeColor != models.ChargeColor(arms.Metal) {
		arms.ChargeColor = choice.ChargeColor
	}
	if choice.Meuble != "" && choice.MeubleColor.IsValid() &&
		choice.MeubleColor != models.ChargeColor(choice.Field) && choice.MeubleColor != models.ChargeColor(arms.Metal) {
		arms.MeubleColor = choice.MeubleColor
	}
	return arms
}

// relativeLuminance is the WCAG relative luminance of a "#rrggbb" color.
func relativeLuminance(hex string) float64 {
	var channels [3]float64
	for index := range channels {
		value, err := strconv.ParseUint(hex[1+2*index:3+2*index], 16, 8)
		if err != nil {
			panic("engine: invalid color " + hex)
		}
		linear := float64(value) / 255
		if linear <= 0.04045 {
			linear /= 12.92
		} else {
			linear = math.Pow((linear+0.055)/1.055, 2.4)
		}
		channels[index] = linear
	}
	return 0.2126*channels[0] + 0.7152*channels[1] + 0.0722*channels[2]
}

// contrastRatio is the WCAG contrast ratio of two "#rrggbb" colors.
func contrastRatio(first, second string) float64 {
	a, b := relativeLuminance(first), relativeLuminance(second)
	if a < b {
		a, b = b, a
	}
	return (a + 0.05) / (b + 0.05)
}

// seatCharges are the charges of the first eight seats, in order.
var seatCharges = [...]models.Charge{
	models.ChargeBend,
	models.ChargeFess,
	models.ChargeChevron,
	models.ChargeCross,
	models.ChargeSaltire,
	models.ChargePale,
	models.ChargeChief,
	models.ChargeBordure,
}

// seatChargeShift is how far the charge moves, in ranks, for the seats past
// the first eight.
const seatChargeShift = 4

// SeatArms returns the generated arms of the seat at
// index (0 for P1). Seats 1 to 8 alternate or and argent; seat n past eight
// takes the tincture of seat n − 8, inverts its metal and shifts its charge
// by four ranks, so the sixteen hotseat seats never repeat a coat of arms.
func SeatArms(index int) models.Arms {
	count := len(seatTinctures)
	base := index % count
	round := index / count
	metal := models.MetalOr
	if base%2 == 1 {
		metal = models.MetalArgent
	}
	if round%2 == 1 {
		metal = invertMetal(metal)
	}
	tincture := seatTinctures[base]
	charge := seatCharges[(base+round*seatChargeShift)%len(seatCharges)]
	return models.Arms{Field: tincture.tincture, Metal: metal, Charge: charge}
}

func invertMetal(metal models.Metal) models.Metal {
	if metal == models.MetalOr {
		return models.MetalArgent
	}
	return models.MetalOr
}
