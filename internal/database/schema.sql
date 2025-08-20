-- schema.sql
CREATE TABLE IF NOT EXISTS formular(
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  beschreibung TEXT    NOT NULL,
  erstellt_am  DATETIME DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS formular_feld(
  formular_id  INTEGER NOT NULL,
  feld_id      INTEGER NOT NULL,
  typ          TEXT    NOT NULL,
  bezeichnung  TEXT    NOT NULL,
  default_wert TEXT,
  optionen     TEXT,
  PRIMARY KEY(formular_id, feld_id),
  FOREIGN KEY(formular_id) REFERENCES formular(id)
);
CREATE TABLE IF NOT EXISTS benutzer(
  id   INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT    NOT NULL
);
CREATE TABLE IF NOT EXISTS antwort(
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  formular_id  INTEGER NOT NULL,
  benutzer_id  INTEGER NOT NULL,
  zeitpunkt    DATETIME DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY(formular_id) REFERENCES formular(id),
  FOREIGN KEY(benutzer_id) REFERENCES benutzer(id)
);
CREATE TABLE IF NOT EXISTS antwort_feld(
  antwort_id INTEGER NOT NULL,
  feld_id    INTEGER NOT NULL,
  wert       TEXT,
  PRIMARY KEY(antwort_id, feld_id),
  FOREIGN KEY(antwort_id) REFERENCES antwort(id)
);
CREATE VIEW IF NOT EXISTS v_antwort_details AS
SELECT a.id           AS antwort_id,
       a.formular_id,
       b.name         AS benutzer,
       a.zeitpunkt,
       af.feld_id,
       ff.bezeichnung,
       af.wert
FROM   antwort        a
JOIN   benutzer       b  ON a.benutzer_id = b.id
JOIN   antwort_feld   af ON af.antwort_id = a.id
JOIN   formular_feld  ff ON ff.formular_id = a.formular_id
                        AND ff.feld_id    = af.feld_id;