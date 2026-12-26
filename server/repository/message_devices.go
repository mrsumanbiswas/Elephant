package repository

import (
	"context"
	"errors"

	"github.com/commandlinecoding/elephant/server/config"
	"github.com/commandlinecoding/elephant/server/models"
	"github.com/jackc/pgx/v5"
)

// DeviceNumbers returns the numbers of the user's devices, lowest first. A user
// who hasn't uploaded keys has none.
func (r *E2EERepository) DeviceNumbers(ctx context.Context, uid string) ([]int, error) {
	rows, err := config.DB.Query(ctx,
		`SELECT device_number FROM user_devices WHERE user_id = $1::uuid ORDER BY device_number`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var numbers []int
	for rows.Next() {
		var n int
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		numbers = append(numbers, n)
	}
	return numbers, rows.Err()
}

// StoreChatCopies saves a direct message sent as one copy per device: the first
// recipient device's copy is the message's content, and the others (the other
// recipient devices and the sender's own other devices) go in message_copies,
// all in one step. Sending the same message ID again changes nothing, so a
// retry after "devices changed" is safe.
func StoreChatCopies(ctx context.Context, msg models.WSMessage, senderDevice, contentDevice int, others []models.MessageCopy) error {
	if msg.MessageID == "" {
		return errors.New("a message with copies needs its ID")
	}
	tx, err := config.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `
		INSERT INTO messages (sender_id, receiver_id, content, content_device, id, reply_to_message_id, silent, expires_at, sender_device)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5::uuid, `+replyWithin("NULLIF($6, '')::uuid", "$1::uuid", "$2::uuid", "NULL::uuid")+`, $7, $8::timestamptz, $9)
		ON CONFLICT (id) DO NOTHING`,
		msg.SenderID, msg.ReceiverID, msg.Content, contentDevice, msg.MessageID, msg.ReplyToMessageID, msg.Silent, msg.ExpiresAt, senderDevice)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return checkRetry(ctx, tx, msg) // already stored: this is a retry
	}
	for _, c := range others {
		if _, err := tx.Exec(ctx, `
			INSERT INTO message_copies (message_id, target_user, target_device, content)
			VALUES ($1::uuid, $2::uuid, $3, $4) ON CONFLICT DO NOTHING`,
			msg.MessageID, c.UserID, c.Device, c.Content); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// StoreChat saves a chat event sent with one content. A client-chosen message
// ID is kept, so sending the same message again changes nothing.
func StoreChat(ctx context.Context, msg models.WSMessage, senderDevice int) error {
	tag, err := config.DB.Exec(ctx, `
		INSERT INTO messages (sender_id, receiver_id, group_id, content, id, reply_to_message_id, silent, expires_at, sender_device)
		VALUES (
			$1::uuid,
			NULLIF($2, '')::uuid,
			NULLIF($3, '')::uuid,
			$4,
			COALESCE(NULLIF($5, '')::uuid, gen_random_uuid()),
			`+replyWithin("NULLIF($6, '')::uuid", "$1::uuid", "NULLIF($2, '')::uuid", "NULLIF($3, '')::uuid")+`,
			$7,
			$8::timestamptz,
			$9
		)
		ON CONFLICT (id) DO NOTHING`,
		msg.SenderID, msg.ReceiverID, msg.GroupID, msg.Content, msg.MessageID, msg.ReplyToMessageID, msg.Silent, msg.ExpiresAt, senderDevice)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return checkRetry(ctx, config.DB, msg)
	}
	return nil
}

// errIDTaken means a message ID belongs to some other message.
var errIDTaken = errors.New("that message ID is already in use")

// checkRetry accepts an ID that is already stored only if it is this sender's
// message in this conversation.
func checkRetry(ctx context.Context, db interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, msg models.WSMessage) error {
	var same bool
	err := db.QueryRow(ctx, `
		SELECT sender_id = $2::uuid
		   AND receiver_id IS NOT DISTINCT FROM NULLIF($3, '')::uuid
		   AND group_id IS NOT DISTINCT FROM NULLIF($4, '')::uuid
		FROM messages WHERE id = $1::uuid`,
		msg.MessageID, msg.SenderID, msg.ReceiverID, msg.GroupID).Scan(&same)
	if err != nil {
		return err
	}
	if !same {
		return errIDTaken
	}
	return nil
}
