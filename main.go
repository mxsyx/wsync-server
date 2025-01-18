package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gobwas/ws"
	"github.com/gobwas/ws/wsutil"
)

func main() {
	http.ListenAndServe(":25582", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, _, _, err := ws.UpgradeHTTP(r, w)
		if err != nil {
			fmt.Printf("Error: %s\n", err.Error())
		}

		go func() {
			defer conn.Close()

			for {
				data, op, err := wsutil.ReadClientData(conn)

				if err != nil {
					fmt.Printf("Error: %s\n", err.Error())
					break
				}

				if op == ws.OpBinary {
					reader := bytes.NewReader(data)

					var action uint8
					binary.Read(reader, binary.LittleEndian, &action)

					if action == 0x01 {
						var pathLen uint16
						binary.Read(reader, binary.LittleEndian, &pathLen)

						pathBytes := make([]byte, pathLen)
						binary.Read(reader, binary.LittleEndian, &pathBytes)
						path := string(pathBytes)

						var contentLen uint32
						binary.Read(reader, binary.LittleEndian, &contentLen)

						content := make([]byte, contentLen)
						binary.Read(reader, binary.LittleEndian, &content)

						folderName := filepath.Dir(path)
						os.MkdirAll(folderName, 0755)
						os.WriteFile(path, content, 0644)

						err = wsutil.WriteServerMessage(conn, ws.OpText, pathBytes)
						if err != nil {
							fmt.Printf("Error: %s\n", err.Error())
						}

						fmt.Printf("Write %d bytes to %s\n", contentLen, path)
					} else if action == 0x03 {
						var count uint16
						binary.Read(reader, binary.LittleEndian, &count)

						for i := 0; i < int(count); i++ {
							var pathLen uint16
							binary.Read(reader, binary.LittleEndian, &pathLen)
							pathBytes := make([]byte, pathLen)
							binary.Read(reader, binary.LittleEndian, &pathBytes)
							path := string(pathBytes)
							os.RemoveAll(path)
							fmt.Printf("Delete %s\n", path)
						}
					}
				} else if op == ws.OpPing {
					wsutil.WriteServerMessage(conn, ws.OpPong, nil)
				} else if op == ws.OpClose {
					break
				}
			}
		}()
	}))
}
