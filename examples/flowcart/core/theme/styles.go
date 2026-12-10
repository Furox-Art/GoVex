package theme

import goxstyles "github.com/newoxanamerym/GoVex/pkg/styles"

// Official GoVex brand palette (cyan #00d4ff -> royal blue #0057ff + midnight navy #0b1120)
// separated from .gox components so markup remains concise and readable.
var (
	Shell = goxstyles.Style{
		MinHeight:  "100vh",
		Margin:     "0",
		Padding:    "16px 0 48px",
		Bg:         "#f3f7fc",
		Color:      "#0f172a",
		FontFamily: "system-ui, -apple-system, sans-serif",
		Extra: map[string]string{
			"box-sizing":       "border-box",
			"background-image": "radial-gradient(circle 260px at 10% 14%, rgba(0,212,255,.32) 0%, rgba(0,212,255,.16) 50%, transparent 74%), radial-gradient(circle 300px at 88% 78%, rgba(0,87,255,.22) 0%, rgba(0,87,255,.10) 50%, transparent 74%), radial-gradient(circle 180px at 84% 16%, rgba(56,189,248,.22) 0%, rgba(56,189,248,.09) 48%, transparent 72%)",
		},
		Dark: &goxstyles.Style{
			Bg:    "#0b1120",
			Color: "#ecf4ff",
			Extra: map[string]string{
				"box-sizing":       "border-box",
				"background-image": "radial-gradient(circle 260px at 10% 14%, rgba(0,212,255,.26) 0%, rgba(0,212,255,.11) 50%, transparent 74%), radial-gradient(circle 300px at 88% 78%, rgba(0,87,255,.32) 0%, rgba(0,87,255,.14) 50%, transparent 74%), radial-gradient(circle 180px at 84% 16%, rgba(56,189,248,.18) 0%, rgba(56,189,248,.07) 48%, transparent 72%)",
			},
		},
	}

	Header = goxstyles.Style{
		Display:        "flex",
		FlexWrap:       "wrap",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "12px",
		Width:          "calc(100% - 32px)",
		MaxWidth:       "1020px",
		Margin:         "0 auto",
		Padding:        "12px 18px",
		Border:         "1px solid rgba(0,87,255,.12)",
		Radius:         "14px",
		Bg:             "rgba(255,255,255,.9)",
		Shadow:         "0 8px 24px rgba(11,17,32,.07)",
		Extra:          map[string]string{"backdrop-filter": "blur(16px)", "box-sizing": "border-box"},
		Dark:           &goxstyles.Style{Border: "1px solid rgba(56,189,248,.16)", Bg: "rgba(17,27,46,.9)"},
	}

	Brand = goxstyles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "10px",
		FontSize:   "20px",
		FontWeight: "700",
		Color:      "#0b1120",
		Extra:      map[string]string{"text-decoration": "none"},
		Dark:       &goxstyles.Style{Color: "#ecf4ff"},
	}

	LogoImg = goxstyles.Style{
		Width:  "28px",
		Height: "28px",
		Extra:  map[string]string{"display": "block", "object-fit": "contain"},
	}

	Nav = goxstyles.Style{
		Display:    "flex",
		FlexWrap:   "wrap",
		AlignItems: "center",
		Gap:        "8px",
	}

	NavLink = goxstyles.Style{
		Padding:    "7px 13px",
		Radius:     "8px",
		Color:      "#0369a1",
		FontSize:   "14px",
		FontWeight: "600",
		Extra:      map[string]string{"text-decoration": "none"},
		Hover:      &goxstyles.Style{Bg: "rgba(0,180,240,.1)"},
		Dark:       &goxstyles.Style{Color: "#7dd3fc", Hover: &goxstyles.Style{Bg: "rgba(56,189,248,.12)"}},
	}

	ActiveNavLink = NavLink.Merge(goxstyles.Style{
		Bg:    "#0057ff",
		Color: "#ffffff",
		Hover: &goxstyles.Style{Bg: "#0044cc", Color: "#ffffff"},
		Dark:  &goxstyles.Style{Bg: "#0284c7", Color: "#ffffff", Hover: &goxstyles.Style{Bg: "#0ea5e9", Color: "#ffffff"}},
	})

	Pill = goxstyles.Style{
		Padding:    "5px 11px",
		Radius:     "999px",
		Bg:         "rgba(0,180,240,.12)",
		Color:      "#0369a1",
		FontSize:   "12px",
		FontWeight: "700",
		Dark:       &goxstyles.Style{Bg: "rgba(0,212,255,.16)", Color: "#7dd3fc"},
	}

	ThemeBtn = goxstyles.Style{
		Padding: "6px 11px",
		Border:  "1px solid rgba(0,87,255,.24)",
		Radius:  "8px",
		Bg:      "transparent",
		Color:   "#0057ff",
		Cursor:  "pointer",
		Dark:    &goxstyles.Style{Border: "1px solid rgba(125,211,252,.26)", Color: "#7dd3fc"},
	}

	Main = goxstyles.Style{
		Width:    "calc(100% - 32px)",
		MaxWidth: "1020px",
		Margin:   "24px auto 0",
		Extra:    map[string]string{"box-sizing": "border-box"},
	}

	Card = goxstyles.Style{
		Padding: "24px",
		Radius:  "14px",
		Border:  "1px solid rgba(0,87,255,.1)",
		Bg:      "rgba(255,255,255,.92)",
		Shadow:  "0 10px 28px rgba(11,17,32,.06)",
		Dark:    &goxstyles.Style{Border: "1px solid rgba(56,189,248,.16)", Bg: "rgba(17,27,46,.92)"},
	}

	CenterCard = Card.Merge(goxstyles.Style{
		Padding:   "36px",
		TextAlign: "center",
	})

	ItemCard = goxstyles.Style{
		Padding: "18px",
		Radius:  "12px",
		Border:  "1px solid rgba(0,180,240,.16)",
		Bg:      "rgba(243,247,252,.85)",
		Dark:    &goxstyles.Style{Border: "1px solid rgba(56,189,248,.14)", Bg: "rgba(15,23,42,.82)"},
	}

	Toolbar = goxstyles.Style{
		Display:    "flex",
		FlexWrap:   "wrap",
		AlignItems: "center",
		Gap:        "12px",
		Margin:     "16px 0 20px",
	}

	Input = goxstyles.Style{
		Padding:  "9px 12px",
		Radius:   "8px",
		Border:   "1px solid rgba(0,87,255,.24)",
		Bg:       "#ffffff",
		Color:    "#0f172a",
		FontSize: "14px",
		MinWidth: "210px",
		Dark:     &goxstyles.Style{Bg: "#0b1120", Color: "#ecf4ff", Border: "1px solid rgba(125,211,252,.26)"},
	}

	ProductGrid = goxstyles.AutoGrid("240px", "16px")

	Row = goxstyles.Style{
		Display:        "flex",
		FlexWrap:       "wrap",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "10px",
	}

	ActionsRow = goxstyles.Style{
		Display:    "flex",
		FlexWrap:   "wrap",
		AlignItems: "center",
		Gap:        "8px",
		Margin:     "14px 0 0",
	}

	Btn = goxstyles.Style{
		Padding:    "8px 14px",
		Radius:     "8px",
		Border:     "0",
		Bg:         "#0057ff",
		Color:      "#ffffff",
		FontWeight: "600",
		Cursor:     "pointer",
		Extra:      map[string]string{"text-decoration": "none"},
		Hover:      &goxstyles.Style{Bg: "#0044cc"},
		Dark:       &goxstyles.Style{Bg: "#0284c7", Hover: &goxstyles.Style{Bg: "#0ea5e9"}},
	}

	GhostBtn = goxstyles.Style{
		Padding:    "8px 14px",
		Radius:     "8px",
		Border:     "1px solid rgba(0,87,255,.26)",
		Bg:         "transparent",
		Color:      "#0057ff",
		FontWeight: "600",
		Cursor:     "pointer",
		Extra:      map[string]string{"text-decoration": "none"},
		Hover:      &goxstyles.Style{Bg: "rgba(0,180,240,.08)"},
		Dark:       &goxstyles.Style{Border: "1px solid rgba(125,211,252,.28)", Color: "#7dd3fc"},
	}

	Muted = goxstyles.Style{
		Color:    "#475569",
		FontSize: "14px",
		Dark:     &goxstyles.Style{Color: "#94a3b8"},
	}

	Footer = goxstyles.Style{
		Display:        "flex",
		FlexWrap:       "wrap",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "12px",
		Width:          "calc(100% - 32px)",
		MaxWidth:       "1020px",
		Margin:         "24px auto 0",
		Padding:        "14px 18px",
		Border:         "1px solid rgba(0,87,255,.1)",
		Radius:         "12px",
		Bg:             "rgba(255,255,255,.8)",
		FontSize:       "13px",
		Color:          "#475569",
		Extra:          map[string]string{"box-sizing": "border-box"},
		Dark:           &goxstyles.Style{Border: "1px solid rgba(56,189,248,.16)", Bg: "rgba(17,27,46,.82)", Color: "#94a3b8"},
	}
)
