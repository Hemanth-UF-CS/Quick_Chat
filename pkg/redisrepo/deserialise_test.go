package redisrepo

import (
	"testing"

	"github.com/go-redis/redis/v8"
)

// FT.SEARCH replies are [total, id1, [field, value, ...], id2, [...], ...].
func TestDeserialiseSearchReply(t *testing.T) {
	reply := []interface{}{
		int64(2),
		"chat#1", []interface{}{"$", `{"from":"a","to":"b","message":"hi","timestamp":1}`},
		"chat#2", []interface{}{"$", `{"from":"b","to":"a","message":"yo","timestamp":2}`},
	}
	docs := Deserialise(reply)
	if len(docs) != 2 {
		t.Fatalf("got %d docs, want 2", len(docs))
	}
	if docs[0].ID != "chat#1" || docs[1].ID != "chat#2" || docs[0].Total != 2 {
		t.Fatalf("unexpected docs: %+v", docs)
	}

	chats := DeserialiseChat(docs)
	if chats[0].ID != "chat#1" || chats[0].From != "a" || chats[0].Msg != "hi" || chats[1].Timestamp != 2 {
		t.Fatalf("unexpected chats: %+v", chats)
	}
}

func TestDeserialiseEmptyAndUnexpectedReplies(t *testing.T) {
	if docs := Deserialise([]interface{}{int64(0)}); docs != nil {
		t.Fatalf("empty reply: got %+v, want nil", docs)
	}
	if docs := Deserialise("not a search reply"); docs != nil {
		t.Fatalf("unexpected type: got %+v, want nil", docs)
	}
}

func TestDeserialiseContactList(t *testing.T) {
	list := DeserialiseContactList([]redis.Z{{Member: "alice", Score: 1700000000}, {Member: "bob", Score: 5}})
	if len(list) != 2 || list[0].Username != "alice" || list[0].LastActivity != 1700000000 || list[1].Username != "bob" {
		t.Fatalf("unexpected contacts: %+v", list)
	}
}

func TestKeys(t *testing.T) {
	if got := sessionKey("alice"); got != "session#alice" {
		t.Fatalf("sessionKey = %q", got)
	}
	if got := contactListZKey("alice"); got != "contacts:alice" {
		t.Fatalf("contactListZKey = %q", got)
	}
}
