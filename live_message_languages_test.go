package gomix

import (
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/coder/websocket"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

// bilingual is what a site that speaks English and Indonesian declares.
func bilingual() AppParam {
	return Web(SiteLanguages(i18n.English, i18n.Indonesian))
}

// welcome is a message a socket or stream sends as markup: a phrase, and
// a link to a page of the site.
func welcome() components.IsComponent {
	paragraph := element.P(element.Translation(bakeryMessages.Phrase("Welcome")), element.A(element.Text("rye")).Href("/rye/"))
	paragraph.Element().Id("welcome")
	return paragraph
}

// countedComponent is a component that counts how often it is rendered.
type countedComponent struct {
	components.IsComponent
	renders *atomic.Int32
}

func (component countedComponent) Element() *element.HtmlElement {
	component.renders.Add(1)
	return component.IsComponent.Element()
}

// wantWelcome checks that markup says the welcome in language, with its
// link pointed at the language.
func wantWelcome(t *testing.T, markup string, language i18n.Language) {
	t.Helper()
	said, link := "Fresh bread every morning", `href=/rye/`
	if language == i18n.Indonesian {
		said, link = "Roti segar setiap pagi", `href=/id/rye/`
	}
	if !strings.Contains(markup, said) || !strings.Contains(markup, link) {
		t.Errorf("in %s, want %q and %q:\n%s", language, said, link, markup)
	}
}

func TestASocketRendersComponentsInThePagesLanguage(t *testing.T) {
	server := serve(t, bilingual(), WebSocket(SocketAt(roomSocketRoute, func(socket *Socket[roomAddress, chatMessage, components.IsComponent]) error {
		if socket.Address.Room != 1 {
			t.Errorf("room %d under a language's tag", socket.Address.Room)
		}
		notice := element.P(element.Text(string(socket.Language())))
		notice.Element().Id("language")
		socket.Send(notice)
		socket.Send(welcome())
		<-socket.Context().Done()
		return nil
	})))
	for path, language := range map[string]i18n.Language{"/ws/rooms/1": i18n.English, "/id/ws/rooms/1": i18n.Indonesian} {
		connection, _, err := dial(t, server, path, nil)
		if err != nil {
			t.Fatal(err)
		}
		if said := receiveText(t, connection); !strings.HasSuffix(said, ">"+string(language)) {
			t.Errorf("%s: Language says %s", path, said)
		}
		wantWelcome(t, receiveText(t, connection), language)
	}
}

func TestAStreamRendersComponentsInThePagesLanguage(t *testing.T) {
	server := serve(t, bilingual(), ServerSentEvents(EventStreamAt(marketStreamRoute, func(stream *EventStream[marketAddress, components.IsComponent]) error {
		stream.Send(welcome())
		<-stream.Context().Done()
		return nil
	})))
	wantWelcome(t, openStream(t, server, "/events/markets/GO").next(t).data, i18n.English)
	wantWelcome(t, openStream(t, server, "/id/events/markets/GO").next(t).data, i18n.Indonesian)
}

func TestATopicRendersAComponentOnceInEachLanguage(t *testing.T) {
	topic := NewTopic[components.IsComponent]()
	var joined sync.WaitGroup
	joined.Add(4)
	server := serve(t, bilingual(), WebSocket(SocketAt(roomSocketRoute, func(socket *Socket[roomAddress, chatMessage, components.IsComponent]) error {
		socket.Join(topic)
		joined.Done()
		<-socket.Context().Done()
		return nil
	})))
	paths := []string{"/ws/rooms/1", "/id/ws/rooms/1", "/ws/rooms/1", "/id/ws/rooms/1"}
	var connections []*websocket.Conn
	for _, path := range paths {
		connection, _, err := dial(t, server, path, nil)
		if err != nil {
			t.Fatal(err)
		}
		connections = append(connections, connection)
	}
	joined.Wait()

	var renders atomic.Int32
	topic.Publish(countedComponent{IsComponent: welcome(), renders: &renders})
	for index, connection := range connections {
		wantWelcome(t, receiveText(t, connection), languageOf(paths[index], []i18n.Language{i18n.English, i18n.Indonesian}))
	}
	if count := renders.Load(); count != 2 {
		t.Errorf("rendered %d times for 4 sockets in 2 languages", count)
	}
}

func TestASharedTopicCarriesAComponentInEveryLanguage(t *testing.T) {
	broker := NewMemoryBroker()
	here, there := NewTopic[components.IsComponent](), NewTopic[components.IsComponent]()
	newApplication(bilingual(), ShareTopics(broker, here.Shared("notices")))
	var joined sync.WaitGroup
	joined.Add(2)
	server := serve(t,
		bilingual(),
		ShareTopics(broker, there.Shared("notices")),
		ServerSentEvents(EventStreamAt(marketStreamRoute, func(stream *EventStream[marketAddress, components.IsComponent]) error {
			stream.Join(there)
			joined.Done()
			<-stream.Context().Done()
			return nil
		})),
	)
	english, indonesian := openStream(t, server, "/events/markets/GO"), openStream(t, server, "/id/events/markets/GO")
	joined.Wait()

	here.Publish(welcome())
	wantWelcome(t, english.next(t).data, i18n.English)
	wantWelcome(t, indonesian.next(t).data, i18n.Indonesian)
}
