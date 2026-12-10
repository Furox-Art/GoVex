package theme

import goxstyles "github.com/newoxanamerym/GoVex/pkg/styles"

// Official GoVex brand palette (cyan #00d4ff -> royal blue #0057ff + midnight navy #0b1120)
// separated into a dedicated Go theme package to keep .gox components clean and readable.
var (
	Shell = goxstyles.Style{
		MinHeight:  "100vh",
		Margin:     "0",
		Padding:    "14px 0 40px",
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
		MaxWidth:       "1040px",
		Margin:         "0 auto",
		Padding:        "12px 18px",
		Border:         "1px solid rgba(0,87,255,.12)",
		Radius:         "14px",
		Bg:             "rgba(255,255,255,.88)",
		Shadow:         "0 10px 30px rgba(11,17,32,.07)",
		Extra:          map[string]string{"backdrop-filter": "blur(16px)", "box-sizing": "border-box"},
		Dark:           &goxstyles.Style{Border: "1px solid rgba(56,189,248,.16)", Bg: "rgba(17,27,46,.9)"},
	}

	Brand = goxstyles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "10px",
		FontSize:   "19px",
		FontWeight: "700",
		Color:      "#0b1120",
		Extra:      map[string]string{"text-decoration": "none"},
		Dark:       &goxstyles.Style{Color: "#ecf4ff"},
	}

	LogoImg = goxstyles.Style{
		Width:  "30px",
		Height: "30px",
		Extra:  map[string]string{"display": "block", "object-fit": "contain"},
	}

	Nav = goxstyles.Style{
		Display:    "flex",
		FlexWrap:   "wrap",
		AlignItems: "center",
		Gap:        "8px",
	}

	NavLink = goxstyles.Style{
		Padding:    "7px 12px",
		Radius:     "8px",
		Color:      "#0369a1",
		FontSize:   "13px",
		FontWeight: "700",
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
		Padding:    "5px 10px",
		Radius:     "999px",
		Bg:         "rgba(0,180,240,.12)",
		Color:      "#0369a1",
		FontSize:   "12px",
		FontWeight: "700",
		Dark:       &goxstyles.Style{Bg: "rgba(0,212,255,.16)", Color: "#7dd3fc"},
	}

	ThemeBtn = goxstyles.Style{
		Display:        "grid",
		AlignItems:     "center",
		JustifyContent: "center",
		Width:          "32px",
		Height:         "32px",
		Border:         "1px solid rgba(0,87,255,.22)",
		Radius:         "50%",
		Bg:             "transparent",
		Color:          "#0057ff",
		Cursor:         "pointer",
		Dark:           &goxstyles.Style{Border: "1px solid rgba(125,211,252,.26)", Color: "#7dd3fc"},
	}

	Main = goxstyles.Style{
		Width:    "calc(100% - 32px)",
		MaxWidth: "1040px",
		Margin:   "24px auto 0",
		Extra:    map[string]string{"box-sizing": "border-box"},
	}

	Footer = goxstyles.Style{
		Display:        "flex",
		FlexWrap:       "wrap",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "12px",
		Width:          "calc(100% - 32px)",
		MaxWidth:       "1040px",
		Margin:         "28px auto 0",
		Padding:        "14px 18px",
		Extra:          map[string]string{"border-top": "1px solid rgba(0,87,255,.14)", "box-sizing": "border-box"},
		Dark:           &goxstyles.Style{Color: "#94a3b8", Extra: map[string]string{"border-top": "1px solid rgba(56,189,248,.16)", "box-sizing": "border-box"}},
	}

	Card = goxstyles.Style{
		Padding: "28px",
		Radius:  "12px",
		Border:  "1px solid rgba(0,87,255,.1)",
		Bg:      "rgba(255,255,255,.9)",
		Shadow:  "0 14px 40px rgba(11,17,32,.07)",
		Dark:    &goxstyles.Style{Border: "1px solid rgba(56,189,248,.16)", Bg: "rgba(17,27,46,.92)"},
	}

	CenterCard = Card.Merge(goxstyles.Style{
		Padding:   "36px",
		TextAlign: "center",
	})

	Grid = goxstyles.AutoGrid("220px", "16px")

	ListCol = goxstyles.Col("10px")

	Tile = goxstyles.Style{
		Padding: "16px",
		Radius:  "10px",
		Border:  "1px solid rgba(0,180,240,.14)",
		Bg:      "rgba(0,180,240,.06)",
		Dark:    &goxstyles.Style{Border: "1px solid rgba(56,189,248,.14)", Bg: "rgba(14,165,233,.08)"},
	}

	RowItem = goxstyles.Style{
		Display:        "flex",
		JustifyContent: "space-between",
		AlignItems:     "center",
		Padding:        "14px 16px",
		Radius:         "8px",
		Border:         "1px solid rgba(0,180,240,.14)",
		Bg:             "rgba(0,180,240,.06)",
		Dark:           &goxstyles.Style{Border: "1px solid rgba(56,189,248,.14)", Bg: "rgba(14,165,233,.08)"},
	}

	HeaderRow = goxstyles.Style{
		Display:        "flex",
		JustifyContent: "space-between",
		AlignItems:     "center",
		Margin:         "0 0 16px",
	}

	ActionsRow = goxstyles.Style{
		Display:    "flex",
		FlexWrap:   "wrap",
		AlignItems: "center",
		Gap:        "10px",
		Margin:     "18px 0 0",
	}

	Title = goxstyles.Style{
		Margin:     "0 0 10px",
		FontSize:   "32px",
		FontWeight: "700",
	}

	Muted = goxstyles.Style{
		Margin:     "0 0 20px",
		Color:      "#475569",
		LineHeight: "1.6",
		Dark:       &goxstyles.Style{Color: "#94a3b8"},
	}

	Btn = goxstyles.Style{
		Padding:    "10px 16px",
		Radius:     "8px",
		Bg:         "#0057ff",
		Color:      "#ffffff",
		FontWeight: "700",
		Border:     "0",
		Cursor:     "pointer",
		Extra:      map[string]string{"text-decoration": "none"},
		Hover:      &goxstyles.Style{Bg: "#0044cc"},
		Dark:       &goxstyles.Style{Bg: "#0284c7", Hover: &goxstyles.Style{Bg: "#0ea5e9"}},
	}

	GhostBtn = goxstyles.Style{
		Padding:    "9px 14px",
		Radius:     "8px",
		Border:     "1px solid rgba(0,87,255,.26)",
		Bg:         "transparent",
		Color:      "#0057ff",
		Cursor:     "pointer",
		FontWeight: "700",
		Extra:      map[string]string{"text-decoration": "none"},
		Hover:      &goxstyles.Style{Bg: "rgba(0,180,240,.08)"},
		Dark:       &goxstyles.Style{Border: "1px solid rgba(125,211,252,.28)", Color: "#7dd3fc"},
	}

	Input = goxstyles.Style{
		Padding: "9px 12px",
		Radius:  "8px",
		Border:  "1px solid rgba(0,87,255,.24)",
		Bg:      "#ffffff",
		Color:   "#0f172a",
		Dark:    &goxstyles.Style{Border: "1px solid rgba(125,211,252,.26)", Bg: "#0b1120", Color: "#ecf4ff"},
	}

	Notice = goxstyles.Style{
		Padding: "12px 16px",
		Radius:  "8px",
		Margin:  "12px 0",
		Bg:      "rgba(217,119,6,.12)",
		Color:   "#92400e",
		Dark:    &goxstyles.Style{Bg: "rgba(251,191,36,.12)", Color: "#fcd34d"},
	}

	AdminWrap = goxstyles.Style{
		Display:  "grid",
		GridCols: "1fr",
		Gap:      "20px",
		Md:       &goxstyles.Style{GridCols: "220px 1fr"},
	}

	AdminAside = goxstyles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "10px",
		Padding:       "18px",
		Radius:        "12px",
		Border:        "1px solid rgba(0,87,255,.1)",
		Bg:            "rgba(255,255,255,.9)",
		Dark:          &goxstyles.Style{Border: "1px solid rgba(56,189,248,.16)", Bg: "rgba(17,27,46,.92)"},
	}

	WarnBtn = goxstyles.Style{
		Margin:   "8px 0 0",
		Padding:  "8px 10px",
		Border:   "1px solid rgba(180,83,9,.3)",
		Radius:   "8px",
		Bg:       "rgba(217,119,6,.1)",
		Color:    "#92400e",
		Cursor:   "pointer",
		FontSize: "12px",
		Dark:     &goxstyles.Style{Color: "#fcd34d"},
	}
)
