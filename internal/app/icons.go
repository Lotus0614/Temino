package app

import "github.com/egoist/mygo/ui"

// The icons the window uses, drawn as templates in the color of the text.
var (
	iconPlay   = mustIcon(`M8 5v14l11-7z`)
	iconStop   = mustIcon(`M6 6h12v12H6z`)
	iconEdit   = mustIcon(`M3 17.25V21h3.75L17.81 9.94l-3.75-3.75L3 17.25zM20.71 7.04a1 1 0 0 0 0-1.41l-2.34-2.34a1 1 0 0 0-1.41 0l-1.83 1.83 3.75 3.75 1.83-1.83z`)
	iconTrash  = mustIcon(`M6 19a2 2 0 0 0 2 2h8a2 2 0 0 0 2-2V7H6v12zM19 4h-3.5l-1-1h-5l-1 1H5v2h14V4z`)
	iconFolder = mustIcon(`M10 4H4a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-8l-2-2z`)
	iconGlobe  = mustIcon(`M12 2a10 10 0 1 0 0 20 10 10 0 0 0 0-20zm6.93 6h-2.95a15.65 15.65 0 0 0-1.38-3.56A8.03 8.03 0 0 1 18.93 8zM12 4c.83 1.2 1.48 2.53 1.91 4h-3.82c.43-1.47 1.08-2.8 1.91-4zM4.26 14a8.1 8.1 0 0 1 0-4h3.38a16.5 16.5 0 0 0 0 4H4.26zm.81 2h2.95c.32 1.25.78 2.45 1.38 3.56A8.03 8.03 0 0 1 5.07 16zm2.95-8H5.07a8.03 8.03 0 0 1 4.33-3.56A15.65 15.65 0 0 0 8.02 8zM12 20c-.83-1.2-1.48-2.53-1.91-4h3.82c-.43 1.47-1.08 2.8-1.91 4zm2.36-6H9.64a14.8 14.8 0 0 1 0-4h4.72a14.8 14.8 0 0 1 0 4zm.24 5.56c.6-1.11 1.06-2.31 1.38-3.56h2.95a8.03 8.03 0 0 1-4.33 3.56zM16.68 14a16.5 16.5 0 0 0 0-4h3.38a8.1 8.1 0 0 1 0 4h-3.38z`)
	iconCopy   = mustIcon(`M16 1H4a2 2 0 0 0-2 2v14h2V3h12V1zm3 4H8a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h11a2 2 0 0 0 2-2V7a2 2 0 0 0-2-2zm0 16H8V7h11v14z`)
	iconBan    = mustIcon(`M12 2a10 10 0 1 0 0 20 10 10 0 0 0 0-20zM4 12a8 8 0 0 1 12.9-6.3L5.7 16.9A7.96 7.96 0 0 1 4 12zm8 8a7.96 7.96 0 0 1-4.9-1.7L18.3 7.1A8 8 0 0 1 12 20z`)
	iconDown   = mustIcon(`M12 4l-8 8h5v8h6v-8h5z`)
	iconMin    = mustIcon(`M5 12h14v2H5z`)
	iconMax    = mustIcon(`M4 4h16v16H4V4zm2 2v12h12V6H6z`)
	iconClose  = mustIcon(`M6.4 5 12 10.6 17.6 5 19 6.4 13.4 12 19 17.6 17.6 19 12 13.4 6.4 19 5 17.6 10.6 12 5 6.4z`)
	iconPlus   = mustIcon(`M11 5h2v6h6v2h-6v6h-2v-6H5v-2h6z`)
	iconFile   = mustIcon(`M6 2h8l6 6v12a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2zm7 1.5V9h5.5L13 3.5z`)
)

func mustIcon(path string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><path d="` + path + `"/></svg>`))
}

// iconButton draws a flat button showing an icon, named for assistive
// technology and with a tooltip.
func iconButton(c *ui.Context, icon *ui.SVG, label, tip string, disabled bool, onClick func()) {
	ui.Button(c, "").
		Label(label).
		Tooltip(tip).
		Disabled(disabled).
		Width(30).
		Height(28).
		Padding(0).
		Background(ui.Transparent).
		OnClick(onClick).
		Children(func() {
			ui.Icon(c, icon).Width(16).Height(16)
		})
}
