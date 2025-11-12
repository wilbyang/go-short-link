package main

import (
	b64 "encoding/base64"
	"fmt"
	"log"

	pb "github.com/wilbyang/xxhh/tutorialpb"
	"google.golang.org/protobuf/proto"
)

func main() {

	p := &pb.Person{
		Id:    1234,
		Name:  "John Doe",
		Email: "jdoe@example.com",
		Phones: []*pb.Person_PhoneNumber{
			{Number: "555-4321", Type: pb.Person_HOME},
		},
	}
	book := &pb.AddressBook{}
	book.People = append(book.People, p)

	link := &pb.Link{}
	link.Target = "http://www.google.com"
	link.Title = "Google"
	link.Id = 1

	linkBytes, err := proto.Marshal(link)
	if err != nil {
		log.Fatalln("Failed to encode link:", err)
	}

	linkbytesEncoded := b64.StdEncoding.EncodeToString(linkBytes)

	b64Decoded, _ := b64.StdEncoding.DecodeString(linkbytesEncoded)
	link2 := pb.Link{}
	proto.Unmarshal(b64Decoded, &link2)
	fmt.Println(link2.Target)

	//decode bytes to link type of protobuf

	// ...

	// Write the new address book back to disk.
	out, err := proto.Marshal(book)
	if err != nil {
		log.Fatalln("Failed to encode address book:", err)
	}
	encoded := b64.StdEncoding.EncodeToString(out)
	fmt.Println(encoded)

	sDec, _ := b64.StdEncoding.DecodeString(encoded)
	book2 := pb.AddressBook{}
	proto.Unmarshal(sDec, &book2)
	fmt.Println(book2.People[0].Email)
}
