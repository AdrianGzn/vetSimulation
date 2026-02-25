package main

import (
	"encoding/json"
	"log"
	"math/rand"
	"time"

	"github.com/gorilla/websocket"
)

type CommandMessage struct {
	Action      string `json:"action"`
	Type        string `json:"type"`
	TotalTime   string `json:"totalTime"`
	FrequencyHZ int    `json:"frequencyHZ"`
	AmplitudeMV int    `json:"amplitudeMV"`
}

type ESP32Data struct {
	Gyroscope             json.RawMessage `json:"gyroscope"`
	Accelerometer         json.RawMessage `json:"accelerometer"`
	WeightDistributionLF  json.RawMessage `json:"weightDistributionLF"`
	WeightDistributionRF  json.RawMessage `json:"weightDistributionRF"`
	WeightDistributionLB  json.RawMessage `json:"weightDistributionLB"`
	WeightDistributionRB  json.RawMessage `json:"weightDistributionRB"`
	SymmetryIndexLF       json.RawMessage `json:"symmetryIndexLF"`
	SymmetryIndexRF       json.RawMessage `json:"symmetryIndexRF"`
	SymmetryIndexLB       json.RawMessage `json:"symmetryIndexLB"`
	SymmetryIndexRB       json.RawMessage `json:"symmetryIndexRB"`
	VerticalForce         json.RawMessage `json:"verticalForce"`
	VerticalImpulse       string          `json:"verticalImpulse"`
}

type ESP32Simulator struct {
	conn      *websocket.Conn
	isRunning bool
	stopChan  chan bool
}

func main() {
	rand.Seed(time.Now().UnixNano())

	url := "ws://localhost:8081/ws/esp32"
	log.Printf("🔌 Conectando al WebSocket real: %s", url)

	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		log.Fatalf("❌ Error conectando al WebSocket: %v", err)
	}
	defer conn.Close()

	log.Println("✅ ESP32 Simulator conectado al WebSocket real")
	log.Println("🎮 Esperando comandos del frontend...")

	simulator := &ESP32Simulator{
		conn:     conn,
		stopChan: make(chan bool),
	}

	// Escuchar comandos en un goroutine
	go simulator.listenForCommands()

	// Mantener la conexión viva con ping/pong
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			// Enviar ping para mantener conexión viva
			if err := conn.WriteMessage(websocket.PingMessage, []byte{}); err != nil {
				log.Println("❌ Error enviando ping:", err)
				return
			}
		case <-simulator.stopChan:
			return
		}
	}
}

func (s *ESP32Simulator) listenForCommands() {
	for {
		var cmd CommandMessage
		err := s.conn.ReadJSON(&cmd)
		if err != nil {
			log.Printf("❌ Error leyendo comando: %v", err)
			s.stopChan <- true
			return
		}

		log.Printf("📨 COMANDO RECIBIDO: %+v", cmd)

		switch cmd.Action {
		case "start":
			if !s.isRunning {
				s.isRunning = true
				log.Printf("🎬 INICIANDO envío de datos - Type=%s, Time=%s, Freq=%dHz, Amp=%dmV",
					cmd.Type, cmd.TotalTime, cmd.FrequencyHZ, cmd.AmplitudeMV)
				go s.startSendingData()
			} else {
				log.Println("⚠️ Ya estaba enviando datos")
			}
		case "pause":
			if s.isRunning {
				s.isRunning = false
				log.Println("⏸️ Pausando envío de datos")
			}
		case "stop":
			if s.isRunning {
				s.isRunning = false
				log.Println("⏹️ Deteniendo envío de datos")
			}
		}
	}
}

func (s *ESP32Simulator) startSendingData() {
	ticker := time.NewTicker(500 * time.Millisecond) // 2 Hz
	defer ticker.Stop()

	dataCount := 0

	for {
		if !s.isRunning {
			log.Println("📊 Envío de datos detenido")
			return
		}

		data := generateData()
		dataCount++

		if err := s.conn.WriteJSON(data); err != nil {
			log.Printf("❌ Error enviando datos: %v", err)
			s.isRunning = false
			return
		}

		log.Printf("📤 Datos enviados #%d - Pesos: LF=%.1f, RF=%.1f, LB=%.1f, RB=%.1f",
			dataCount,
			extractWeight(data.WeightDistributionLF),
			extractWeight(data.WeightDistributionRF),
			extractWeight(data.WeightDistributionLB),
			extractWeight(data.WeightDistributionRB))

		<-ticker.C
	}
}

func generateData() ESP32Data {
	baseWeight := 10.0 + rand.Float64()*5
	variation := 0.5 + rand.Float64()

	weightLF := baseWeight + rand.Float64()*variation
	weightRF := baseWeight + rand.Float64()*variation
	weightLB := baseWeight*0.9 + rand.Float64()*variation
	weightRB := baseWeight*0.9 + rand.Float64()*variation

	totalWeight := weightLF + weightRF + weightLB + weightRB
	symLF := (weightLF + weightRF) / totalWeight
	symRF := (weightRF + weightRB) / totalWeight
	symLB := (weightLB + weightLF) / totalWeight
	symRB := (weightRB + weightLB) / totalWeight

	gyroscope, _ := json.Marshal(map[string]float64{
		"x": (rand.Float64()*2 - 1) * 5,
		"y": (rand.Float64()*2 - 1) * 5,
		"z": (rand.Float64()*2 - 1) * 5,
	})

	accelerometer, _ := json.Marshal(map[string]float64{
		"x": rand.Float64()*2 - 1,
		"y": rand.Float64()*2 - 1,
		"z": 9.8 + rand.Float64()*2,
	})

	weightLFObj, _ := json.Marshal(map[string]interface{}{
		"value":      weightLF,
		"percentage": (weightLF / totalWeight) * 100,
		"unit":       "kg",
	})

	weightRFObj, _ := json.Marshal(map[string]interface{}{
		"value":      weightRF,
		"percentage": (weightRF / totalWeight) * 100,
		"unit":       "kg",
	})

	weightLBObj, _ := json.Marshal(map[string]interface{}{
		"value":      weightLB,
		"percentage": (weightLB / totalWeight) * 100,
		"unit":       "kg",
	})

	weightRBObj, _ := json.Marshal(map[string]interface{}{
		"value":      weightRB,
		"percentage": (weightRB / totalWeight) * 100,
		"unit":       "kg",
	})

	symmetryLFObj, _ := json.Marshal(map[string]interface{}{
		"value": symLF,
		"unit":  "ratio",
	})

	symmetryRFObj, _ := json.Marshal(map[string]interface{}{
		"value": symRF,
		"unit":  "ratio",
	})

	symmetryLBObj, _ := json.Marshal(map[string]interface{}{
		"value": symLB,
		"unit":  "ratio",
	})

	symmetryRBObj, _ := json.Marshal(map[string]interface{}{
		"value": symRB,
		"unit":  "ratio",
	})

	verticalForce, _ := json.Marshal(map[string]interface{}{
		"value": totalWeight * 9.8,
		"unit":  "N",
	})

	return ESP32Data{
		Gyroscope:            json.RawMessage(gyroscope),
		Accelerometer:        json.RawMessage(accelerometer),
		WeightDistributionLF: json.RawMessage(weightLFObj),
		WeightDistributionRF: json.RawMessage(weightRFObj),
		WeightDistributionLB: json.RawMessage(weightLBObj),
		WeightDistributionRB: json.RawMessage(weightRBObj),
		SymmetryIndexLF:      json.RawMessage(symmetryLFObj),
		SymmetryIndexRF:      json.RawMessage(symmetryRFObj),
		SymmetryIndexLB:      json.RawMessage(symmetryLBObj),
		SymmetryIndexRB:      json.RawMessage(symmetryRBObj),
		VerticalForce:        json.RawMessage(verticalForce),
		VerticalImpulse:      "0.0",
	}
}

func extractWeight(data json.RawMessage) float64 {
	var obj map[string]interface{}
	if err := json.Unmarshal(data, &obj); err != nil {
		return 0
	}
	if val, ok := obj["value"]; ok {
		if num, ok := val.(float64); ok {
			return num
		}
	}
	return 0
}