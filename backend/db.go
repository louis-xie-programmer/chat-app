package backend

import (
	"database/sql"
	"log"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

func InitDB() {
	var err error
	db, err = sql.Open("sqlite3", "chat.db")
	if err != nil {
		log.Fatal("open sqlite:", err)
	}

	sqlStmt := `
	CREATE TABLE IF NOT EXISTS messages (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT,
		room TEXT,
		type TEXT,
		content TEXT,
		timestamp TEXT
	);

	CREATE TABLE IF NOT EXISTS rooms (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT UNIQUE
	);
	`
	_, err = db.Exec(sqlStmt)
	if err != nil {
		log.Fatal("create tables:", err)
	}

	// ensure default rooms exist
	defaultRooms := []string{"general", "tech", "random"}
	for _, r := range defaultRooms {
		_, _ = db.Exec("INSERT OR IGNORE INTO rooms(name) VALUES(?)", r)
	}
}

// SaveMessage 保存消息并返回插入 id
func SaveMessage(m Message) (int64, error) {
	ts := m.Timestamp.Format(time.RFC3339Nano)
	res, err := db.Exec("INSERT INTO messages(username, room, type, content, timestamp) VALUES(?,?,?,?,?)",
		m.Username, m.Room, m.Type, m.Content, ts)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func GetMessagesByRoom(room string, limit int) ([]Message, error) {
	rows, err := db.Query("SELECT id, username, room, type, content, timestamp FROM messages WHERE room=? ORDER BY id ASC LIMIT ?",
		room, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var msgs []Message
	for rows.Next() {
		var id int
		var username, r, t, content, ts string
		if err := rows.Scan(&id, &username, &r, &t, &content, &ts); err != nil {
			continue
		}
		tt, _ := time.Parse(time.RFC3339Nano, ts)
		msgs = append(msgs, Message{
			ID:        id,
			Username:  username,
			Room:      r,
			Type:      t,
			Content:   content,
			Timestamp: tt,
		})
	}
	return msgs, nil
}

func GetAllRooms() ([]string, error) {
	rows, err := db.Query("SELECT name FROM rooms ORDER BY id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var rooms []string
	for rows.Next() {
		var name string
		rows.Scan(&name)
		rooms = append(rooms, name)
	}
	return rooms, nil
}

func CreateRoom(name string) error {
	_, err := db.Exec("INSERT OR IGNORE INTO rooms(name) VALUES(?)", name)
	return err
}

func DeleteMessageByID(id int) error {
	_, err := db.Exec("DELETE FROM messages WHERE id=?", id)
	return err
}
