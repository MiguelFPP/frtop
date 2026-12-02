package app

import (
	"github.com/MiguelFPP/frtop/internal/tui/keymap"
	"github.com/MiguelFPP/frtop/internal/tui/styles"
)

// helpLines renders the full keymap shown by the help overlay: the root scope of
// the registry, plus the keys every panel documents in its own footer.
func helpLines(keys keymap.Registry) []string {
	bindings := keys.Bindings(keymap.ScopeRoot)

	lines := make([]string, 0, len(bindings)+10)
	lines = append(lines, styles.HelpTitle.Render("frtop · atajos"))
	lines = append(lines, "")

	for _, binding := range bindings {
		lines = append(lines, styles.HelpKey.Render(keys.Label(binding.Action))+"  "+binding.Desc)
	}

	lines = append(lines, styles.HelpKey.Render("esc")+"  "+styles.ModalHint.Render("cerrar la ayuda"))
	lines = append(lines, "")
	lines = append(lines, styles.ModalHint.Render("procesos: "+keys.Label(keymap.ActionProcessesToggle)+
		" expande el grupo, "+keys.Label(keymap.ActionProcessesSort)+" cambia el orden, "+
		keys.Label(keymap.ActionProcessesFilter)+" filtra, "+keys.Label(keymap.ActionProcessesKill)+
		" mata con SIGKILL y "+keys.Label(keymap.ActionProcessesTerm)+" con SIGTERM"))
	lines = append(lines, styles.ModalHint.Render("puertos: "+keys.Label(keymap.ActionPortsSort)+" cambia el orden, "+
		keys.Label(keymap.ActionPortsFilter)+" filtra, "+keys.Label(keymap.ActionPortsKill)+" mata con SIGKILL y "+
		keys.Label(keymap.ActionPortsTerm)+" con SIGTERM"))
	lines = append(lines, styles.ModalHint.Render("detalle: "+keys.Label(keymap.ActionFocusNext)+" cambia el foco y "+
		keys.Label(keymap.ActionInspectorUp)+"/"+keys.Label(keymap.ActionInspectorDown)+" lo desplazan"))
	lines = append(lines, styles.ModalHint.Render("layout: "+keys.Label(keymap.ActionToggleInspector)+
		" minimiza o muestra el detalle, "+keys.Label(keymap.ActionSplitShrink)+"/"+
		keys.Label(keymap.ActionSplitGrow)+" redimensionan la tabla"))

	return lines
}
