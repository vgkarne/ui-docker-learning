package main

import (
	_"encoding/json"
	"fmt"
	_"log"
	_"net/http"
	"ui-docker-learning/backend/gen"
	"google.golang.org/protobuf/proto"
)

func main() {
	// http.HandleFunc("/api/data", func(w http.ResponseWriter, r *http.Request) {
	// 	json.NewEncoder(w).Encode(map[string]string{"message": "Hello, World!"})
	// })
	// log.Fatal(http.ListenAndServe(":8080", nil))

	user := &gen.User{
		Id:    1,
		Name:  "Vijaya",
		Email: "test@gmail.com",
	}

	data, err := proto.Marshal(user)

	if err != nil {
		panic(err)
	}

	fmt.Println("Binary: ", data)
	var decoded gen.User
	err = proto.Unmarshal(data, &decoded)
	if err != nil {
		panic(err)
	}
	fmt.Println("Decoded: ", decoded)
}
