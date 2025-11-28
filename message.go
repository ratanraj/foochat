package foochat

type MessageType string

const (
	MESSAGE_HELLO         MessageType = "hello"
	MESSAGE_ECHO          MessageType = "echo"
	MESSAGE_JOIN          MessageType = "join"
	MESSAGE_LEAVE         MessageType = "leave"
	MESSAGE_LIST_USERS    MessageType = "list_users"
	MESSAGE_LIST_CHANNELS MessageType = "list_channels"
	MESSAGE_LIST_MESSAGES MessageType = "list_messages"
	MESSAGE_SEND_MESSAGE  MessageType = "send_message"
)

type Message struct {
	Method   MessageType `json:"method"`
	Text     *string     `json:"text"`
	Channel  *string     `json:"channel"`
	Username *string     `json:"username"`
}
