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

	// graphical interface
	"%d h %d min":   "%d Std. %d Min.",
	"%d min":        "%d Min.",
	"%s free of %s": "%s frei von %s",
	"%s of %s":      "%s von %s",
	"%s were checked without errors. The rest of the drive was not tested.": "%s wurden ohne Fehler geprüft. Der Rest des Datenträgers wurde nicht getestet.",
	"(reported)": "(angegeben)",
	"All %s were written and read back correctly.": "Alle %s wurden geschrieben und fehlerfrei zurückgelesen.",
	"All data on this drive will be erased.":       "Alle Daten auf diesem Datenträger werden gelöscht.",
	"Cancelled, no errors so far":                  "Abgebrochen, bisher keine Fehler",
	"Cancelled, only part of the tests ran.":       "Abgebrochen, nur ein Teil der Tests ist gelaufen.",
	"Capacity test: free space":                    "Kapazitätstest: freier Speicher",
	"Capacity test: whole drive":                   "Kapazitätstest: ganzer Datenträger",
	"Check health":                                 "Gesundheit prüfen",
	"Checks every single block and reformats the drive afterwards. The most thorough test, but it ERASES ALL DATA.": "Prüft jeden einzelnen Block und formatiert den Datenträger danach neu. Der gründlichste Test, aber er LÖSCHT ALLE DATEN.",
	"Choose a test":         "Test auswählen",
	"Clear":                 "Leeren",
	"Copied":                "Kopiert",
	"Copy":                  "Kopieren",
	"Corrupt":               "Beschädigt",
	"DRIVES":                "DATENTRÄGER",
	"Drives cannot be read": "Datenträger können nicht gelesen werden",
	"ERASE":                 "LÖSCHEN",
	"Erase and test...":     "Löschen und testen ...",
	"Erase drive and test?": "Datenträger löschen und testen?",
	"Error-free":            "Fehlerfrei",
	"Every block is written and verified, then a new exFAT partition is created. Large drives take several hours. Do not unplug the drive while the test runs.": "Jeder Block wird beschrieben und geprüft, danach wird eine neue exFAT-Partition angelegt. Große Datenträger brauchen mehrere Stunden. Den Datenträger während des Tests nicht abziehen.",
	"Everything written was read back correctly, but some blocks could not be written. The drive may be failing.":                                               "Alles Geschriebene wurde korrekt zurückgelesen, aber einige Blöcke ließen sich nicht schreiben. Der Datenträger könnte defekt werden.",
	"Failing, back up your data now": "Fällt aus, jetzt Daten sichern",
	"Fake or defective drive":        "Gefälscht oder defekt",
	"Fast SSD speed.":                "Schnelle SSD-Geschwindigkeit.",
	"Fills the free space with test data, reads it back and deletes it. Your files stay untouched.": "Füllt den freien Speicher mit Testdaten, liest sie zurück und löscht sie wieder. Deine Dateien bleiben unberührt.",
	"First error at": "Erster Fehler bei",
	"For internal disks and SSDs, the health check is the best place to start.": "Für eingebaute Festplatten und SSDs ist die Gesundheitsprüfung der beste Einstieg.",
	"For the system drive, the health check shows whether it is wearing out.":   "Beim Systemlaufwerk zeigt die Gesundheitsprüfung, ob es verschleißt.",
	"Genuine, no errors found":             "Echt, keine Fehler gefunden",
	"Healthy":                              "Gesund",
	"Is your drive genuine?":               "Ist dein Datenträger echt?",
	"Locked: this drive runs your system.": "Gesperrt: Auf diesem Datenträger läuft dein System.",
	"Measure speed":                        "Geschwindigkeit messen",
	"Measures read and write speed, sequential and random. Takes about a minute.":                                "Misst Lese- und Schreibgeschwindigkeit, sequenziell und zufällig. Dauert etwa eine Minute.",
	"Needs a mounted volume. Open the drive in your file manager first.":                                         "Braucht ein eingebundenes Laufwerk. Öffne den Datenträger zuerst im Dateimanager.",
	"New USB stick or memory card? Run a capacity test: it reveals fake sizes that every file manager believes.": "Neuer USB-Stick oder neue Speicherkarte? Mach einen Kapazitätstest: Er deckt gefälschte Größen auf, die jeder Dateimanager glaubt.",
	"New drives appear automatically.":                                                                           "Neue Datenträger erscheinen automatisch.",
	"New partition":                                                                                              "Neue Partition",
	"No drive found":                                                                                             "Kein Datenträger gefunden",
	"No drives found yet. Plug in a USB stick, memory card or disk.":                                             "Noch keine Datenträger gefunden. Schließe einen USB-Stick, eine Speicherkarte oder eine Festplatte an.",
	"No health data available":                                                                                   "Keine Gesundheitsdaten verfügbar",
	"No results yet. Choose a test above; results appear here and stay until you close VeriDisk.":                "Noch keine Ergebnisse. Wähle oben einen Test; die Ergebnisse erscheinen hier und bleiben bis zum Schließen von VeriDisk.",
	"Nothing was measured":                                                                                       "Nichts gemessen",
	"Nothing was tested":                                                                                         "Nichts getestet",
	"Only %s of %s hold data reliably. Do not store anything important on this drive.":                           "Nur %s von %s speichern Daten zuverlässig. Lege nichts Wichtiges auf diesem Datenträger ab.",
	"It appears here automatically.":                                                                             "Er erscheint hier automatisch.",
	"Plug in a USB stick, memory card or disk.":                                                                  "Schließe einen USB-Stick, eine Speicherkarte oder eine Festplatte an.",
	"Read":                                   "Lesen",
	"Readable, but writing failed in places": "Lesbar, aber Schreibfehler an einigen Stellen",
	"Reads condition, temperature and operating hours from the drive. Changes nothing.": "Liest Zustand, Temperatur und Betriebsstunden aus. Verändert nichts.",
	"Reads up to %s, writes up to %s":                       "Liest bis %s, schreibt bis %s",
	"Reformatting failed, please format the disk manually.": "Neuformatierung fehlgeschlagen, bitte manuell formatieren.",
	"Results":               "Ergebnisse",
	"Save as file":          "Als Datei speichern",
	"Search again":          "Erneut suchen",
	"Showing signs of wear": "Zeigt Verschleiß",
	"Start test":            "Test starten",
	"Starting...":           "Startet ...",
	"System":                "System",
	"Technical details":     "Technische Details",
	"Tested":                "Geprüft",
	"The benchmark was cancelled before the first result.":                                                   "Der Benchmark wurde vor dem ersten Ergebnis abgebrochen.",
	"The drive itself reports that it is failing.":                                                           "Der Datenträger meldet selbst, dass er ausfällt.",
	"The drive reports no problems.":                                                                         "Der Datenträger meldet keine Probleme.",
	"The drive reports remapped sectors, media errors or high wear. Keep a backup and watch it.":             "Der Datenträger meldet umgelagerte Sektoren, Medienfehler oder hohen Verschleiß. Halte eine Sicherung bereit und behalte ihn im Auge.",
	"The drive was replaced or replugged after it was selected. Nothing was erased. Please select it again.": "Der Datenträger wurde nach der Auswahl getauscht oder neu eingesteckt. Es wurde nichts gelöscht. Bitte erneut auswählen.",
	"The password prompt was closed. This test needs administrator rights.":                                  "Die Passwortabfrage wurde geschlossen. Dieser Test braucht Administratorrechte.",
	"The test could not run":                                                                         "Der Test konnte nicht laufen",
	"The test stopped before any data was checked.":                                                  "Der Test endete, bevor Daten geprüft wurden.",
	"There is not enough free space. The benchmark needs at least 128 MB.":                           "Zu wenig freier Speicher. Der Benchmark braucht mindestens 128 MB.",
	"Type %s to confirm:":                                                                            "Zum Bestätigen %s eingeben:",
	"USB 2.0 speed. Fine for documents, slow for large files.":                                       "USB-2.0-Geschwindigkeit. Gut für Dokumente, langsam bei großen Dateien.",
	"USB 3 or SATA speed. Good for photos, videos and backups.":                                      "USB-3- oder SATA-Geschwindigkeit. Gut für Fotos, Videos und Sicherungen.",
	"USB sticks and memory cards usually report no SMART data. Use the capacity test to check them.": "USB-Sticks und Speicherkarten liefern meist keine SMART-Daten. Prüfe sie mit dem Kapazitätstest.",
	"Unknown drive": "Unbekannter Datenträger",
	"VeriDisk did not get administrator rights for this step.": "VeriDisk hat für diesen Schritt keine Administratorrechte erhalten.",
	"Very fast NVMe speed.": "Sehr schnelle NVMe-Geschwindigkeit.",
	"Write":                 "Schreiben",
	"about %s left":         "noch etwa %s",
	"corrupt":               "beschädigt",
	"error-free":            "fehlerfrei",
	"less than a minute":    "unter einer Minute",
	"none":                  "keiner",
	"smartctl from smartmontools is missing or failed. Install smartmontools and try again.": "smartctl aus smartmontools fehlt oder ist fehlgeschlagen. Bitte smartmontools installieren und erneut versuchen.",
	"Reallocated sectors": "Umgelagerte Sektoren",
	"Pending sectors":     "Schwebende Sektoren",
}
