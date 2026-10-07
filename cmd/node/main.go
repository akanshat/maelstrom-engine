package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync"

	maelstrom "github.com/jepsen-io/maelstrom/demo/go"

	"github.com/akanshat/maelstrom-engine/pkg/gossip"
	"github.com/akanshat/maelstrom-engine/pkg/idgen"
)

func main() {
	n := maelstrom.NewNode()

	var idGenerator *idgen.Generator
	var initOnce sync.Once
	var initErr error

	var gossipInstance *gossip.Gossip
	var gossipInitOnce sync.Once

	n.Handle("echo", func(msg maelstrom.Message) error {
		var body map[string]any

		if err := json.Unmarshal(msg.Body, &body); err != nil {
			return err
		}

		body["type"] = "echo_ok"

		return n.Reply(msg, body)
	})

	n.Handle("generate", func(msg maelstrom.Message) error {
		initOnce.Do(func() {
			idGenerator, initErr = idgen.NewGenerator(n)
		})

		if initErr != nil {
			return initErr
		}

		var body map[string]any

		if err := json.Unmarshal(msg.Body, &body); err != nil {
			return err
		}

		uniqueId := idGenerator.GetNextId()

		body["type"] = "generate_ok"
		body["id"] = uniqueId

		return n.Reply(msg, body)
	})

	n.Handle("broadcast", func(msg maelstrom.Message) error {
		// fmt.Fprintf(os.Stderr, "type: %T\n", msg)
		gossipInitOnce.Do(func() {
			gossipInstance = gossip.NewGossip()
		})

		var body struct {
			Message int
		}

		if err := json.Unmarshal(msg.Body, &body); err != nil {
			return err
		}

		fmt.Fprintf(os.Stderr, "type: %T\n", msg)

		message := body.Message

		gossipInstance.StoreMessage(message)

		return n.Reply(msg, map[string]any{"type": "broadcast_ok"})
	})

	n.Handle("read", func(msg maelstrom.Message) error {
		// fmt.Fprintf(os.Stderr, "type: %T\n", msg)
		gossipInitOnce.Do(func() {
			gossipInstance = gossip.NewGossip()
		})

		messages, err := gossipInstance.GetMessages()
		if err != nil {
			return err
		}

		return n.Reply(msg, map[string]any{"type": "read_ok", "messages": messages})
	})

	n.Handle("topology", func(msg maelstrom.Message) error {
		// fmt.Fprintf(os.Stderr, "type: %T\n", msg)
		return n.Reply(msg, map[string]any{"type": "topology_ok"})
	})

	if err := n.Run(); err != nil {
		log.Fatal(err)
	}
}
