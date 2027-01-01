package gomix

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
)

// notice is a message a socket sends as markup: a paragraph htmx swaps
// into the element with its id.
func notice(text string) components.IsComponent {
	paragraph := element.P(element.Text(text))
	paragraph.Element().Id("notice").Style(styles.CSSProperty("color", "teal"))
	return paragraph
}

func receiveText(t *testing.T, connection *websocket.Conn) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	kind, data, err := connection.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if kind != websocket.MessageText {
		t.Fatalf("a message of kind %v", kind)
	}
	return string(data)
}

// stylesAhead is how a message's styles start, when they come with it,
// minified as pages are.
const stylesAhead = `<div hx-swap-oob=beforeend:head><style>`

func TestASocketSendsComponentsAsMarkup(t *testing.T) {
	server := serve(t, WebSocket(SocketAt(roomSocketRoute, func(socket *Socket[roomAddress, chatMessage, components.IsComponent]) error {
		for message, err := range socket.Receive() {
			if err != nil {
				return err
			}
			if err := socket.Send(notice(message.Text)); err != nil {
				return err
			}
		}
		return nil
	})))
	connection, _, err := dial(t, server, "/ws/rooms/1", nil)
	if err != nil {
		t.Fatal(err)
	}

	sendJSON(t, connection, chatMessage{Text: "first"})
	first := receiveText(t, connection)
	if !strings.HasPrefix(first, stylesAhead) || !strings.Contains(first, "color:teal") {
		t.Errorf("the first message lacks its styles ahead of it:\n%s", first)
	}
	markup := first[strings.Index(first, "</div>")+len("</div>"):]
	if !strings.HasPrefix(markup, `<p id=notice`) || !strings.HasSuffix(markup, ">first") {
		t.Errorf("markup %s", markup)
	}

	sendJSON(t, connection, chatMessage{Text: "second"})
	second := receiveText(t, connection)
	if strings.Contains(second, "<style>") || !strings.HasPrefix(second, `<p id=notice`) {
		t.Errorf("styles sent once are sent again:\n%s", second)
	}
}

func TestATopicOfComponentsRendersEachOnce(t *testing.T) {
	topic := NewTopic[components.IsComponent]()
	var joined sync.WaitGroup
	joined.Add(3)
	server := serve(t, WebSocket(SocketAt(roomSocketRoute, func(socket *Socket[roomAddress, chatMessage, components.IsComponent]) error {
		socket.Join(topic)
		joined.Done()
		<-socket.Context().Done()
		return nil
	})))
	var connections []*websocket.Conn
	for range 3 {
		connection, _, err := dial(t, server, "/ws/rooms/1", nil)
		if err != nil {
			t.Fatal(err)
		}
		connections = append(connections, connection)
	}
	joined.Wait()

	topic.Publish(notice("everyone"))
	var first string
	for index, connection := range connections {
		message := receiveText(t, connection)
		if index == 0 {
			first = message
		}
		if message != first || !strings.HasPrefix(message, stylesAhead) {
			t.Errorf("socket %d: %s", index, message)
		}
	}
}
