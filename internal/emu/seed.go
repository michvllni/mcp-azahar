// SPDX-License-Identifier: GPL-3.0-or-later

package emu

import (
	"os"
	"path/filepath"
	"strings"
)

// seedConfig is written to <user>/config/qt-config.ini before the first
// start (PROTOCOL.md §7): RPC on, single-screen layout so screenshots are
// exactly one screen (DECISIONS.md D4), no update-check or close dialogs,
// and the app's svcOutputDebugString lines (Debug.Emulated, logged at
// Debug level) in the log, written at once: otherwise Azahar buffers the
// log file and flushes it only on Error-level entries (PROTOCOL.md §7).
// No "\default" keys: "\default=true" would make Azahar ignore the value.
const seedConfig = `[Debugging]
enable_rpc_server=true
instant_debug_log=true
[Layout]
layout_option=1
swap_screen=false
[Miscellaneous]
check_for_update_on_start=false
log_filter=*:Info Debug.Emulated:Debug
[UI]
confirmClose=false
`

// seedConfigFor returns the seed config, with sdmc (an absolute path to an
// existing directory, or "" for the default <user>/sdmc) as the emulated SD
// card. use_custom_storage also moves the NAND, but Azahar skips an empty
// nand_directory and keeps <user>/nand (PROTOCOL.md §7).
func seedConfigFor(sdmc string) string {
	if sdmc == "" {
		return seedConfig
	}
	return seedConfig + "[Data Storage]\nuse_custom_storage=true\nsdmc_directory=" + qsettingsString(sdmc) + "\n"
}

// qsettingsString quotes s as a QSettings INI value: unquoted, a comma
// would make it a list (which reads back as "") and ';' would end it.
// Inside quotes only backslash and quote need escaping. Callers reject
// line breaks.
func qsettingsString(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}

// writeSeedConfig creates userDir/config/qt-config.ini.
func writeSeedConfig(userDir, sdmc string) error {
	dir := filepath.Join(userDir, "config")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "qt-config.ini"), []byte(seedConfigFor(sdmc)), 0o600)
}
