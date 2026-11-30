package db

// CachedMessageUIDs is every UID the cache holds for a mailbox, search-only
// rows included, plus the UIDs of messages deleted locally. A server search
// leaves these out, so searching again with the same query reaches the next
// matches instead of the same newest ones. KnownMessageUIDs is not enough: it
// leaves search-only rows out on purpose, so that sync still treats them as new.
func (db *DB) CachedMessageUIDs(mailboxID int64) (map[uint32]bool, error) {
	rows, err := db.Query(`SELECT uid FROM messages WHERE mailbox_id = ? UNION SELECT uid FROM deleted_messages WHERE mailbox_id = ?`, mailboxID, mailboxID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	uids := make(map[uint32]bool)
	for rows.Next() {
		var uid uint32
		if err := rows.Scan(&uid); err != nil {
			return nil, err
		}
		uids[uid] = true
	}
	return uids, rows.Err()
}
