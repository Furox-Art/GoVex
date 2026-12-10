package theme

import goxstyles "github.com/newoxanamerym/GoVex/pkg/styles"

// Keeping design tokens and reusable styles separated from .gox components
// keeps markup readable and avoids duplicating style structs across pages.
var (
	Shell = goxstyles.Style{
		MinHeight:  "100vh",
		Margin:     "-8px",
		Padding:    "0 0 48px",
		Bg:         "#f3f5f2",
		Color:      "#1d261f",
		FontFamily: "system-ui, -apple-system, sans-serif",
		Dark:       &goxstyles.Style{Bg: "#121713", Color: "#eef3ee"},
	}

	Header = goxstyles.Style{
		Display:        "flex",
		FlexWrap:       "wrap",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "12px",
		Width:          "calc(100% - 32px)",
		MaxWidth:       "1020px",
		Margin:         "16px auto 0",
		Padding:        "12px 18px",
		Border:         "1px solid rgba(29,38,31,.1)",
		Radius:         "14px",
		Bg:             "#ffffff",
		Shadow:         "0 8px 24px rgba(29,38,31,.06)",
		Dark:           &goxstyles.Style{Border: "1px solid rgba(255,255,255,.1)", Bg: "#1b221c"},
	}

	Brand = goxstyles.Style{
		FontFamily: "Georgia, serif",
		FontSize:   "20px",
		FontWeight: "700",
		Color:      "#1d261f",
		Extra:      map[string]string{"text-decoration": "none"},
		Dark:       &goxstyles.Style{Color: "#eef3ee"},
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
		Color:      "#355c40",
		FontSize:   "14px",
		FontWeight: "600",
		Extra:      map[string]string{"text-decoration": "none"},
		Hover:      &goxstyles.Style{Bg: "rgba(53,92,64,.08)"},
		Dark:       &goxstyles.Style{Color: "#bdd5c2"},
	}

	ActiveNavLink = NavLink.Merge(goxstyles.Style{
		Bg:    "#315a3b",
		Color: "#ffffff",
		Hover: &goxstyles.Style{Bg: "#315a3b", Color: "#ffffff"},
		Dark:  &goxstyles.Style{Bg: "#4c8a5a", Color: "#ffffff"},
	})

	Pill = goxstyles.Style{
		Padding:    "5px 11px",
		Radius:     "999px",
		Bg:         "rgba(49,90,59,.1)",
		Color:      "#315a3b",
		FontSize:   "12px",
		FontWeight: "700",
		Dark:       &goxstyles.Style{Bg: "rgba(184,210,190,.14)", Color: "#cde0d0"},
	}

	ThemeBtn = goxstyles.Style{
		Padding: "6px 11px",
		Border:  "1px solid rgba(49,90,59,.24)",
		Radius:  "8px",
		Bg:      "transparent",
		Color:   "#315a3b",
		Cursor:  "pointer",
		Dark:    &goxstyles.Style{Border: "1px solid rgba(255,255,255,.2)", Color: "#d4e3d7"},
	}

	Main = goxstyles.Style{
		Width:    "calc(100% - 32px)",
		MaxWidth: "1020px",
		Margin:   "24px auto 0",
	}

	Card = goxstyles.Style{
		Padding: "24px",
		Radius:  "14px",
		Border:  "1px solid rgba(29,38,31,.09)",
		Bg:      "#ffffff",
		Shadow:  "0 10px 28px rgba(29,38,31,.05)",
		Dark:    &goxstyles.Style{Border: "1px solid rgba(255,255,255,.09)", Bg: "#1b221c"},
	}

	CenterCard = Card.Merge(goxstyles.Style{
		Padding:   "36px",
		TextAlign: "center",
	})

	ItemCard = goxstyles.Style{
		Padding: "18px",
		Radius:  "12px",
		Border:  "1px solid rgba(29,38,31,.09)",
		Bg:      "#f9fbf8",
		Dark:    &goxstyles.Style{Border: "1px solid rgba(255,255,255,.08)", Bg: "#232b24"},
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
		Border:   "1px solid rgba(29,38,31,.2)",
		Bg:       "#ffffff",
		Color:    "#1d261f",
		FontSize: "14px",
		MinWidth: "210px",
		Dark:     &goxstyles.Style{Bg: "#121713", Color: "#eef3ee", Border: "1px solid rgba(255,255,255,.2)"},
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
		Bg:         "#315a3b",
		Color:      "#ffffff",
		FontWeight: "600",
		Cursor:     "pointer",
		Hover:      &goxstyles.Style{Bg: "#26472e"},
	}

	GhostBtn = goxstyles.Style{
		Padding:    "8px 14px",
		Radius:     "8px",
		Border:     "1px solid rgba(49,90,59,.26)",
		Bg:         "transparent",
		Color:      "#315a3b",
		FontWeight: "600",
		Cursor:     "pointer",
		Extra:      map[string]string{"text-decoration": "none"},
		Dark:       &goxstyles.Style{Border: "1px solid rgba(255,255,255,.2)", Color: "#d4e3d7"},
	}

	Muted = goxstyles.Style{
		Color:    "#58635a",
		FontSize: "14px",
		Dark:     &goxstyles.Style{Color: "#a4b3a6"},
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
		Border:         "1px solid rgba(29,38,31,.08)",
		Radius:         "12px",
		Bg:             "rgba(255,255,255,.72)",
		FontSize:       "13px",
		Color:          "#526054",
		Dark:           &goxstyles.Style{Border: "1px solid rgba(255,255,255,.08)", Bg: "#171d18", Color: "#a4b3a6"},
	}
)
