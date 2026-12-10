package theme

import goxstyles "github.com/newoxanamerym/GoVex/pkg/styles"

// RiseKeyframes provides a gentle entrance transition for cards and sections.
var RiseKeyframes = goxstyles.DefineKeyframes("gox-site-rise", map[string]goxstyles.Style{
	"from": {Opacity: "0", Transform: "translateY(10px)"},
	"to":   {Opacity: "1", Transform: "none"},
}) 

// Official GoVex brand palette (cyan #00d4ff -> royal blue #0057ff + midnight navy #0b1120).
// Typed styling tokens live here so .gox views stay clean and semantic.
var (
	Shell = goxstyles.Style{
		MinHeight:  "100vh",
		Margin:     "0",
		Padding:    "14px 0 56px",
		BoxSizing:  "border-box",
		Bg:         "#f3f7fc",
		Color:      "#0f172a",
		FontFamily: "system-ui, -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif",
		Extra: map[string]string{
			"background-image": "radial-gradient(circle 280px at 8% 8%, rgba(0,212,255,.30) 0%, rgba(0,212,255,.14) 50%, transparent 74%), radial-gradient(circle 340px at 90% 82%, rgba(0,87,255,.20) 0%, rgba(0,87,255,.09) 50%, transparent 74%), radial-gradient(circle 200px at 86% 14%, rgba(56,189,248,.22) 0%, rgba(56,189,248,.08) 48%, transparent 72%)",
		},
		Dark: &goxstyles.Style{
			Bg:    "#0b1120",
			Color: "#ecf4ff",
			Extra: map[string]string{
				"background-image": "radial-gradient(circle 280px at 8% 8%, rgba(0,212,255,.25) 0%, rgba(0,212,255,.10) 50%, transparent 74%), radial-gradient(circle 340px at 90% 82%, rgba(0,87,255,.32) 0%, rgba(0,87,255,.14) 50%, transparent 74%), radial-gradient(circle 200px at 86% 14%, rgba(56,189,248,.16) 0%, rgba(56,189,248,.06) 48%, transparent 72%)",
			},
		},
	}

	Header = goxstyles.Style{
		Position:       "sticky",
		Top:            "12px",
		ZIndex:         "30",
		Display:        "flex",
		FlexWrap:       "wrap",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "12px",
		Width:          "calc(100% - 32px)",
		MaxWidth:       "1120px",
		Margin:         "0 auto",
		Padding:        "12px 20px",
		BoxSizing:      "border-box",
		Border:         "1px solid rgba(0,87,255,.12)",
		Radius:         "14px",
		Bg:             "rgba(255,255,255,.86)",
		Shadow:         "0 12px 34px rgba(11,17,32,.08)",
		Extra:          map[string]string{"backdrop-filter": "blur(16px)"},
		Dark:           &goxstyles.Style{Border: "1px solid rgba(56,189,248,.18)", Bg: "rgba(15,24,42,.86)"},
	}

	Brand = goxstyles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "10px",
		FontSize:   "19px",
		FontWeight: "800",
		Color:      "#0b1120",
		Extra:      map[string]string{"text-decoration": "none"},
		Dark:       &goxstyles.Style{Color: "#ecf4ff"},
	}

	LogoIcon = goxstyles.Style{
		Width:  "30px",
		Height: "30px",
		Extra:  map[string]string{"display": "block", "object-fit": "contain"},
	}

	Nav = goxstyles.Style{
		Display:    "flex",
		FlexWrap:   "wrap",
		AlignItems: "center",
		Gap:        "6px",
	}

	NavLink = goxstyles.Style{
		Padding:    "7px 13px",
		Radius:     "8px",
		Color:      "#0369a1",
		FontSize:   "14px",
		FontWeight: "700",
		Transition: "background-color .15s ease, color .15s ease",
		Extra:      map[string]string{"text-decoration": "none"},
		Hover:      &goxstyles.Style{Bg: "rgba(0,180,240,.12)"},
		Dark:       &goxstyles.Style{Color: "#7dd3fc", Hover: &goxstyles.Style{Bg: "rgba(56,189,248,.14)"}},
	}

	ActiveNavLink = NavLink.Merge(goxstyles.Style{
		Bg:    "#0057ff",
		Color: "#ffffff",
		Hover: &goxstyles.Style{Bg: "#0044cc", Color: "#ffffff"},
		Dark:  &goxstyles.Style{Bg: "#0284c7", Color: "#ffffff", Hover: &goxstyles.Style{Bg: "#0ea5e9", Color: "#ffffff"}},
	})

	ExtLink = NavLink.Merge(goxstyles.Style{
		Border: "1px solid rgba(0,87,255,.16)",
		Dark:   &goxstyles.Style{Color: "#bae6fd", Border: "1px solid rgba(125,211,252,.22)"},
	})

	ThemeBtn = goxstyles.Style{
		Display:        "grid",
		AlignItems:     "center",
		JustifyContent: "center",
		Width:          "34px",
		Height:         "34px",
		Border:         "1px solid rgba(0,87,255,.22)",
		Radius:         "50%",
		Bg:             "transparent",
		Color:          "#0057ff",
		Cursor:         "pointer",
		FontSize:       "15px",
		Hover:          &goxstyles.Style{Bg: "rgba(0,180,240,.12)"},
		Dark:           &goxstyles.Style{Border: "1px solid rgba(125,211,252,.28)", Color: "#7dd3fc"},
	}

	Main = goxstyles.Style{
		Width:     "calc(100% - 32px)",
		MaxWidth:  "1120px",
		Margin:    "28px auto 0",
		BoxSizing: "border-box",
	}

	Footer = goxstyles.Style{
		Display:        "flex",
		FlexWrap:       "wrap",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "12px",
		Width:          "calc(100% - 32px)",
		MaxWidth:       "1120px",
		Margin:         "44px auto 0",
		Padding:        "18px 20px",
		BoxSizing:      "border-box",
		Color:          "#475569",
		FontSize:       "13px",
		Extra:          map[string]string{"border-top": "1px solid rgba(0,87,255,.14)"},
		Dark:           &goxstyles.Style{Color: "#94a3b8", Extra: map[string]string{"border-top": "1px solid rgba(56,189,248,.16)"}},
	}

	FooterLinks = goxstyles.Style{
		Display:  "flex",
		FlexWrap: "wrap",
		Gap:      "14px",
	}

	FooterLink = goxstyles.Style{
		Color:      "#0369a1",
		FontWeight: "600",
		Extra:      map[string]string{"text-decoration": "none"},
		Hover:      &goxstyles.Style{Extra: map[string]string{"text-decoration": "underline"}},
		Dark:       &goxstyles.Style{Color: "#7dd3fc"},
	}

	// Hero section
	HeroSection = goxstyles.Style{
		Padding:       "36px 24px",
		Md:            &goxstyles.Style{Padding: "48px 42px"},
		Radius:        "18px",
		BoxSizing:     "border-box",
		Border:        "1px solid rgba(0,87,255,.12)",
		Bg:            "rgba(255,255,255,.88)",
		Shadow:        "0 20px 50px rgba(11,17,32,.08)",
		Animation:     "gox-site-rise .45s ease both",
		Keyframes:     []goxstyles.Keyframes{RiseKeyframes},
		ReducedMotion: goxstyles.ReducedMotionNone(),
		Dark:          &goxstyles.Style{Border: "1px solid rgba(56,189,248,.18)", Bg: "rgba(17,27,46,.90)"},
	}

	HeroCenter = goxstyles.Style{
		Display:       "flex",
		FlexDirection: "column",
		AlignItems:    "center",
		TextAlign:     "center",
		MaxWidth:      "780px",
		Margin:        "0 auto",
	}

	HeroBadge = goxstyles.Style{
		Display:       "inline-flex",
		AlignItems:    "center",
		Gap:           "8px",
		Padding:       "6px 14px",
		Radius:        "999px",
		Bg:            "rgba(0,212,255,.14)",
		Border:        "1px solid rgba(0,180,240,.28)",
		Color:         "#0369a1",
		FontSize:   "12px",
		FontWeight: "700",
		Extra:      map[string]string{"letter-spacing": "0.02em"},
		Dark:       &goxstyles.Style{Bg: "rgba(0,212,255,.16)", Border: "1px solid rgba(56,189,248,.34)", Color: "#7dd3fc"},
	}

	HeroLogoLight = goxstyles.Style{
		Display:  "block",
		Width:    "100%",
		MaxWidth: "320px",
		Height:   "auto",
		Margin:   "18px auto 10px",
		Dark:     &goxstyles.Style{Display: "none"},
	}

	HeroLogoDark = goxstyles.Style{
		Display:  "none",
		Width:    "100%",
		MaxWidth: "320px",
		Height:   "auto",
		Margin:   "18px auto 10px",
		Dark:     &goxstyles.Style{Display: "block"},
	}

	HeroTitle = goxstyles.Style{
		Margin:     "6px 0 12px",
		FontSize:   "30px",
		Md:         &goxstyles.Style{FontSize: "42px"},
		FontWeight: "800",
		LineHeight: "1.16",
		Extra:      map[string]string{"letter-spacing": "-0.02em"},
	}

	HeroSub = goxstyles.Style{
		Margin:     "0",
		FontSize:   "16px",
		Md:         &goxstyles.Style{FontSize: "18px"},
		LineHeight: "1.6",
		Color:      "#475569",
		Dark:       &goxstyles.Style{Color: "#cbd5e1"},
	}

	HeroActions = goxstyles.Style{
		Display:        "flex",
		FlexWrap:       "wrap",
		JustifyContent: "center",
		Gap:            "12px",
		Margin:         "24px 0 0",
	}

	PrimaryBtn = goxstyles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "8px",
		Padding:    "12px 22px",
		Radius:     "10px",
		Bg:         "#0057ff",
		Color:      "#ffffff",
		FontSize:   "15px",
		FontWeight: "700",
		Border:     "0",
		Cursor:     "pointer",
		Shadow:     "0 8px 22px rgba(0,87,255,.26)",
		Transition: "transform .15s ease, background-color .15s ease",
		Extra:      map[string]string{"text-decoration": "none"},
		Hover:      &goxstyles.Style{Bg: "#0044cc", Transform: "translateY(-1px)"},
		Dark:       &goxstyles.Style{Bg: "#0284c7", Hover: &goxstyles.Style{Bg: "#0ea5e9", Transform: "translateY(-1px)"}},
	}

	SecondaryBtn = goxstyles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "8px",
		Padding:    "11px 20px",
		Radius:     "10px",
		Border:     "1px solid rgba(0,87,255,.26)",
		Bg:         "rgba(255,255,255,.8)",
		Color:      "#0057ff",
		FontSize:   "15px",
		FontWeight: "700",
		Cursor:     "pointer",
		Transition: "transform .15s ease, background-color .15s ease",
		Extra:      map[string]string{"text-decoration": "none"},
		Hover:      &goxstyles.Style{Bg: "rgba(0,180,240,.10)", Transform: "translateY(-1px)"},
		Dark:       &goxstyles.Style{Border: "1px solid rgba(125,211,252,.28)", Bg: "rgba(15,24,42,.7)", Color: "#7dd3fc"},
	}

	StatRow = goxstyles.Style{
		Display:        "flex",
		FlexWrap:       "wrap",
		JustifyContent: "center",
		Gap:            "10px",
		Margin:         "22px 0 0",
	}

	StatPill = goxstyles.Style{
		Padding:    "6px 12px",
		Radius:     "999px",
		Bg:         "rgba(0,87,255,.07)",
		Color:      "#0f172a",
		FontSize:   "12px",
		FontWeight: "700",
		Dark:       &goxstyles.Style{Bg: "rgba(56,189,248,.12)", Color: "#e2e8f0"},
	}

	// Sections & cards
	SectionWrap = goxstyles.Style{
		Margin: "36px 0 0",
	}

	SectionHeader = goxstyles.Style{
		Margin: "0 0 18px",
	}

	SectionEyebrow = goxstyles.Style{
		Display:    "inline-block",
		Margin:     "0 0 6px",
		FontSize:   "12px",
		FontWeight: "800",
		Color:      "#0284c7",
		Extra:      map[string]string{"letter-spacing": "0.08em", "text-transform": "uppercase"},
		Dark:       &goxstyles.Style{Color: "#38bdf8"},
	}

	SectionTitle = goxstyles.Style{
		Margin:     "0 0 6px",
		FontSize:   "26px",
		FontWeight: "800",
		LineHeight: "1.22",
	}

	SectionSub = goxstyles.Style{
		Margin:     "0",
		FontSize:   "15px",
		LineHeight: "1.6",
		Color:      "#475569",
		Dark:       &goxstyles.Style{Color: "#94a3b8"},
	}

	SplitGrid = goxstyles.AutoGrid("320px", "20px")

	FeatureGrid = goxstyles.AutoGrid("290px", "16px")

	Card = goxstyles.Style{
		Padding:   "24px",
		Radius:    "14px",
		BoxSizing: "border-box",
		Border:    "1px solid rgba(0,87,255,.11)",
		Bg:        "rgba(255,255,255,.90)",
		Shadow:    "0 12px 32px rgba(11,17,32,.06)",
		Dark:      &goxstyles.Style{Border: "1px solid rgba(56,189,248,.16)", Bg: "rgba(17,27,46,.92)"},
	}

	CodeCard = goxstyles.Style{
		Padding:   "20px",
		Radius:    "14px",
		BoxSizing: "border-box",
		Overflow:  "hidden",
		Border:    "1px solid rgba(56,189,248,.20)",
		Bg:        "#0f172a",
		Color:     "#e2e8f0",
		Shadow:    "0 14px 36px rgba(11,17,32,.18)",
	}

	CodeHeader = goxstyles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Margin:         "0 0 12px",
		Padding:        "0 0 10px",
		FontSize:       "12px",
		FontWeight:     "700",
		Color:          "#7dd3fc",
		Extra:          map[string]string{"border-bottom": "1px solid rgba(148,163,184,.18)"},
	}

	CodePre = goxstyles.Style{
		Margin:     "0",
		Overflow:   "auto",
		FontFamily: "ui-monospace, SFMono-Regular, Menlo, Consolas, monospace",
		FontSize:   "12.5px",
		LineHeight: "1.55",
		Color:      "#e2e8f0",
		Extra:      map[string]string{"white-space": "pre"},
	}

	FeatureCard = Card.Merge(goxstyles.Style{
		Padding:    "20px",
		Transition: "transform .16s ease, border-color .16s ease",
		Hover:      &goxstyles.Style{Transform: "translateY(-2px)", Border: "1px solid rgba(0,180,240,.42)"},
	})

	FeatureTag = goxstyles.Style{
		Display:    "inline-block",
		Margin:     "0 0 10px",
		Padding:    "4px 10px",
		Radius:     "999px",
		Bg:         "rgba(0,180,240,.12)",
		Color:      "#0369a1",
		FontSize:   "11px",
		FontWeight: "800",
		Dark:       &goxstyles.Style{Bg: "rgba(0,212,255,.16)", Color: "#7dd3fc"},
	}

	FeatureTitle = goxstyles.Style{
		Margin:     "0 0 8px",
		FontSize:   "17px",
		FontWeight: "800",
	}

	FeatureBody = goxstyles.Style{
		Margin:     "0",
		FontSize:   "14px",
		LineHeight: "1.55",
		Color:      "#475569",
		Dark:       &goxstyles.Style{Color: "#94a3b8"},
	}

	// Interactive LivePlayground controls
	DemoHeader = goxstyles.Style{
		Display:        "flex",
		FlexWrap:       "wrap",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "10px",
		Margin:         "0 0 14px",
	}

	DemoTitle = goxstyles.Style{
		Margin:     "0",
		FontSize:   "18px",
		FontWeight: "800",
	}

	LiveDotPill = goxstyles.Style{
		Padding:    "4px 10px",
		Radius:     "999px",
		Bg:         "rgba(16,185,129,.14)",
		Color:      "#047857",
		FontSize:   "11px",
		FontWeight: "800",
		Dark:       &goxstyles.Style{Bg: "rgba(16,185,129,.18)", Color: "#6ee7b7"},
	}

	DemoStatRow = goxstyles.AutoGrid("110px", "10px")

	DemoStatBox = goxstyles.Style{
		Padding:   "12px",
		Radius:    "10px",
		BoxSizing: "border-box",
		Bg:        "rgba(0,180,240,.08)",
		Border:    "1px solid rgba(0,180,240,.18)",
		Dark:      &goxstyles.Style{Bg: "rgba(14,165,233,.10)", Border: "1px solid rgba(56,189,248,.18)"},
	}

	DemoStatLabel = goxstyles.Style{
		Display:    "block",
		FontSize:   "11px",
		FontWeight: "700",
		Color:      "#64748b",
		Dark:       &goxstyles.Style{Color: "#94a3b8"},
	}

	DemoStatVal = goxstyles.Style{
		Display:    "block",
		Margin:     "4px 0 0",
		FontSize:   "22px",
		FontWeight: "800",
		Color:      "#0057ff",
		Dark:       &goxstyles.Style{Color: "#38bdf8"},
	}

	DemoRow = goxstyles.Style{
		Display:    "flex",
		FlexWrap:   "wrap",
		AlignItems: "center",
		Gap:        "8px",
		Margin:     "14px 0 0",
	}

	DemoLabel = goxstyles.Style{
		FontSize:   "12px",
		FontWeight: "700",
		Color:      "#475569",
		Dark:       &goxstyles.Style{Color: "#cbd5e1"},
	}

	DemoNumInput = goxstyles.Style{
		Width:      "64px",
		Padding:    "7px 10px",
		Radius:     "8px",
		Border:     "1px solid rgba(0,87,255,.24)",
		Bg:         "#ffffff",
		Color:      "#0f172a",
		FontWeight: "700",
		Dark:       &goxstyles.Style{Border: "1px solid rgba(125,211,252,.26)", Bg: "#0b1120", Color: "#ecf4ff"},
	}

	DemoInput = goxstyles.Style{
		MinWidth:  "180px",
		Padding:   "9px 12px",
		BoxSizing: "border-box",
		Radius:    "8px",
		Border:    "1px solid rgba(0,87,255,.24)",
		Bg:        "#ffffff",
		Color:     "#0f172a",
		Extra:     map[string]string{"flex-grow": "1"},
		Dark:      &goxstyles.Style{Border: "1px solid rgba(125,211,252,.26)", Bg: "#0b1120", Color: "#ecf4ff"},
	}

	SmallBtn = goxstyles.Style{
		Padding:    "8px 12px",
		Radius:     "8px",
		Border:     "1px solid rgba(0,87,255,.24)",
		Bg:         "transparent",
		Color:      "#0057ff",
		FontSize:   "13px",
		FontWeight: "700",
		Cursor:     "pointer",
		Hover:      &goxstyles.Style{Bg: "rgba(0,180,240,.10)"},
		Dark:       &goxstyles.Style{Border: "1px solid rgba(125,211,252,.28)", Color: "#7dd3fc"},
	}

	SmallPrimaryBtn = goxstyles.Style{
		Padding:    "8px 14px",
		Radius:     "8px",
		Border:     "0",
		Bg:         "#0057ff",
		Color:      "#ffffff",
		FontSize:   "13px",
		FontWeight: "700",
		Cursor:     "pointer",
		Hover:      &goxstyles.Style{Bg: "#0044cc"},
		Dark:       &goxstyles.Style{Bg: "#0284c7", Hover: &goxstyles.Style{Bg: "#0ea5e9"}},
	}

	ChipList = goxstyles.Style{
		Display:  "flex",
		FlexWrap: "wrap",
		Gap:      "8px",
		Margin:   "14px 0 0",
	}

	Chip = goxstyles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "8px",
		Padding:    "6px 10px",
		Radius:     "999px",
		Bg:         "rgba(0,87,255,.08)",
		Border:     "1px solid rgba(0,87,255,.16)",
		FontSize:   "12px",
		FontWeight: "700",
		Dark:       &goxstyles.Style{Bg: "rgba(56,189,248,.12)", Border: "1px solid rgba(56,189,248,.22)", Color: "#e0f2fe"},
	}

	ChipRemoveBtn = goxstyles.Style{
		Border:     "0",
		Bg:         "transparent",
		Color:      "#64748b",
		Cursor:     "pointer",
		Padding:    "0 2px",
		FontWeight: "800",
		Hover:      &goxstyles.Style{Color: "#ef4444"},
		Dark:       &goxstyles.Style{Color: "#94a3b8", Hover: &goxstyles.Style{Color: "#f87171"}},
	}

	// Showcase & Quick Start
	ShowcaseImg = goxstyles.Style{
		Display:  "block",
		Width:    "100%",
		Height:   "auto",
		Radius:   "12px",
		Overflow: "hidden",
		Border:   "1px solid rgba(56,189,248,.20)",
	}

	QuickStartRow = goxstyles.Style{
		Display:        "flex",
		FlexWrap:       "wrap",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "12px",
		Padding:        "14px 16px",
		Radius:         "10px",
		Bg:             "#0f172a",
		Border:         "1px solid rgba(56,189,248,.20)",
	}

	QuickStartCmd = goxstyles.Style{
		FontFamily: "ui-monospace, SFMono-Regular, Menlo, Consolas, monospace",
		FontSize:   "13px",
		Color:      "#7dd3fc",
	}

	CopyBtn = goxstyles.Style{
		Padding:    "6px 12px",
		Radius:     "7px",
		Border:     "1px solid rgba(125,211,252,.30)",
		Bg:         "rgba(56,189,248,.14)",
		Color:      "#e0f2fe",
		FontSize:   "12px",
		FontWeight: "700",
		Cursor:     "pointer",
		Hover:      &goxstyles.Style{Bg: "rgba(56,189,248,.26)"},
	}

	DocRow = goxstyles.Style{
		Display:        "flex",
		FlexWrap:       "wrap",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "12px",
		Padding:        "14px 16px",
		Radius:         "10px",
		Border:         "1px solid rgba(0,87,255,.12)",
		Bg:             "rgba(0,180,240,.06)",
		Dark:           &goxstyles.Style{Border: "1px solid rgba(56,189,248,.16)", Bg: "rgba(14,165,233,.08)"},
	}

	Notice = goxstyles.Style{
		Margin: "14px 0 0",
		Padding: "12px 16px",
		Radius:  "10px",
		Bg:      "rgba(0,180,240,.10)",
		Border:  "1px solid rgba(0,180,240,.22)",
		Color:   "#0369a1",
		Dark:    &goxstyles.Style{Bg: "rgba(56,189,248,.12)", Border: "1px solid rgba(56,189,248,.24)", Color: "#bae6fd"},
	}
)
