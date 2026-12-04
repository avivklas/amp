package amp_test

import (
	"bytes"
	"fmt"

	"github.com/avivklas/amp"
)

func ExampleNewStream() {
	buf := &bytes.Buffer{}
	stream := amp.NewStream(buf)

	out := amp.NewFrame()
	out.SetMetadata("vhost", "api.example.com")
	out.SetData([]byte("hello amp"))

	if err := stream.Write(out); err != nil {
		panic(err)
	}

	in := amp.NewFrame()
	if err := stream.Read(in); err != nil {
		panic(err)
	}

	vhost, _ := in.Metadata("vhost")
	fmt.Printf("vhost=%s data=%s\n", vhost, string(in.Data()))
	// Output:
	// vhost=api.example.com data=hello amp
}

func ExampleWriteHandshake() {
	buf := &bytes.Buffer{}

	err := amp.WriteHandshake(buf, map[string]string{
		"client_ip": "203.0.113.195",
		"vhost":     "internal.service",
	})
	if err != nil {
		panic(err)
	}

	meta, err := amp.ReadHandshake(buf)
	if err != nil {
		panic(err)
	}

	fmt.Printf("client_ip=%s vhost=%s\n", meta["client_ip"], meta["vhost"])
	// Output:
	// client_ip=203.0.113.195 vhost=internal.service
}
