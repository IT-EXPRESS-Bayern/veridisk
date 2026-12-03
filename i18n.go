package main

import (
	"os"
	"strings"
)

var german = strings.HasPrefix(strings.ToLower(systemLanguage()), "de")

// T translates a user-facing string. The English text is the message key, so
// missing translations fall back to English.
func T(s string) string {
	if german {
		if t, ok := de[s]; ok {
			return t
		}
	}
	return s
}

func envLanguage() string {
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(k); v != "" && v != "C" && v != "POSIX" {
			return v
		}
	}
	return ""
}

var de = map[string]string{
	// interface
	"Disk":                               "Datenträger",
	"Refresh":                            "Aktualisieren",
	"Health (SMART)":                     "Gesundheit (SMART)",
	"Capacity: free space":               "Kapazität: freier Speicher",
	"Capacity: whole disk":               "Kapazität: ganzer Datenträger",
	"Benchmark":                          "Benchmark",
	"Cancel":                             "Abbrechen",
	"Cancelling...":                      "Breche ab ...",
	"Cannot list disks: ":                "Datenträger können nicht gelesen werden: ",
	"No disks found.":                    "Keine Datenträger gefunden.",
	"Error: ":                            "Fehler: ",
	"Capacity test (free space) on %s":   "Kapazitätstest (freier Speicher) auf %s",
	"Capacity test (whole disk) on %s":   "Kapazitätstest (ganzer Datenträger) auf %s",
	"Benchmark on %s":                    "Benchmark auf %s",
	"Erase disk?":                        "Datenträger löschen?",
	"Erase and test":                     "Löschen und testen",
	"Test running":                       "Test läuft",
	"The helper ended without a result.": "Der Hilfsprozess wurde ohne Ergebnis beendet.",
	"Cancel the running test and quit?\nA whole-disk test reformats the disk before it stops.":                                                                                                                     "Laufenden Test abbrechen und beenden?\nEin Test des ganzen Datenträgers formatiert ihn vor dem Beenden neu.",
	"ALL DATA on this disk will be erased:\n\n%s, %s\nSerial number: %s\nVolumes: %s\n\nEvery block is written and verified, then a new exFAT partition is created.\nLarge disks take several hours.\n\nContinue?": "ALLE DATEN auf diesem Datenträger werden gelöscht:\n\n%s, %s\nSeriennummer: %s\nLaufwerke: %s\n\nJeder Block wird beschrieben und geprüft, danach wird eine neue exFAT-Partition angelegt.\nGroße Datenträger brauchen mehrere Stunden.\n\nFortfahren?",
	"VeriDisk needs administrator rights for this step. Please enter your password.":                                                                                                                               "VeriDisk benötigt für diesen Schritt Administratorrechte. Bitte Passwort eingeben.",
	"pkexec not found, please start VeriDisk as root":                                                                                                                                                              "pkexec nicht gefunden, bitte VeriDisk als root starten",

	// command line
	"missing device, see 'veridisk list'":   "Gerät fehlt, siehe 'veridisk list'",
	"missing path of a mounted volume":      "Pfad eines eingehängten Laufwerks fehlt",
	"administrator or root rights required": "Administrator- oder root-Rechte erforderlich",
	"confirmation required, pass --yes":     "Bestätigung erforderlich, --yes angeben",
	"ALL DATA on %s will be erased:":        "ALLE DATEN auf %s werden gelöscht:",
	"Type YES to continue: ":                "Zum Fortfahren YES eingeben: ",
	"aborted, nothing was changed":          "abgebrochen, nichts wurde verändert",

	// progress
	"Preparing":  "Vorbereiten",
	"Writing":    "Schreiben",
	"Verifying":  "Prüfen",
	"Formatting": "Formatieren",
	"Reading":    "Lesen",

	// disk details
	"DEVICE":              "GERÄT",
	"SIZE":                "GRÖSSE",
	"BUS":                 "BUS",
	"MODEL":               "MODELL",
	"VOLUMES":             "LAUFWERKE",
	"(system)":            "(System)",
	"Model":               "Modell",
	"Serial number":       "Seriennummer",
	"Interface":           "Anschluss",
	"Capacity (reported)": "Kapazität (angegeben)",
	"Device":              "Gerät",
	"Removable":           "Wechselmedium",
	"yes":                 "ja",
	"free":                "frei",
	"Volume":              "Laufwerk",
	"This disk holds the running system. Capacity tests are disabled for it.": "Auf diesem Datenträger läuft das System. Kapazitätstests sind dafür gesperrt.",

	// capacity test
	"Cancelled, the result covers only the tested part.": "Abgebrochen, das Ergebnis gilt nur für den geprüften Teil.",
	"Write error: ":                                              "Schreibfehler: ",
	"Blocks that could not be written: %d":                       "Nicht schreibbare Blöcke: %d",
	"Nothing was tested.":                                        "Es wurde nichts geprüft.",
	"OK: %s tested, no errors.":                                  "OK: %s geprüft, keine Fehler.",
	"FAILED: %s of %s are corrupt, first error at %s.":           "FEHLER: %s von %s sind beschädigt, erster Fehler bei %s.",
	"Usable without errors: %s. The drive is fake or defective.": "Fehlerfrei nutzbar: %s. Der Datenträger ist gefälscht oder defekt.",
	"Space already in use was not tested.":                       "Bereits belegter Speicher wurde nicht geprüft.",
	"Reformatting failed, please format the disk manually: ":     "Neuformatierung fehlgeschlagen, bitte den Datenträger manuell formatieren: ",
	"Reformatted as exFAT with the safe size of %s.":             "Neu formatiert als exFAT mit der sicheren Größe %s.",
	"Reformatted as exFAT.":                                      "Neu formatiert als exFAT.",

	// benchmark
	"Test":       "Test",
	"Read MB/s":  "Lesen MB/s",
	"Write MB/s": "Schreiben MB/s",
	"SEQ = sequential, RND = random, T = parallel threads, 5 s per test.": "SEQ = sequenziell, RND = zufällig, T = parallele Threads, 5 s je Test.",
	"Cancelled.": "Abgebrochen.",

	// SMART
	"Health":            "Gesundheit",
	"Unknown":           "Unbekannt",
	"Good":              "Gut",
	"Caution":           "Vorsicht",
	"Bad":               "Schlecht",
	"Capacity":          "Kapazität",
	"Temperature":       "Temperatur",
	"Power-on hours":    "Betriebsstunden",
	"Power cycles":      "Einschaltvorgänge",
	"Wear":              "Verschleiß",
	"Available spare":   "Verfügbare Reserve",
	"Data read":         "Gelesene Daten",
	"Data written":      "Geschriebene Daten",
	"Unsafe shutdowns":  "Unsaubere Abschaltungen",
	"Media errors":      "Medienfehler",
	"Error log entries": "Fehlerprotokolleinträge",
	"Critical warning":  "Kritische Warnung",
	"Attribute":         "Attribut",
	"Value":             "Wert",
	"Worst":             "Schlechtester",
	"Threshold":         "Grenzwert",
	"Raw":               "Rohwert",
	"The drive provides no SMART data (common for USB sticks and memory cards).": "Der Datenträger liefert keine SMART-Daten (bei USB-Sticks und Speicherkarten üblich).",
}
