package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"

	"github.com/ThomasT75/uinput"
	"github.com/gorilla/websocket"
	"github.com/mdp/qrterminal/v3"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

type ControllerInput struct {
	Button string `json:"button,omitempty"`
	Axis   string `json:"axis,omitempty"`
	X      int16  `json:"x,omitempty"`
	Y      int16  `json:"y,omitempty"`
}

var buttonMap = map[string]int{
	"A":          uinput.ButtonSouth,
	"B":          uinput.ButtonEast,
	"X":          uinput.ButtonWest,
	"Y":          uinput.ButtonNorth,
	"LB":         uinput.ButtonBumperLeft,
	"RB":         uinput.ButtonBumperRight,
	"START":      uinput.ButtonStart,
	"SELECT":     uinput.ButtonSelect,
	"L3":         uinput.ButtonThumbLeft,
	"R3":         uinput.ButtonThumbRight,
	"DPAD_UP":    uinput.ButtonDpadUp,
	"DPAD_DOWN":  uinput.ButtonDpadDown,
	"DPAD_LEFT":  uinput.ButtonDpadLeft,
	"DPAD_RIGHT": uinput.ButtonDpadRight,
}

func getPrivateIP() (string, error) {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "", err
	}
	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				return ipnet.IP.String(), nil
			}
		}
	}
	return "", fmt.Errorf("cannot find private IP address")
}

func main() {
	ip, err := getPrivateIP()
	if err != nil {
		log.Fatalf("Failed to get private IP: %v", err)
	}

	websocketUrl := "ws://" + ip + ":8080/ws"

	config := qrterminal.Config{
		HalfBlocks: true,
		Level:      qrterminal.M,
		Writer:     os.Stdout,
	}
	qrterminal.GenerateWithConfig(websocketUrl, config)

	gamepad, err := uinput.CreateGamepad("/dev/uinput", []byte("Test Gamepad"), 0x045e, 0x028e)
	if err != nil {
		log.Fatalf("Failed to create gamepad: %v", err)
	}
	defer gamepad.Close()

	http.HandleFunc("/controller", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Println(err)
			return
		}
		for {
			_, p, err := conn.ReadMessage()
			if err != nil {
				log.Println(err)
				return
			}

			var input ControllerInput
			if err := json.Unmarshal(p, &input); err != nil {
				log.Printf("Failed to unmarshal message: %v", err)
				continue
			}

			log.Printf("Received input: %+v", input)

			if input.Button != "" {
				if code, ok := buttonMap[input.Button]; ok {
					gamepad.ButtonPress(code)
				}
			} else if input.Axis == "LEFT" {
				gamepad.LeftStickMove(float32(input.X), float32(input.Y))
			} else if input.Axis == "RIGHT" {
				gamepad.RightStickMove(float32(input.X), float32(input.Y))
			}
		}
	})

	fmt.Println("Server is listening on port 8080...")
	http.ListenAndServe(":8080", nil)
}

