// German interface (Setup → Language). The app is written in English; this
// translates what's on screen: text nodes and title/placeholder/aria-label
// attributes, also everything rendered later (a MutationObserver), plus the
// alert/confirm/prompt dialogs. Not translated: data (airport, sight and
// aircraft names), the plugin log, inputs, and quiz questions.
//
// Dictionary keys: '#' matches a number (kept as it is), '*' any text.
// Unknown text is split at ' · ' and leading/trailing symbols, and the
// pieces are looked up on their own - so "🏰 castle · 6" needs only
// "castle". Unknown text stays English.

const de = {
  // --- Navigation and frame
  'Companion app — talks to the X-Plane plugin on this machine only.': 'Companion-App — spricht nur mit dem X-Plane-Plugin auf diesem Rechner.',
  'Fly together': 'Gemeinsam fliegen',
  'In flight': 'Im Flug',
  'After the flight': 'Nach dem Flug',
  'Settings': 'Einstellungen',
  'Multiplayer': 'Multiplayer',
  'Evening check': 'Abend-Check',
  'Evening check - is everything ready for flying together?': 'Abend-Check - ist alles bereit zum gemeinsamen Fliegen?',
  'Shared Cockpit': 'Shared Cockpit',
  'Tours': 'Touren',
  'Map': 'Karte',
  'Airports': 'Flugplätze',
  'Checklists': 'Checklisten',
  'Landings': 'Landungen',
  'Debrief': 'Debriefing',
  'Logbook': 'Flugbuch',
  'Passport': 'Pass',
  'Pilot passport': 'Pilotenpass',
  'Explored': 'Erkundet',
  'Explored - fog of war': 'Erkundet - Nebel des Unbekannten',
  'Quiz': 'Quiz',
  'Pilot quiz': 'Pilotenquiz',
  'Profiles': 'Profile',
  'Setup': 'Einrichtung',
  'Diagnostics': 'Diagnose',
  'Collapse': 'Einklappen',
  'Expand': 'Ausklappen',
  'Collapse menu': 'Menü einklappen',
  'Expand menu': 'Menü ausklappen',
  'X-Plane is still loading — Create/Join/Start are disabled until it\'s done.': 'X-Plane lädt noch — Erstellen/Beitreten/Starten geht erst danach.',
  'This page couldn\'t be loaded (*': 'Diese Seite konnte nicht geladen werden (*',

  // --- Common words and buttons
  'Save': 'Speichern', 'Cancel': 'Abbrechen', 'Close': 'Schließen', 'Close (Esc)': 'Schließen (Esc)', 'Delete': 'Löschen',
  'Remove': 'Entfernen', 'Edit': 'Bearbeiten', 'Copy': 'Kopieren', 'Clear': 'Leeren', 'Open': 'Öffnen', 'Next': 'Weiter',
  'Back': 'Zurück', 'Next ›': 'Weiter', 'Stop': 'Stopp', 'Check': 'Prüfen', 'Check again': 'Erneut prüfen',
  'Checking...': 'Prüfe...', 'Details': 'Details', 'Discard': 'Verwerfen', 'Generate': 'Erzeugen', 'Suggest': 'Vorschlagen',
  'Show': 'Anzeigen', 'Show on map': 'Auf der Karte zeigen', 'Fit': 'Einpassen', 'All': 'Alle', 'Total': 'Gesamt',
  'Date': 'Datum', 'Time': 'Zeit', 'Name': 'Name', 'Type': 'Typ', 'Kind': 'Art', 'Category': 'Kategorie', 'Role': 'Rolle',
  'Aircraft': 'Flugzeug', 'Pilot': 'Pilot', 'Crew': 'Crew', 'With': 'Mit', 'When': 'Wann', 'From': 'Von', 'To': 'Nach',
  'Direction': 'Richtung', 'Destination': 'Ziel', 'Runway': 'Piste', 'Wind': 'Wind', 'Weather': 'Wetter', 'Route': 'Route',
  'Score': 'Punkte', 'Best': 'Beste', 'Hours': 'Stunden', 'Flights': 'Flüge', 'Countries': 'Länder', 'Continents': 'Kontinente',
  'Badges': 'Abzeichen', 'Stamps': 'Stempel', 'Records': 'Rekorde', 'Milestones': 'Meilensteine', 'Places': 'Orte',
  'Display': 'Anzeige', 'Value': 'Wert', 'Profile': 'Profil', 'Question': 'Frage', 'Round': 'Runde', 'Earned': 'Erreicht',
  'Planning': 'Planung', 'Preparing': 'Vorbereitung', 'Elevation': 'Höhe', 'Feature': 'Merkmal', 'Peer': 'Gegenstelle',
  'Visited': 'Besucht', 'Not yet': 'Noch nicht', 'Seen from above': 'Von oben gesehen', 'seen from above': 'von oben gesehen',
  'airports visited': 'Flugplätze besucht', 'country': 'Land', 'landings': 'Landungen', 'airborne': 'in der Luft', 'block': 'Block',
  'max': 'max', 'info': 'Info', 'ok': 'ok', 'warn': 'Warnung', 'North': 'Nord', 'South': 'Süd', 'East': 'Ost', 'West': 'West',
  'North-east': 'Nordost', 'North-west': 'Nordwest', 'South-east': 'Südost', 'South-west': 'Südwest',
  'Light': 'Hell', 'Dark': 'Dunkel', 'Zoom in': 'Hineinzoomen', 'Zoom out': 'Herauszoomen',
  'Drag to rotate map, click to reset north': 'Ziehen dreht die Karte, Klick richtet nach Norden aus',
  'Toggle attribution': 'Quellenangabe ein/aus', 'Data from': 'Daten von',
  'January': 'Januar', 'February': 'Februar', 'March': 'März', 'April': 'April', 'May': 'Mai', 'June': 'Juni', 'July': 'Juli',
  'August': 'August', 'September': 'September', 'October': 'Oktober', 'November': 'November', 'December': 'Dezember',
  'Germany': 'Deutschland', 'Switzerland': 'Schweiz', 'Bavaria': 'Bayern', 'North Rhine-Westphalia': 'Nordrhein-Westfalen',
  'Lake Constance': 'Bodensee', 'Lisbon to Moscow': 'Lissabon nach Moskau',
  'Europe': 'Europa', 'Africa': 'Afrika', 'Asia': 'Asien', 'North America': 'Nordamerika', 'South America': 'Südamerika',
  'Oceania': 'Ozeanien', 'Antarctica': 'Antarktis', 'Austria': 'Österreich', 'France': 'Frankreich', 'Netherlands': 'Niederlande',
  'Belgium': 'Belgien', 'Luxembourg': 'Luxemburg', 'Denmark': 'Dänemark', 'Poland': 'Polen', 'Czechia': 'Tschechien',
  'Italy': 'Italien', 'Spain': 'Spanien', 'United Kingdom': 'Vereinigtes Königreich', 'Ireland': 'Irland', 'Norway': 'Norwegen',
  'Sweden': 'Schweden', 'Finland': 'Finnland', 'Portugal': 'Portugal', 'Greece': 'Griechenland', 'Croatia': 'Kroatien',
  'Slovenia': 'Slowenien', 'Hungary': 'Ungarn', 'Slovakia': 'Slowakei', 'Iceland': 'Island', 'Morocco': 'Marokko',
  'Senegal': 'Senegal', 'United States': 'Vereinigte Staaten', 'Canada': 'Kanada',

  // --- Multiplayer
  'Multiplayer / Internet play': 'Multiplayer / Internet',
  'Server (host:port)': 'Server (Host:Port)',
  'Session code (leave blank to create a new one)': 'Sitzungscode (leer lassen für eine neue Sitzung)',
  'Session code (MASTER: leave blank to create one)': 'Sitzungscode (MASTER: leer lassen, um einen zu erzeugen)',
  'Create Session': 'Sitzung erstellen', 'Create': 'Erstellen', 'Join Session': 'Sitzung beitreten', 'Disconnect': 'Trennen',
  'Join as spectator (don\'t broadcast my own aircraft)': 'Als Zuschauer beitreten (eigenes Flugzeug nicht senden)',
  'Save this address': 'Adresse speichern', 'Save this address as:': 'Adresse speichern als:', 'Saved…': 'Gespeichert…',
  'Delete the selected saved address': 'Gespeicherte Adresse löschen', 'Remove saved address': 'Gespeicherte Adresse entfernen',
  'Enter a server address first.': 'Gib zuerst eine Serveradresse ein.',
  'no peers connected': 'keine Gegenstellen verbunden', 'not connected': 'nicht verbunden', 'not started': 'nicht gestartet',
  'Wingmen': 'Flügelmänner', 'Server RTT:': 'Server-Laufzeit:', 'Aircraft models (CSL):': 'Flugzeugmodelle (CSL):', 'Reload CSL': 'CSL neu laden',
  'Sync time & weather now': 'Zeit & Wetter jetzt abgleichen',
  'Weather changed on the host, or clocks drifted apart?': 'Wetter beim Gastgeber geändert oder Uhren auseinandergelaufen?',
  'Could not save address:': 'Adresse konnte nicht gespeichert werden:', 'Could not delete address:': 'Adresse konnte nicht gelöscht werden:',
  'Shared - everyone in your Multiplayer session sees it on their map.': 'Geteilt - alle in deiner Multiplayer-Sitzung sehen sie auf ihrer Karte.',
  'Stop sharing': 'Teilen beenden', 'Stopped sharing.': 'Teilen beendet.', 'Share with group': 'Mit der Gruppe teilen',
  'Someone': 'Jemand', 'shared a route:': 'hat eine Route geteilt:', 'You\'re sharing': 'Du teilst', 'with the group.': 'mit der Gruppe.',

  // --- Shared Cockpit
  'Start Shared Cockpit': 'Shared Cockpit starten', 'MASTER': 'MASTER', 'CLIENT': 'CLIENT',
  'Who\'s flying (click to take the controls)': 'Wer fliegt (Klick übernimmt die Steuerung)',
  'Co-pilot is flying · take controls': 'Der Co-Pilot fliegt · Steuerung übernehmen', 'take the controls': 'Steuerung übernehmen',
  'I fly now': 'Ich fliege jetzt', 'You are flying': 'Du fliegst',
  'Take the controls? You become the pilot flying (MASTER) and your co-pilot follows your aircraft.': 'Steuerung übernehmen? Du wirst Pilot Flying (MASTER), und dein Co-Pilot folgt deinem Flugzeug.',
  'Both of you can work every switch, radio and the autopilot - the pilot flying\'s aircraft is the reference. Yoke and power levers belong to the pilot flying.': 'Ihr könnt beide jeden Schalter, jedes Funkgerät und den Autopiloten bedienen - das Flugzeug des Pilot Flying ist die Referenz. Steuerhorn und Leistungshebel gehören dem Pilot Flying.',
  'Bring both cockpits back in line': 'Beide Cockpits wieder angleichen',
  'The co-pilot (whoever joins as CLIENT) sits in the right seat': 'Der Co-Pilot (wer als CLIENT beitritt) sitzt rechts',
  'Master link:': 'Verbindung zum Master:', 'Aircraft mismatch: you\'re flying': 'Unterschiedliche Flugzeuge: du fliegst',
  'The two cockpits use different profiles for this aircraft - make sure both have the same one (Profiles page).': 'Die beiden Cockpits nutzen unterschiedliche Profile für dieses Flugzeug - beide brauchen dasselbe (Seite Profile).',
  '- the Shared Cockpit dataref profile may not match your aircraft.': '- das Shared-Cockpit-Profil passt evtl. nicht zu deinem Flugzeug.',

  // --- Setup
  'X-Plane installation folder': 'X-Plane-Installationsordner', 'Not set — choose your X-Plane folder': 'Nicht gesetzt — wähle deinen X-Plane-Ordner',
  'Choose…': 'Auswählen…', 'Install / Update Plugin': 'Plugin installieren / aktualisieren', 'Setup assistant': 'Einrichtungs-Assistent',
  'Walks you through X-Plane folder, plugin, callsign and server': 'Führt dich durch X-Plane-Ordner, Plugin, Rufzeichen und Server',
  'choose your X-Plane folder, then install the plugin': 'wähle deinen X-Plane-Ordner und installiere dann das Plugin',
  'ready to install/update': 'bereit zum Installieren/Aktualisieren', 'installing…': 'installiere…',
  'installed — restart X-Plane to load it': 'installiert — X-Plane neu starten, um es zu laden',
  'Installed:': 'Installiert:', 'Available (bundled with this app):': 'Verfügbar (in dieser App enthalten):',
  'Currently loaded in X-Plane:': 'Gerade in X-Plane geladen:', '(restart X-Plane to load a newer install)': '(X-Plane neu starten, um eine neuere Installation zu laden)',
  'X-Plane may load one of these other plugin copies instead - close X-Plane and delete them:': 'X-Plane lädt evtl. stattdessen eine dieser anderen Plugin-Kopien - X-Plane schließen und sie löschen:',
  'not installed': 'nicht installiert', 'unknown (plugin not seen yet)': 'unbekannt (Plugin noch nicht gesehen)',
  'Preferences': 'Einstellungen', 'Callsign (shown to others; empty = your aircraft\'s tail number)': 'Rufzeichen (für die anderen sichtbar; leer = Kennzeichen deines Flugzeugs)',
  'Show callsign labels and map icons for other aircraft in X-Plane': 'Rufzeichen und Kartensymbole anderer Flugzeuge in X-Plane anzeigen',
  'Sync time & weather — the session creator shares theirs, everyone else takes it over once when joining': 'Zeit & Wetter abgleichen — wer die Sitzung erstellt, teilt seine, alle anderen übernehmen sie einmal beim Beitreten',
  'Direct peer-to-peer connection — turn off if you keep losing each other; everything then goes through the server': 'Direkte Peer-to-Peer-Verbindung — ausschalten, wenn ihr euch ständig verliert; dann läuft alles über den Server',
  'Debug logging — write position and peer updates to X-Plane\'s Log.txt every few seconds (for bug reports)': 'Debug-Protokoll — schreibt alle paar Sekunden Positionen und Gegenstellen in X-Planes Log.txt (für Fehlerberichte)',
  'Approach Coach — callouts in the sim whether your approach is stable (# ft gate; speed, sink rate, bank, gear, ILS). Also in X-Plane: Plugins › XPMultiCrew, or bind the command': 'Approach Coach — Ansagen im Sim, ob dein Anflug stabil ist (#-ft-Gate; Fahrt, Sinkrate, Querlage, Fahrwerk, ILS). Auch in X-Plane: Plugins › XPMultiCrew, oder den Befehl',
  'to a key': 'auf eine Taste legen',
  'Available while X-Plane is running with plugin v# or newer.': 'Verfügbar, solange X-Plane mit Plugin v# oder neuer läuft.',
  'Could not save settings:': 'Einstellungen konnten nicht gespeichert werden:',
  'Update available:': 'Update verfügbar:', 'Update & Restart': 'Aktualisieren & neu starten', 'Updating…': 'Aktualisiere…',
  'Update failed:': 'Update fehlgeschlagen:', 'update check failed, retrying in # min:': 'Update-Prüfung fehlgeschlagen, neuer Versuch in # Min.:',
  'A Multiplayer or Shared Cockpit session looks active. Updating restarts this app and drops its *': 'Eine Multiplayer- oder Shared-Cockpit-Sitzung scheint aktiv. Das Update startet die App neu und trennt ihre *',

  // --- Evening check
  'Before you meet your buddy: X-Plane folder, plugin, aircraft models, your servers and - once you\'re connected - your buddy\'s plugin and the link. Best run with X-Plane started and a flight loaded; your buddy runs it on their side too.': 'Bevor ihr euch trefft: X-Plane-Ordner, Plugin, Flugzeugmodelle, deine Server und - sobald ihr verbunden seid - das Plugin deines Kumpels und die Verbindung. Am besten mit gestartetem X-Plane und geladenem Flug; dein Kumpel macht den Check auf seiner Seite auch.',
  'All set': 'Alles bereit', 'Almost': 'Fast',
  'Nothing in the way - have a good flight!': 'Nichts im Weg - guten Flug!',
  'Works, but have a look at the yellow points.': 'Läuft, aber schau dir die gelben Punkte an.',
  'Fix the red points first - otherwise flying together won’t work.': 'Erst die roten Punkte beheben - sonst klappt das gemeinsame Fliegen nicht.',
  'X-Plane folder': 'X-Plane-Ordner', 'Plugin installed': 'Plugin installiert', 'X-Plane running': 'X-Plane läuft',
  'Aircraft models (CSL)': 'Flugzeugmodelle (CSL)', 'Old plugin copies': 'Alte Plugin-Kopien', 'Direct connection': 'Direkte Verbindung',
  'Server latency': 'Server-Laufzeit', 'Shared Cockpit aircraft': 'Shared-Cockpit-Flugzeug', 'Session': 'Sitzung', 'Rendezvous server': 'Rendezvous-Server',
  'Server *': 'Server *', 'Buddy *': 'Kumpel *',
  'No X-Plane folder chosen yet.': 'Noch kein X-Plane-Ordner gewählt.',
  'Choose your X-Plane 12 folder under Setup.': 'Wähle deinen X-Plane-12-Ordner unter Einrichtung.',
  'The folder * isn\'t there (drive not mounted?).': 'Der Ordner * ist nicht da (Laufwerk nicht eingebunden?).',
  'Connect the drive or choose the folder again under Setup.': 'Laufwerk verbinden oder den Ordner unter Einrichtung neu wählen.',
  'The XPMultiCrew plugin isn\'t installed in this X-Plane.': 'Das XPMultiCrew-Plugin ist in diesem X-Plane nicht installiert.',
  'Install it - X-Plane must not be running.': 'Installiere es - X-Plane darf dabei nicht laufen.',
  'Installed *, this app brings *.': 'Installiert ist *, diese App bringt *.',
  'Install the plugin again (with X-Plane closed) so both match.': 'Installiere das Plugin erneut (X-Plane geschlossen), damit beide gleich sind.',
  'Installed * is newer than the * this app brings.': 'Installiert ist *, neuer als das * dieser App.',
  'Update this companion app so both match (don\'t install its older plugin).': 'Aktualisiere diese Companion-App, damit beide gleich sind (nicht ihr älteres Plugin installieren).',
  'Found: *': 'Gefunden: *',
  'Remove these folders from Resources/plugins - two copies fight over the same port.': 'Entferne diese Ordner aus Resources/plugins - zwei Kopien streiten sich um denselben Port.',
  'X-Plane isn\'t running (or the plugin didn\'t load).': 'X-Plane läuft nicht (oder das Plugin wurde nicht geladen).',
  'Start X-Plane and run the check again for the in-sim checks.': 'Starte X-Plane und prüfe erneut für die Prüfungen im Sim.',
  'X-Plane runs plugin *, but * is installed.': 'X-Plane hat Plugin * geladen, installiert ist aber *.',
  'Restart X-Plane to load the new plugin.': 'Starte X-Plane neu, um das neue Plugin zu laden.',
  'Plugin * is loaded, X-Plane is still loading the flight.': 'Plugin * ist geladen, X-Plane lädt noch den Flug.',
  'Plugin *, flight loaded.': 'Plugin *, Flug geladen.',
  'Without models you won\'t see your buddy. Reinstall the plugin, then reload the models.': 'Ohne Modelle siehst du deinen Kumpel nicht. Plugin neu installieren, dann die Modelle neu laden.',
  'No models loaded - your buddy would be invisible.': 'Keine Modelle geladen - dein Kumpel wäre unsichtbar.',
  'Reload the models; if that doesn\'t help, install the plugin again.': 'Lade die Modelle neu; hilft das nicht, installiere das Plugin erneut.',
  'Not loaded yet - they load with the first flight.': 'Noch nicht geladen - sie laden mit dem ersten Flug.',
  '# model(s) loaded': '# Modell(e) geladen',
  'No server saved.': 'Kein Server gespeichert.', 'Add your server (host:port) on the Multiplayer page.': 'Trag deinen Server (Host:Port) auf der Multiplayer-Seite ein.',
  'Answers in # ms.': 'Antwortet in # ms.', 'Doesn\'t answer: *.': 'Antwortet nicht: *.',
  'If you start it only when needed: start it now. Otherwise check host, port and your internet connection.': 'Wenn du ihn nur bei Bedarf startest: jetzt starten. Sonst Host, Port und Internetverbindung prüfen.',
  'refused': 'abgelehnt', 'name not found': 'Name nicht gefunden', 'no answer within # s': 'keine Antwort innerhalb von # s',
  'something else answers on this port': 'auf diesem Port antwortet etwas anderes', 'not host:port': 'kein Host:Port',
  'Direct P2P is switched off - everything goes through the server.': 'Direktes P2P ist aus - alles läuft über den Server.',
  'Fine if direct didn\'t work for you; switch it on under Setup for lower latency.': 'In Ordnung, falls direkt bei euch nicht ging; unter Einrichtung einschalten für weniger Verzögerung.',
  '# % packet loss': '# % Paketverlust', 'direct': 'direkt', 'relay': 'über Server',
  'older plugin (data format v#, yours v#)': 'älteres Plugin (Datenformat v#, deins v#)',
  'newer plugin (data format v#, yours v#)': 'neueres Plugin (Datenformat v#, deins v#)',
  'Your buddy should update XPMultiCrew - some things (e.g. ground height) only work when both match.': 'Dein Kumpel sollte XPMultiCrew aktualisieren - manches (z. B. Bodenhöhe) klappt nur, wenn beide gleich sind.',
  'Update your XPMultiCrew to the same version as your buddy.': 'Aktualisiere dein XPMultiCrew auf die Version deines Kumpels.',
  'A lot of packets get lost - close downloads/streams, or try with direct P2P off (relay).': 'Viele Pakete gehen verloren - Downloads/Streams schließen oder direktes P2P ausschalten (über Server).',
  '# ms to the server.': '# ms zum Server.',
  'High - other aircraft may jump a little. A server closer to both of you helps.': 'Hoch - andere Flugzeuge können etwas springen. Ein Server näher an euch beiden hilft.',
  'Both must load the same aircraft for Shared Cockpit.': 'Für Shared Cockpit müssen beide dasselbe Flugzeug laden.',
  'Not connected yet - the buddy checks show up once you\'re in a session.': 'Noch nicht verbunden - die Kumpel-Prüfungen erscheinen, sobald ihr in einer Sitzung seid.',
  'Install plugin': 'Plugin installieren', 'Reload models': 'Modelle neu laden', 'Open Setup': 'Einrichtung öffnen',
  'Installed - restart X-Plane': 'Installiert - X-Plane neu starten', 'Check failed': 'Prüfung fehlgeschlagen',

  // --- Setup assistant
  'Welcome to XPMultiCrew': 'Willkommen bei XPMultiCrew',
  'Fly X-Plane # together with your friends - each in their own aircraft (': 'Flieg X-Plane # zusammen mit deinen Freunden - jeder im eigenen Flugzeug (',
  '), or both in the same cockpit (': ') oder beide im selben Cockpit (',
  'This assistant gets you ready in about two minutes: find X-Plane, install the plugin, pick a callsign and add a server.': 'Dieser Assistent macht dich in etwa zwei Minuten startklar: X-Plane finden, Plugin installieren, Rufzeichen wählen und einen Server eintragen.',
  'Let\'s go': 'Los geht\'s', 'Skip assistant': 'Assistent überspringen',
  'Where is X-Plane 12?': 'Wo ist X-Plane 12?', 'Found on this computer:': 'Auf diesem Computer gefunden:', 'Your folder:': 'Dein Ordner:',
  'No X-Plane found automatically.': 'Kein X-Plane automatisch gefunden.', 'Choose another folder…': 'Anderen Ordner wählen…',
  'Choose your X-Plane folder first.': 'Wähle zuerst deinen X-Plane-Ordner.',
  'Install the plugin': 'Plugin installieren', 'The plugin is what lets X-Plane talk to the others. This app brings': 'Über das Plugin spricht X-Plane mit den anderen. Diese App bringt',
  ', installed is': ', installiert ist', 'Install again': 'Erneut installieren', 'Installed.': 'Installiert.',
  'Already up to date - you can go on.': 'Schon aktuell - du kannst weitermachen.', 'Install the plugin first.': 'Installiere zuerst das Plugin.',
  'X-Plane is running - close it before installing.': 'X-Plane läuft - vor dem Installieren schließen.',
  'Installed is plugin': 'Installiert ist Plugin', '- newer than the': '- neuer als das',
  'this app brings. Nothing to do here; update this app when you can.': 'dieser App. Hier gibt es nichts zu tun; aktualisiere die App, wenn du magst.',
  'Your callsign': 'Dein Rufzeichen',
  'Shown to the others above your aircraft and in their lists. Up to 8 letters and digits - leave it empty to use your aircraft\'s tail number.': 'Die anderen sehen es über deinem Flugzeug und in ihren Listen. Bis zu 8 Buchstaben und Ziffern - leer lassen für das Kennzeichen deines Flugzeugs.',
  'Your server': 'Dein Server',
  'To find each other over the internet you need a rendezvous server - usually the one whoever organises the evening runs. Ask your buddy for its address.': 'Um euch übers Internet zu finden, braucht ihr einen Rendezvous-Server - meist den von dem, der den Abend organisiert. Frag deinen Kumpel nach der Adresse.',
  'Already saved:': 'Schon gespeichert:',
  'You can skip this and add one later on the Multiplayer page. On the same network (LAN) you don\'t need one.': 'Du kannst das überspringen und später auf der Multiplayer-Seite einen eintragen. Im selben Netzwerk (LAN) braucht ihr keinen.',
  'The address should look like host:port, e.g. example.org:45000.': 'Die Adresse sollte so aussehen: Host:Port, z. B. example.org:45000.',
  'Ready!': 'Fertig!', 'Next time you fly together:': 'Wenn ihr das nächste Mal zusammen fliegt:',
  'Start X-Plane and load a flight.': 'Starte X-Plane und lade einen Flug.',
  'Open the': 'Öffne den', '- it tells you if anything\'s missing.': '- er sagt dir, ob etwas fehlt.',
  'One of you creates a session on the': 'Einer von euch erstellt eine Sitzung auf der Seite',
  '(or Shared Cockpit) page and sends the code; the others join with it.': '(oder Shared Cockpit) und schickt den Code; die anderen treten damit bei.',
  'Open Evening check': 'Abend-Check öffnen',

  // --- Map and route
  'Mini map': 'Mini-Karte',
  'Only the map, small, in a corner in front of X-Plane - corner and size are in Setup → Preferences':
    'Nur die Karte, klein, in einer Ecke vor X-Plane - Ecke und Größe unter Setup → Einstellungen',
  'Back to the normal view': 'Zurück zur normalen Ansicht', 'Drag to resize': 'Ziehen, um die Größe zu ändern',
  'Mini map: corner': 'Mini-Karte: Ecke', 'Mini map: size': 'Mini-Karte: Größe',
  'Top left': 'Oben links', 'Top right': 'Oben rechts', 'Bottom left': 'Unten links', 'Bottom right': 'Unten rechts',
  'Small (# × #)': 'Klein (# × #)', 'Medium (# × #)': 'Mittel (# × #)', 'Large (# × #)': 'Groß (# × #)',
  'As last dragged': 'Wie zuletzt gezogen',
  'Map style': 'Kartenstil', 'Follow me': 'Mir folgen', 'Show everyone': 'Alle zeigen', 'Where to?': 'Wohin?', 'Measure': 'Messen',
  'VFR chart (OFM)': 'VFR-Karte (OFM)', 'VFR points & navaids': 'VFR-Punkte & Funkfeuer', 'Airspaces': 'Lufträume',
  'Airspace warnings': 'Luftraumwarnungen', 'Tracks': 'Tracks', 'Clear tracks': 'Tracks löschen',
  'Real VFR charts from open flightmaps (most of Europe) - zoom in to see them': 'Echte VFR-Karten von open flightmaps (großer Teil Europas) - hineinzoomen zum Anzeigen',
  'Click two points for course and distance': 'Zwei Punkte anklicken für Kurs und Entfernung',
  'Cruise ft': 'Reiseflug ft', 'TAS kt': 'TAS kt', 'Auto route': 'Automatische Route', 'ICAO': 'ICAO',
  'Avoid controlled airspace (C/D/CTR)': 'Kontrollierten Luftraum meiden (C/D/CTR)', 'Avoid controlled airspace': 'Kontrollierten Luftraum meiden',
  'Radio nav (no GPS)': 'Funknavigation (kein GPS)',
  'Only VORs, NDBs and airports as waypoints; points in between get a radial/DME from the nearest VOR': 'Nur VORs, NDBs und Flugplätze als Wegpunkte; Punkte dazwischen bekommen Radial/DME vom nächsten VOR',
  'Plan a VFR route between the two airports at the cruise altitude above': 'Plant eine VFR-Route zwischen den beiden Flugplätzen in der Reiseflughöhe oben',
  'No waypoints yet.': 'Noch keine Wegpunkte.', 'Export to GPS': 'Ins GPS exportieren', 'Weather briefing': 'Wetterbriefing',
  'Sights': 'Sehenswürdigkeiten', 'Undo last': 'Letzten rückgängig', 'Import .fms': '.fms importieren', 'SimBrief': 'SimBrief',
  'Load your latest SimBrief flight plan (Shift-click: other SimBrief user)': 'Deinen neuesten SimBrief-Flugplan laden (Umschalt-Klick: anderer SimBrief-Nutzer)',
  'Click the map to add waypoints - airports, VFR reporting points, VORs and NDBs snap in.': 'Klick in die Karte für Wegpunkte - Flugplätze, VFR-Meldepunkte, VORs und NDBs rasten ein.',
  'No wind data yet (X-Plane not running?) - times without wind.': 'Noch keine Winddaten (X-Plane läuft nicht?) - Zeiten ohne Wind.',
  'e.g. Rhein tour': 'z. B. Rheintour', 'Remove all waypoints?': 'Alle Wegpunkte entfernen?',
  'Add at least two waypoints first.': 'Füge zuerst mindestens zwei Wegpunkte hinzu.',
  'Replace the current route with an automatic one?': 'Aktuelle Route durch eine automatische ersetzen?',
  'Replace the current route with your SimBrief plan?': 'Aktuelle Route durch deinen SimBrief-Plan ersetzen?',
  'Your SimBrief username or pilot ID (simbrief.com → Account Settings):': 'Dein SimBrief-Benutzername oder deine Pilot-ID (simbrief.com → Account Settings):',
  'Loading your latest SimBrief plan...': 'Lade deinen neuesten SimBrief-Plan...',
  'Enter a departure and a destination airport (ICAO).': 'Gib einen Abflug- und einen Zielflugplatz ein (ICAO).',
  'Auto route failed:': 'Automatische Route fehlgeschlagen:', 'Auto route:': 'Automatische Route:', 'Export failed:': 'Export fehlgeschlagen:',
  'Import failed:': 'Import fehlgeschlagen:', 'Briefing failed:': 'Briefing fehlgeschlagen:', 'Sights lookup failed:': 'Suche nach Sehenswürdigkeiten fehlgeschlagen:',
  'METARs, TAFs, winds aloft and cloud bases along the route': 'METARs, TAFs, Höhenwinde und Wolkenuntergrenzen entlang der Route',
  'Fetching METARs, TAFs, winds aloft and terrain...': 'Hole METARs, TAFs, Höhenwinde und Gelände...',
  'No briefing yet.': 'Noch kein Briefing.', 'No weather warnings for the planned altitudes.': 'Keine Wetterwarnungen für die geplanten Höhen.',
  'Plan a route first - the briefing covers the weather along it.': 'Plane zuerst eine Route - das Briefing deckt das Wetter entlang der Route ab.',
  'The route changed since this briefing - press ↻ to update it.': 'Die Route hat sich seit dem Briefing geändert - ↻ drücken zum Aktualisieren.',
  'Wind per leg': 'Wind pro Abschnitt', 'Use sim wind': 'Sim-Wind verwenden',
  'Wind direction, magnetic (as in the ATIS)': 'Windrichtung, missweisend (wie im ATIS)', 'Wind speed in knots': 'Windgeschwindigkeit in Knoten',
  'type a wind (e.g. from the ATIS) - the sim only knows the wind where you are': 'Wind eingeben (z. B. aus dem ATIS) - der Sim kennt nur den Wind an deiner Position',
  'sim wind at your aircraft': 'Sim-Wind an deinem Flugzeug',
  'Yellow: planned altitude · brown: highest ground within 1 NM · grey: cloud base (BKN/OVC) · dots: stations by category': 'Gelb: geplante Höhe · braun: höchstes Gelände im Umkreis von 1 NM · grau: Wolkenuntergrenze (BKN/OVC) · Punkte: Stationen nach Kategorie',
  'Sights along the route': 'Sehenswürdigkeiten entlang der Route',
  'Castles, lakes, mountains, lighthouses... near the route': 'Burgen, Seen, Berge, Leuchttürme... nahe der Route',
  'Plan a route first - sights are looked up along it.': 'Plane zuerst eine Route - die Sehenswürdigkeiten werden entlang der Route gesucht.',
  'Looking up sights on the way...': 'Suche Sehenswürdigkeiten unterwegs...', 'No sights loaded yet.': 'Noch keine Sehenswürdigkeiten geladen.',
  'Nothing well known within 8 NM of the route.': 'Nichts Bekanntes im Umkreis von 8 NM der Route.',
  'The route changed - press ↻ to look again.': 'Die Route hat sich geändert - ↻ drücken für eine neue Suche.',
  'Look again': 'Erneut suchen', 'as waypoint': 'als Wegpunkt', 'on the way': 'unterwegs',
  'Where to tonight?': 'Wohin heute Abend?', 'Destination ideas for tonight\'s flight': 'Zielideen für den Flug heute Abend',
  'Start from': 'Start ab', 'Start airport': 'Startflugplatz', 'Enter where you start and how much time you have.': 'Gib ein, wo du startest und wie viel Zeit du hast.',
  'Round trip (back home tonight)': 'Rundflug (heute Abend zurück nach Hause)', 'Round trip (back home)': 'Rundflug (zurück nach Hause)',
  'One way to...': 'Einfach nach...', 'Explore in a direction': 'In eine Richtung erkunden', 'Other ideas': 'Andere Ideen',
  'Looking at airports, weather and daylight...': 'Prüfe Flugplätze, Wetter und Tageslicht...', 'Use as my route': 'Als meine Route verwenden',
  'Min runway m': 'Min. Piste m', 'Min rwy m': 'Min. Piste m', 'Sunset at': 'Sonnenuntergang um',
  'Airports not shown:': 'Nicht angezeigte Flugplätze:', 'Nearby:': 'In der Nähe:',
  'Base map not reachable (offline?) - tracks are drawn without it.': 'Grundkarte nicht erreichbar (offline?) - Tracks werden ohne sie gezeichnet.',
  'The map could not be started.': 'Die Karte konnte nicht gestartet werden.',
  'The map is taking unusually long to load - no internet connection, or the map engine couldn\'t start in this system\'s webview.': 'Die Karte lädt ungewöhnlich lange - keine Internetverbindung, oder die Karten-Engine startet in diesem System nicht.',
  'Class A': 'Klasse A', 'Class B': 'Klasse B', 'Class C': 'Klasse C', 'Class D': 'Klasse D', 'Control zone': 'Kontrollzone',
  'Danger area': 'Gefahrengebiet', 'Prohibited area': 'Flugbeschränkungsgebiet (Verbot)', 'Restricted area': 'Flugbeschränkungsgebiet',
  'needs a clearance': 'braucht eine Freigabe', 'Ahead in': 'Voraus in',

  // --- Airports
  'ICAO or name, e.g. EDDF': 'ICAO oder Name, z. B. EDDF', 'Charts ↗': 'Karten ↗',
  'Opens chartfox.org in your browser - official charts, free account needed': 'Öffnet chartfox.org im Browser - offizielle Karten, kostenloses Konto nötig',
  'Airport diagram': 'Flugplatzplan', 'Frequencies': 'Frequenzen', 'No frequencies listed.': 'Keine Frequenzen eingetragen.',
  'Drawn from X-Plane\'s scenery data - scroll to zoom, drag to move. Not for real-world navigation.': 'Aus X-Planes Szeneriedaten gezeichnet - scrollen zum Zoomen, ziehen zum Verschieben. Nicht für die reale Navigation.',
  'No land runways (heliport or seaplane base).': 'Keine Landpisten (Hubschrauberlandeplatz oder Wasserflugplatz).', 'Helipad': 'Hubschrauberlandeplatz',
  'Runway wind': 'Pistenwind', 'Details, runways & diagram →': 'Details, Pisten & Plan →',
  'Needed': 'Benötigt', 'T/O': 'Start', 'best for wind and length': 'beste für Wind und Länge', 'best for wind': 'beste für Wind',
  'Needed: distance over 50 ft for your aircraft, a rough estimate - not the POH.': 'Benötigt: Strecke über 50 ft für dein Flugzeug, grob geschätzt - nicht das Handbuch.',
  '(from the sim)': '(aus dem Sim)', '(ISA - you are not here)': '(ISA - du bist nicht hier)',
  'Green: plenty of room, yellow: tight, red: too short.': 'Grün: viel Platz, Gelb: knapp, Rot: zu kurz.',
  'With X-Plane running, the takeoff and landing distance your aircraft needs is shown per runway.': 'Läuft X-Plane, steht hier je Piste die Start- und Landestrecke, die dein Flugzeug braucht.',
  'Taxi guidance': 'Rollführung', 'My aircraft': 'Mein Flugzeug', 'Plan route': 'Route planen', 'Show in X-Plane': 'In X-Plane zeigen',
  'Lights in X-Plane': 'Lichter in X-Plane', 'RWY * (best)': 'RWY * (beste)', 'Light this route in X-Plane': 'Diese Route in X-Plane leuchten lassen',
  'Plan a route over the taxiways - lit in X-Plane right away when your aircraft is here': 'Route über die Rollwege planen - leuchtet sofort in X-Plane, wenn dein Flugzeug hier steht',
  'Also in X-Plane: Plugins → XPMultiCrew → Follow the Greens, or bind a key to xpmulticrew/taxi_guide_toggle': 'Auch in X-Plane: Plugins → XPMultiCrew → Follow the Greens, oder eine Taste auf xpmulticrew/taxi_guide_toggle legen',
  'Follow the Greens: green lights ahead of you up to a red stop bar before each runway - stop at the bar and it goes out. Switch it in X-Plane under Plugins → XPMultiCrew, or bind a key to': 'Follow the Greens: grüne Lichter vor dir bis zu einem roten Haltebalken vor jeder Piste - halte davor an, dann geht er aus. In X-Plane schaltbar unter Plugins → XPMultiCrew, oder leg eine Taste auf',
  'To * via *, # km': 'Nach * über *, # km', 'To * direct, # km': 'Nach * direkt, # km', 'stop bars: *': 'Haltebalken: *',
  'in X-Plane: # of # m': 'in X-Plane: # von # m', 'in X-Plane: # of # m (lights switched off)': 'in X-Plane: # von # m (Lichter aus)',
  'arrived': 'angekommen', 'not sent to X-Plane yet': 'noch nicht an X-Plane geschickt', 'A route is lit in X-Plane (# m).': 'In X-Plane leuchtet eine Route (# m).',
  'X-Plane isn\'t sending a position - pick a parking position as the start.': 'X-Plane sendet keine Position - wähl eine Parkposition als Start.',
  'your aircraft isn\'t on this airport - pick a parking position as the start': 'dein Flugzeug ist nicht auf diesem Flugplatz - wähl eine Parkposition als Start',
  'this airport has no taxi route network in X-Plane\'s data - no guidance possible': 'dieser Flugplatz hat in X-Planes Daten kein Rollwegnetz - keine Rollführung möglich',
  'no taxi route found (the network may be disconnected or one-way)': 'keine Rollroute gefunden (das Netz ist vielleicht unterbrochen oder eine Einbahnstraße)',
  'choose a runway or a parking position as the destination': 'wähl eine Piste oder Parkposition als Ziel',
  'route too long for the sim (more than ~300 corners)': 'Route zu lang für den Sim (mehr als ~300 Ecken)',

  // --- Live profile under the map
  'Vertical profile of the route: ground, plan, where you flew, top of descent': 'Höhenprofil der Route: Gelände, Plan, wo du geflogen bist, Sinkflugbeginn',
  'plan': 'Plan', 'flown': 'geflogen', 'ground ±1 NM': 'Gelände ±1 NM',
  'Plan a route (Route button) - the profile shows the ground along it, your planned and flown altitude.': 'Plane eine Route (Knopf Route) - das Profil zeigt das Gelände darunter, deine geplante und geflogene Höhe.',
  'Reading the terrain along the route...': 'Lese das Gelände entlang der Route...', 'Terrain unavailable: *': 'Gelände nicht verfügbar: *',
  'Highest ground next # NM: # ft (# ft below you)': 'Höchstes Gelände nächste # NM: # ft (# ft unter dir)',
  'Terrain ahead: # ft in # NM - you are at # ft': 'Gelände voraus: # ft in # NM - du bist auf # ft',
  'Terrain ahead: # ft right here - you are at # ft': 'Gelände voraus: # ft direkt hier - du bist auf # ft',
  '# ft above the #° path - descend (~# fpm keeps it)': '# ft über dem #°-Pfad - sinken (~# fpm halten ihn)', 'On the descent': 'Im Sinkflug',
  '# NM with less than # ft above the ground': '# NM mit weniger als # ft über Grund', 'Less than # ft above the ground here': 'Hier weniger als # ft über Grund',

  // --- Tours and historic routes
  'Fly real routes from aviation history, with the story of every leg': 'Flieg echte Routen aus der Luftfahrtgeschichte, mit der Geschichte jedes Abschnitts',
  'Historic routes': 'Historische Routen', 'New tour': 'Neue Tour', 'Tour name': 'Tourname', 'Legs (evenings)': 'Abschnitte (Abende)',
  'Hours per evening': 'Stunden pro Abend', 'TAS kt (slower aircraft)': 'TAS kt (langsameres Flugzeug)', 'The slower aircraft': 'Das langsamere Flugzeug',
  'e.g. Alps with Marco': 'z. B. Alpen mit Marco', 'Start empty': 'Leer beginnen', 'Import code': 'Code importieren',
  'Paste a tour code from a buddy': 'Tour-Code eines Kumpels einfügen', 'Paste the tour code from your buddy:': 'Füge den Tour-Code deines Kumpels ein:',
  'No tours yet. A tour is a journey over several evenings - press "New tour".': 'Noch keine Touren. Eine Tour ist eine Reise über mehrere Abende - drück „Neue Tour“.',
  'Real routes from aviation history, leg by leg - each with its story and a flying tip. Pick one to see it on the map, then save it as a tour.': 'Echte Routen aus der Luftfahrtgeschichte, Abschnitt für Abschnitt - jeder mit seiner Geschichte und einem Flugtipp. Wähl eine aus, um sie auf der Karte zu sehen, und speichere sie dann als Tour.',
  'Loading the routes...': 'Lade die Routen...', 'Picking the stops...': 'Wähle die Stopps...', 'Save tour': 'Tour speichern',
  'Plan this leg': 'Diesen Abschnitt planen', 'Delete the tour': 'Tour löschen', 'Copy this tour code for your buddy:': 'Kopiere diesen Tour-Code für deinen Kumpel:',
  'Tour code copied - send it to your buddy, they press "Import code".': 'Tour-Code kopiert - schick ihn deinem Kumpel, er drückt „Code importieren“.',
  'Travel journal: how was it?': 'Reisetagebuch: Wie war\'s?', 'Finished ✓': 'Abgeschlossen ✓',
  'The Berlin Airlift': 'Die Berliner Luftbrücke', 'Transcontinental Air Mail': 'Transkontinentale Luftpost',
  'L\'Aéropostale: Toulouse to Dakar': 'L\'Aéropostale: Toulouse nach Dakar', 'Channel Pioneers': 'Pioniere über dem Ärmelkanal',
  'Supplying a whole city by air: the three corridors into blockaded West Berlin.': 'Eine ganze Stadt aus der Luft versorgen: die drei Korridore ins blockierte West-Berlin.',
  'New York to San Francisco with the mail, along the world\'s first lighted airway.': 'Mit der Post von New York nach San Francisco, entlang der ersten befeuerten Luftstraße der Welt.',
  'The legendary French mail line along the coast of Spain and the Sahara - Saint-Exupéry\'s line.': 'Die legendäre französische Postlinie entlang der Küste Spaniens und der Sahara - die Linie von Saint-Exupéry.',
  'Blériot\'s crossing, the first daily airline and Lindbergh\'s arrival at Le Bourget.': 'Blériots Überquerung, die erste tägliche Fluglinie und Lindberghs Ankunft in Le Bourget.',
  '# legs': '# Abschnitte', 'France, England': 'Frankreich, England', 'Spain, Morocco, Sahara': 'Spanien, Marokko, Sahara', 'USA': 'USA',

  // --- Checklists, Profiles
  'Next checklist →': 'Nächste Checkliste →', 'Click to tick': 'Klicken zum Abhaken', 'Ticked by hand': 'Von Hand abgehakt',
  'Checked automatically - the switch is in that position': 'Automatisch abgehakt - der Schalter steht in dieser Stellung',
  'Not yet - the switch is not in that position': 'Noch nicht - der Schalter steht nicht in dieser Stellung',
  'Save my checklists': 'Meine Checklisten speichern', 'Delete my version': 'Meine Version löschen',
  'not in a Shared Cockpit session - only you see your ticks': 'keine Shared-Cockpit-Sitzung - nur du siehst deine Haken',
  'shared with your co-pilot': 'mit deinem Co-Piloten geteilt',
  'Shared Cockpit profiles': 'Shared-Cockpit-Profile', 'New profile…': 'Neues Profil…', 'Profiles…': 'Profile…', 'Current aircraft:': 'Aktuelles Flugzeug:',
  'Save my profile': 'Mein Profil speichern', 'Add dataref': 'Dataref hinzufügen', 'Add selected': 'Auswahl hinzufügen',
  'Learn from cockpit': 'Aus dem Cockpit lernen', 'Dataref / command': 'Dataref / Befehl',
  'Which switches and settings Shared Cockpit keeps in sync, per aircraft type. Saving writes your own profile, which wins over the one bundled with the plugin. Both pilots need the same list; changes apply the next time Shared Cockpit starts.': 'Welche Schalter und Einstellungen Shared Cockpit abgleicht, pro Flugzeugtyp. Speichern schreibt dein eigenes Profil, das Vorrang vor dem mitgelieferten hat. Beide Piloten brauchen dieselbe Liste; Änderungen gelten beim nächsten Start von Shared Cockpit.',
  'Value: kept in sync. Button: pressed in both cockpits.': 'Wert: wird abgeglichen. Knopf: wird in beiden Cockpits gedrückt.',
  'Display only: a result of the pilot flying\'s simulation (e.g. ENGN_running) - the co-pilot never sends it': 'Nur Anzeige: Ergebnis der Simulation beim Pilot Flying (z. B. ENGN_running) - der Co-Pilot sendet das nie',
  'Now flip the switches, turn the knobs and press the buttons you want to keep in sync.': 'Jetzt die Schalter umlegen, Knöpfe drehen und Tasten drücken, die abgeglichen werden sollen.',
  'Learning stopped - nothing changed.': 'Lernen beendet - nichts hat sich geändert.',
  'Learning stopped. Tick what you want and add it to the profile.': 'Lernen beendet. Hak an, was du willst, und füge es zum Profil hinzu.',
  'already in the profile': 'schon im Profil', 'entered by you': 'von dir eingegeben', 'newest change wins': 'neueste Änderung gewinnt',

  // --- Landings, Debrief
  'My landings': 'Meine Landungen', 'This session': 'Diese Sitzung', 'all landings': 'alle Landungen',
  'Landings of everyone in the session since the app was started.': 'Landungen aller in der Sitzung seit dem Start der App.',
  'Your own landings are kept here across sessions.': 'Deine eigenen Landungen bleiben hier über Sitzungen hinweg erhalten.',
  'Ranked by score - who greased it best?': 'Nach Punkten sortiert - wer hat am weichsten aufgesetzt?',
  'Remove from my log': 'Aus meinem Flugbuch entfernen', 'Remove this landing from your log?': 'Diese Landung aus deinem Flugbuch entfernen?',
  'Butter-Board': 'Butter-Board', 'Softest': 'Weichste', 'Smooth': 'Sanft', 'Sink rate': 'Sinkrate', 'G load': 'G-Last', 'Bounces': 'Hüpfer',
  'Centerline': 'Mittellinie', 'Drift': 'Drift', 'Float (# ft)': 'Ausschweben (# ft)', 'Past threshold': 'Hinter der Schwelle', 'touchdown zone': 'Aufsetzzone',
  'Touchdown point on runway #': 'Aufsetzpunkt auf Piste #', 'Approach:': 'Anflug:', 'stable at 500 ft': 'stabil bei 500 ft', 'unstable at # ft': 'instabil bei # ft',
  '(sink rate) · max sink # fpm': '(Sinkrate) · max. Sinken # fpm', 'Deductions: -# sink rate · -# G load': 'Abzüge: -# Sinkrate · -# G-Last',
  'No runway found under the touchdown point (grass strip, water, or no apt.dat) - rated by the numbers only.': 'Unter dem Aufsetzpunkt keine Piste gefunden (Graspiste, Wasser oder keine apt.dat) - nur nach den Messwerten bewertet.',
  'Replay the flight': 'Flug abspielen', 'Replay speed': 'Abspielgeschwindigkeit', '▶ Play': '▶ Abspielen', 'Delete this flight': 'Diesen Flug löschen',
  'Delete this flight for good?': 'Diesen Flug endgültig löschen?', 'Recorded flights': 'Aufgezeichnete Flüge', 'Flight in progress': 'Flug läuft',
  'Altitude profile': 'Höhenprofil', 'Altitude (ft)': 'Höhe (ft)', 'Speed (kt)': 'Geschwindigkeit (kt)', 'Ground speed': 'Grundgeschwindigkeit',
  'Indicated': 'Angezeigt', 'Ground speed and indicated airspeed': 'Grund- und angezeigte Fahrt', 'Time in the flight': 'Zeit im Flug',
  'Flights are recorded automatically - from pushback to parking. Take off and they show up here.': 'Flüge werden automatisch aufgezeichnet - vom Pushback bis zum Parken. Heb ab, dann erscheinen sie hier.',
  'Could not load this flight:': 'Dieser Flug konnte nicht geladen werden:', 'Jump to #:#': 'Springe zu #:#', '▲ Takeoff': '▲ Start',
  'on ground': 'am Boden', 'Recording this flight': 'Dieser Flug wird aufgezeichnet', 'recording now': 'Aufzeichnung läuft',
  'New flight recorded': 'Neuer Flug aufgezeichnet', 'SimBrief plan * (dashed)': 'SimBrief-Plan * (gestrichelt)', 'SimBrief plan (dashed)': 'SimBrief-Plan (gestrichelt)',
  '* (you)': '* (du)', '(you)': '(du)', 'score #': '# Punkte', 'with #': 'mit #', 'with *': 'mit *', 'best #': 'beste #', '# landing': '# Landung',
  '# landings': '# Landungen', 'with # other': 'mit # anderem', 'with # others': 'mit # anderen',

  // --- Logbook
  'Total time airborne': 'Flugzeit gesamt', 'Hours in the air': 'Stunden in der Luft', 'Nautical miles': 'Seemeilen',
  'Total distance - once around the equator is # NM': 'Gesamtstrecke - einmal um den Äquator sind # NM',
  'Average score': 'Durchschnittliche Punkte', 'Best score': 'Beste Punkte', 'Best landing (# landings)': 'Beste Landung (# Landungen)',
  'Flying buddies': 'Flugkumpel', 'Hours together (# flights)': 'Stunden zusammen (# Flüge)', '# flights together · last *': '# Flüge zusammen · zuletzt *',
  'First recorded flight': 'Erster aufgezeichneter Flug', 'First hour in the air': 'Erste Stunde in der Luft', 'First flight together': 'Erster gemeinsamer Flug',
  'First butter landing': 'Erste Butterlandung', 'First night landing': 'Erste Nachtlandung', 'Longest flight so far': 'Bisher längster Flug',
  'Your firsts and records show up here.': 'Deine ersten Male und Rekorde erscheinen hier.',
  'No flights yet - every flight is recorded automatically and lands here.': 'Noch keine Flüge - jeder Flug wird automatisch aufgezeichnet und landet hier.',
  'No flights recorded yet': 'Noch keine Flüge aufgezeichnet',
  'Fly with someone in a Multiplayer session or Shared Cockpit and they show up here.': 'Flieg mit jemandem in einer Multiplayer-Sitzung oder im Shared Cockpit, dann erscheint er hier.',
  'Date Route Aircraft Time NM Ldg Best With': 'Datum Route Flugzeug Zeit NM Ldg Beste Mit', 'Ldg': 'Ldg', 'NM': 'NM',
  '✨ Your # in the air': '✨ Dein Jahr # in der Luft',

  // --- Year in review
  'Your year in the air': 'Dein Jahr in der Luft', 'Ready?': 'Bereit?', 'No recorded flights this year.': 'Keine aufgezeichneten Flüge in diesem Jahr.',
  'From * to *. Ready?': 'Vom * bis zum *. Bereit?', 'You flew': 'Du bist geflogen', '# flights · # NM · # landings': '# Flüge · # NM · # Landungen',
  'That\'s *.': 'Das sind *.', 'Lisbon to Moscow # times': '# Mal Lissabon–Moskau', '# times around the equator': '# Mal um den Äquator',
  '# times Flensburg to Munich': '# Mal Flensburg–München', '# km - a good start': '# km - ein guter Anfang',
  'Your busiest month': 'Dein fleißigster Monat', 'Hours in the air per month': 'Stunden in der Luft pro Monat',
  'Your favourite aircraft': 'Dein Lieblingsflugzeug', '# h in # flight': '# h in # Flug', '# h in # flights': '# h in # Flügen',
  'Also in your hangar:': 'Außerdem in deinem Hangar:', 'True love - you flew nothing else.': 'Wahre Liebe - du bist nichts anderes geflogen.',
  'Your wingman of the year': 'Dein Flügelmann des Jahres', '# h together in # flight': '# h zusammen in # Flug', '# h together in # flights': '# h zusammen in # Flügen',
  '# of your # hours were with company.': '# deiner # Stunden warst du in Gesellschaft.', 'Also along:': 'Außerdem dabei:',
  'airports - # of them new to you': 'Flugplätze - # davon neu für dich', 'airports': 'Flugplätze',
  '# country': '# Land', '# countries': '# Länder', '# new stamp in your passport': '# neuer Stempel in deinem Pass', '# new stamps in your passport': '# neue Stempel in deinem Pass',
  'Home of the year: * (#×).': 'Heimat des Jahres: * (#×).', 'Longest flight': 'Längster Flug', 'Highest': 'Am höchsten', 'Best landing': 'Beste Landung',
  '# points': '# Punkte', 'Butter landing (90+ points)': 'Butterlandung (90+ Punkte)', 'Butter landings (90+ points)': 'Butterlandungen (90+ Punkte)',
  'Night landing': 'Nachtlandung', 'Night landings': 'Nachtlandungen', 'Everywhere you flew': 'Überall, wo du geflogen bist',
  'That was #': 'Das war #', 'Thanks for flying!': 'Danke fürs Fliegen!', 'See you in the air in #.': 'Wir sehen uns # in der Luft.',
  '# passport badge levelled up this year.': '# Pass-Abzeichen ist dieses Jahr aufgestiegen.', '# passport badges levelled up this year.': '# Pass-Abzeichen sind dieses Jahr aufgestiegen.',
  'Couldn\'t build the review': 'Der Rückblick konnte nicht erstellt werden', '‹ Back': '‹ Zurück',

  // --- Passport
  'Pilot passport · XPMultiCrew': 'Pilotenpass · XPMultiCrew', 'Flying since *': 'Fliegt seit *', 'Badge levels': 'Abzeichen-Stufen',
  'Countries in your passport': 'Länder in deinem Pass', 'Continents landed on': 'Kontinente mit Landung',
  'No stamps yet - every country you land in gets one. (Recorded flights only, and X-Plane must be set in Setup so the airports are known.)': 'Noch keine Stempel - jedes Land, in dem du landest, bekommt einen. (Nur aufgezeichnete Flüge, und X-Plane muss in der Einrichtung gesetzt sein, damit die Flugplätze bekannt sind.)',
  'Side by side': 'Nebeneinander', 'Copy my passport code': 'Meinen Pass-Code kopieren', 'Import a buddy\'s passport': 'Pass eines Kumpels importieren',
  'Send your passport code to your buddy and paste theirs here - then you see both passports next to each other.': 'Schick deinem Kumpel deinen Pass-Code und füg seinen hier ein - dann seht ihr beide Pässe nebeneinander.',
  'No buddy passports yet': 'Noch keine Pässe von Kumpels', 'Remove this buddy\'s passport': 'Pass dieses Kumpels entfernen',
  'Copy your passport code for your buddy:': 'Kopiere deinen Pass-Code für deinen Kumpel:', 'Paste your buddy\'s passport code:': 'Füg den Pass-Code deines Kumpels ein:',
  'Passport code copied - send it to your buddy, they press "Import a buddy\'s passport".': 'Pass-Code kopiert - schick ihn deinem Kumpel, er drückt „Pass eines Kumpels importieren“.',
  'Countries both of you have': 'Länder, die ihr beide habt', 'Gold - top level!': 'Gold - höchste Stufe!',
  '# of # for bronze': '# von # für Bronze', '# of # for silver': '# von # für Silber', '# of # for gold': '# von # für Gold',
  '# h of # h for bronze': '# h von # h für Bronze', '# h of # h for silver': '# h von # h für Silber', '# h of # h for gold': '# h von # h für Gold',
  '# NM of # NM for bronze': '# NM von # NM für Bronze', '# NM of # NM for silver': '# NM von # NM für Silber', '# NM of # NM for gold': '# NM von # NM für Gold',
  '# ft of # ft for bronze': '# ft von # ft für Bronze', '# ft of # ft for silver': '# ft von # ft für Silber', '# ft of # ft for gold': '# ft von # ft für Gold',
  'bronze since *': 'Bronze seit *', 'silver since *': 'Silber seit *', 'gold since *': 'Gold seit *',
  'Shortest so far # m': 'Bisher kürzeste # m', '# m or shorter for bronze': '# m oder kürzer für Bronze', '# m or shorter for silver': '# m oder kürzer für Silber', '# m or shorter for gold': '# m oder kürzer für Gold',
  'Germany: first landing at * on *': 'Deutschland: erste Landung in * am *', '*: first landing at * on *': '*: erste Landung in * am *',
  // badge titles and descriptions (companion/passport.go)
  'Airport collector': 'Flugplatzsammler', 'Globetrotter': 'Weltenbummler', 'Around the world': 'Rund um die Welt',
  'Border crosser': 'Grenzgänger', 'Line crossing': 'Linienüberquerung', 'Type rating': 'Musterberechtigung', 'Night owl': 'Nachteule',
  'Butter': 'Butter', 'Long haul': 'Langstrecke', 'Endurance': 'Ausdauer', 'High flyer': 'Höhenflieger', 'Mountain pilot': 'Bergpilot',
  'Bush pilot': 'Buschpilot', 'Splashdown': 'Wasserung', 'Polar circle': 'Polarkreis', 'Prime meridian': 'Nullmeridian',
  'Every touchdown counts': 'Jedes Aufsetzen zählt', 'Different airports landed at': 'Verschiedene Flugplätze mit Landung',
  'Flights from one country to another': 'Flüge von einem Land in ein anderes', 'Flights together with a buddy': 'Flüge zusammen mit einem Kumpel',
  'Different buddies flown with': 'Verschiedene Kumpel, mit denen du geflogen bist', 'Different aircraft types flown': 'Verschiedene geflogene Flugzeugtypen',
  'Landings in the dark': 'Landungen im Dunkeln', 'Landings rated # points or better': 'Landungen mit # Punkten oder besser',
  'Longest single flight': 'Längster Einzelflug', 'Longest time in the air in one flight': 'Längste Zeit in der Luft auf einem Flug',
  'Highest altitude flown': 'Größte geflogene Höhe', 'Highest airfield landed at': 'Höchster Flugplatz mit Landung',
  'Shortest runway landed on (the airport\'s longest)': 'Kürzeste Piste mit Landung (die längste des Platzes)',
  'Landed at a seaplane base': 'Auf einem Wasserflugplatz gelandet', 'Landed at a heliport': 'Auf einem Hubschrauberlandeplatz gelandet',
  'Crossed #° longitude': '#° Länge überquert', 'Crossed the equator': 'Den Äquator überquert', 'Flew beyond the Arctic or Antarctic Circle': 'Jenseits des nördlichen oder südlichen Polarkreises geflogen',

  // --- Explored and sights collection
  '# km²': '# km²', 'explored - #× the size of *': 'erkundet - #× so groß wie *', 'explored - # % of Lake Constance': 'erkundet - # % des Bodensees',
  'Fly somewhere and the fog clears.': 'Flieg irgendwohin, und der Nebel lichtet sich.', 'countries': 'Länder', 'All flights': 'Alle Flüge',
  'Show all your flights': 'Alle deine Flüge zeigen', '# visited · # seen from above · # airports': '# besucht · # von oben gesehen · # Flugplätze',
  '*: # visited, # seen from above, # airports': '*: # besucht, # von oben gesehen, # Flugplätze',
  'No airports yet - your first flight puts a country here.': 'Noch keine Flugplätze - dein erster Flug bringt ein Land hierher.',
  'Everything within # NM of a track you flew is explored. "Seen from above" means you flew within # NM of the airport. Counts open land airports from X-Plane\'s airport data.': 'Alles im Umkreis von # NM eines geflogenen Tracks gilt als erkundet. „Von oben gesehen“ heißt: Du bist innerhalb von # NM am Flugplatz vorbeigeflogen. Gezählt werden geöffnete Landflugplätze aus X-Planes Flugplatzdaten.',
  'Sight you flew past': 'Sehenswürdigkeit, an der du vorbeigeflogen bist', 'Sights collection': 'Sehenswürdigkeiten-Sammlung', '# sights': '# Sehenswürdigkeiten', '# sight': '# Sehenswürdigkeit',
  'Castles, lakes, dams, mountains, lighthouses... from Wikidata, within # NM of a track (big landscape things # NM). Pictures from Wikimedia Commons. Each flight is looked up once.': 'Burgen, Seen, Talsperren, Berge, Leuchttürme... aus Wikidata, im Umkreis von # NM eines Tracks (große Landschaftsdinge # NM). Bilder von Wikimedia Commons. Jeder Flug wird einmal durchsucht.',
  'Looking for sights along your flights...': 'Suche Sehenswürdigkeiten entlang deiner Flüge...', 'Looking for sights along your flights... # / #': 'Suche Sehenswürdigkeiten entlang deiner Flüge... # / #',
  'No sights yet - fly past a castle, a lake or a mountain and it shows up here.': 'Noch keine Sehenswürdigkeiten - flieg an einer Burg, einem See oder einem Berg vorbei, dann erscheint sie hier.',
  '* - # Wikipedia articles. Click: show on the map, double-click: open Wikidata': '* - # Wikipedia-Artikel. Klick: auf der Karte zeigen, Doppelklick: Wikidata öffnen',
  'first seen *': 'zuerst gesehen *', 'try again': 'erneut versuchen',
  'Wikidata didn\'t answer in time - it\'s busy sometimes': 'Wikidata hat nicht rechtzeitig geantwortet - manchmal ist es überlastet',
  'Wikidata not reachable - are you online?': 'Wikidata nicht erreichbar - bist du online?',
  'castle': 'Burg', 'ruins': 'Ruine', 'palace': 'Schloss', 'lighthouse': 'Leuchtturm', 'mountain': 'Berg', 'volcano': 'Vulkan', 'dam': 'Talsperre',
  'waterfall': 'Wasserfall', 'lake': 'See', 'tower': 'Turm', 'cathedral': 'Kathedrale', 'bridge': 'Brücke', 'island': 'Insel', 'glacier': 'Gletscher',
  'fjord': 'Fjord', 'reservoir': 'Stausee', 'river': 'Fluss', 'attraction': 'Sehenswürdigkeit',

  // --- Quiz (frame only - the questions stay English)
  '# questions: METARs, airport diagrams, runways, the phonetic alphabet, flags and rules of the air. Every round has a code - send it to your buddy, play the same round and compare your points.': '# Fragen: METARs, Flugplatzpläne, Pisten, das Buchstabieralphabet, Flaggen und Luftverkehrsregeln. Jede Runde hat einen Code - schick ihn deinem Kumpel, spielt dieselbe Runde und vergleicht eure Punkte.',
  'New round': 'Neue Runde', 'or play a buddy\'s round:': 'oder die Runde eines Kumpels spielen:', 'Play this round': 'Diese Runde spielen',
  'Quit round': 'Runde abbrechen', 'Quit this round? It won\'t be saved.': 'Diese Runde abbrechen? Sie wird nicht gespeichert.',
  'Round finished': 'Runde beendet', 'Copy result for your buddy': 'Ergebnis für deinen Kumpel kopieren', 'Result copied - paste it to your buddy.': 'Ergebnis kopiert - füg es bei deinem Kumpel ein.',
  'See result': 'Ergebnis ansehen', 'Time\'s up!': 'Zeit abgelaufen!', 'Not quite.': 'Nicht ganz.', 'Right! +#': 'Richtig! +#',
  'Perfect round - ace!': 'Perfekte Runde - ein Ass!', 'Excellent, captain.': 'Hervorragend, Kapitän.', 'Solid - ready for the checkride.': 'Solide - bereit für den Checkflug.',
  'Back to the books, cadet.': 'Zurück zu den Büchern, Kadett.',

  // --- Diagnostics, misc
  'No plugin log lines yet.': 'Noch keine Plugin-Logzeilen.', 'Could not copy to clipboard:': 'Konnte nicht in die Zwischenablage kopieren:',
  'Could not save:': 'Konnte nicht speichern:', 'Plugin load': 'Plugin-Last',
  '# ms per frame on average, # ms at most (last # s).': '# ms pro Frame im Schnitt, höchstens # ms (letzte # s).',
  'That costs frames. Note when it happens (how many aircraft, Shared Cockpit?) and send the Diagnostics log.': 'Das kostet Frames. Notier dir, wann es passiert (wie viele Flugzeuge, Shared Cockpit?), und schick das Diagnose-Log.',
  'Plugin load: # ms per frame, max # ms': 'Plugin-Last: # ms pro Frame, max. # ms',
  'The plugin\'s own time per X-Plane frame (all its flight loops together), last 5 seconds': 'Die eigene Rechenzeit des Plugins pro X-Plane-Frame (alle seine Schleifen zusammen), letzte 5 Sekunden', 'Time (h)': 'Zeit (h)', 'of #': 'von #', '# airports there': '# Flugplätze dort',
  'CHECKLIST <title> · ITEM <challenge> | <response> [| <dataref>[index] <== != < <= > >=> <value>] - items with a condition tick themselves. Tip: find dataref names on the Profiles page.': 'CHECKLIST <Titel> · ITEM <Abfrage> | <Antwort> [| <Dataref>[Index] <== != < <= > >=> <Wert>] - Punkte mit Bedingung haken sich selbst ab. Tipp: Dataref-Namen findest du auf der Seite Profile.',
  'Type part of a name or what it does (e.g. "beacon", "mixture") for suggestions - or let the plugin find them: "Learn from cockpit", then flip the switches in X-Plane.': 'Tipp einen Teil des Namens oder was es tut (z. B. „beacon“, „mixture“) für Vorschläge - oder lass das Plugin suchen: „Aus dem Cockpit lernen“, dann in X-Plane die Schalter umlegen.', 'Fetch again': 'Erneut abrufen', 'Language / Sprache': 'Language / Sprache',
};

let dict = null; // exact text → German
let numbered = null; // text with numbers as '#' → German
let wild = []; // [RegExp, German] for keys with '*'
const cache = new Map();
let active = false;

const kNum = /\d+(?:[.,]\d+)*/g;
// Text inside these stays as it is; attributes (title, placeholder) of
// inputs are still translated - see translateAttrs.
const kSkip = 'script,style,textarea,code,pre,[data-no-i18n],#diagnostics-log,.maplibregl-ctrl-attrib';
const kSkipAttrs = '[data-no-i18n],#diagnostics-log';

function build() {
  dict = new Map();
  numbered = new Map();
  wild = [];
  for (const [en, tr] of Object.entries(de)) {
    if (en.includes('*')) {
      const re = new RegExp('^' + en.split('*').map((p) => p.replace(/[.*+?^${}()|[\]\\]/g, '\\$&').replace(/#/g, '(\\d+(?:[.,]\\d+)*)')).join('(.+?)') + '$');
      wild.push([re, tr]);
    } else if (en.includes('#')) {
      numbered.set(en, tr);
    } else {
      dict.set(en, tr);
    }
  }
}

function fill(template, values) {
  let i = 0;
  return template.replace(/[#*]/g, () => (i < values.length ? values[i++] : ''));
}

function lookup(t) {
  if (dict.has(t)) return dict.get(t);
  const nums = t.match(kNum);
  if (nums) {
    const tr = numbered.get(t.replace(kNum, '#'));
    if (tr) return fill(tr, nums);
  }
  for (const [re, tr] of wild) {
    const m = t.match(re);
    if (m) return fill(tr, m.slice(1).map((v) => translateText(v)));
  }
  return null;
}

// translateText: German for an English UI text, or the text unchanged.
export function translateText(text) {
  if (!active || !text) return text;
  const hit = cache.get(text);
  if (hit !== undefined) return hit;
  let out = text;
  const lead = text.match(/^\s*/)[0];
  const trail = text.match(/\s*$/)[0];
  const t = text.trim().replace(/\s+/g, ' '); // HTML text wraps over lines
  if (t && /[A-Za-z]{2}/.test(t)) {
    let tr = lookup(t);
    if (tr == null) {
      // symbols around it: "→ Install it", "🏰 castle", "Installed:"
      const m = t.match(/^([^A-Za-z(]*)(.*?)([\s:.…!?›]*)$/s);
      if (m && (m[1] || m[3]) && m[2]) {
        const whole = m[3] ? lookup(m[2] + m[3]) : null; // "→ Fix it." with the dot in the dictionary
        if (whole != null) {
          tr = m[1] + whole;
        } else {
          const core = lookup(m[2]);
          if (core != null) tr = m[1] + core + m[3];
        }
      }
    }
    if (tr == null && t.includes(' · ')) {
      const parts = t.split(' · ');
      const done = parts.map((p) => translateText(p));
      if (done.some((p, i) => p !== parts[i])) tr = done.join(' · ');
    }
    if (tr != null) out = lead + tr + trail;
  }
  if (cache.size > 20000) cache.clear();
  cache.set(text, out);
  return out;
}

function skip(el) {
  return !el || (el.closest && el.closest(kSkip));
}

function translateAttrs(el) {
  if (el.closest(kSkipAttrs)) return;
  for (const a of ['title', 'placeholder', 'aria-label']) {
    const v = el.getAttribute(a);
    if (v) {
      const tr = translateText(v);
      if (tr !== v) el.setAttribute(a, tr);
    }
  }
}

function translateNode(node) {
  if (node.nodeType === Node.TEXT_NODE) {
    if (skip(node.parentElement)) return;
    const tr = translateText(node.nodeValue);
    if (tr !== node.nodeValue) node.nodeValue = tr;
    return;
  }
  if (node.nodeType !== Node.ELEMENT_NODE) return;
  translateAttrs(node);
  if (skip(node)) return;
  const walker = document.createTreeWalker(node, NodeFilter.SHOW_TEXT | NodeFilter.SHOW_ELEMENT);
  let n = walker.nextNode();
  while (n) {
    if (n.nodeType === Node.ELEMENT_NODE) {
      translateAttrs(n);
      if (skip(n)) {
        n = walker.nextSibling() || nextOutside(walker, n);
        continue;
      }
    } else {
      const tr = translateText(n.nodeValue);
      if (tr !== n.nodeValue) n.nodeValue = tr;
    }
    n = walker.nextNode();
  }
}

// After a skipped element: continue with the next node outside it.
function nextOutside(walker, el) {
  let cur = el;
  while (cur) {
    walker.currentNode = cur;
    const sib = walker.nextSibling();
    if (sib) return sib;
    cur = cur.parentNode;
    if (!cur || cur === document.body) return null;
  }
  return null;
}

// startI18n: switch the page to German (lang "de"); English does nothing.
export function startI18n(lang) {
  if (lang !== 'de' || active) return;
  active = true;
  build();
  document.documentElement.lang = 'de';
  translateNode(document.body);
  new MutationObserver((records) => {
    for (const r of records) {
      if (r.type === 'characterData') translateNode(r.target);
      else if (r.type === 'attributes') translateNode(r.target);
      else r.addedNodes.forEach(translateNode);
    }
  }).observe(document.body, { subtree: true, childList: true, characterData: true, attributes: true, attributeFilter: ['title', 'placeholder', 'aria-label'] });
  for (const fn of ['alert', 'confirm', 'prompt']) {
    const orig = window[fn].bind(window);
    window[fn] = (msg, ...rest) => orig(typeof msg === 'string' ? translateText(msg) : msg, ...rest);
  }
}
