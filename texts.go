package movetoapplications

type dialogTexts struct {
	title, message, system, user, move, later, never string
}

// texts liefert die Dialogtexte ("de", "en", "" = Systemsprache).
func texts(lang string) dialogTexts {
	if lang == "" {
		lang = systemLang()
	}
	if lang == "de" {
		return dialogTexts{
			title:   "In den %s verschieben?",
			message: "%s läuft gerade aus „%s“. Soll die App in den %s verschoben werden?\n\nDort funktionieren Updates und Autostart zuverlässig. Die bisherige Kopie kommt in den Papierkorb.",
			system:  "Programme-Ordner",
			user:    "Programme-Ordner deines Benutzers",
			move:    "Verschieben",
			later:   "Später",
			never:   "Nicht mehr fragen",
		}
	}
	return dialogTexts{
		title:   "Move to the %s?",
		message: "%s is running from “%s”. Move it to the %s?\n\nUpdates and launch at login work reliably there. The current copy will be moved to the Trash.",
		system:  "Applications folder",
		user:    "Applications folder in your home folder",
		move:    "Move to Applications",
		later:   "Not Now",
		never:   "Don't Ask Again",
	}
}
