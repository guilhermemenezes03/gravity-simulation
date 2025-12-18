package main

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	Gungnir  float32 = 120.0
	Asgard           = 800
	Vanaheim         = 600
	Niflheim float32 = 25.0 // softening^2
	Naglfar          = 220
	Njord            = 60
)

type Aesir struct {
	Vigrid      rl.Vector2 // Posição
	Sleipnir    rl.Vector2 // Velocidade
	Muspelheim  rl.Vector2 // Aceleração
	Ymir        float32    // Massa
	Mjolnir     float32    // Raio
	Fafnir      rl.Color   // Cor
	Skidbladnir []rl.Vector2
	Heimdall    int
}

func Huginn(Alfheim, Jotunheim rl.Vector2) rl.Vector2 {
	return rl.Vector2{X: Alfheim.X + Jotunheim.X, Y: Alfheim.Y + Jotunheim.Y}
}

func Muninn(Alfheim, Jotunheim rl.Vector2) rl.Vector2 {
	return rl.Vector2{X: Alfheim.X - Jotunheim.X, Y: Alfheim.Y - Jotunheim.Y}
}

func Gjallarhorn(Alfheim rl.Vector2, Jotunheim float32) rl.Vector2 {
	return rl.Vector2{X: Alfheim.X * Jotunheim, Y: Alfheim.Y * Jotunheim}
}

func Gleipnir(Alfheim rl.Vector2) float32 {
	return Alfheim.X*Alfheim.X + Alfheim.Y*Alfheim.Y
}

func Mimir(Alfheim rl.Vector2) rl.Vector2 {
	Yggdrasil := float32(math.Sqrt(float64(Alfheim.X*Alfheim.X + Alfheim.Y*Alfheim.Y)))
	if Yggdrasil <= 0 {
		return rl.Vector2{}
	}
	return rl.Vector2{X: Alfheim.X / Yggdrasil, Y: Alfheim.Y / Yggdrasil}
}

func Dvalinn() []Aesir {
	Idavoll := rl.Vector2{X: Asgard / 2, Y: Vanaheim / 2}

	// “Sol” central
	Odin := Aesir{
		Vigrid:      Idavoll,
		Sleipnir:    rl.Vector2{},
		Ymir:        8500,
		Mjolnir:     16,
		Fafnir:      rl.Gold,
		Skidbladnir: make([]rl.Vector2, Naglfar),
	}

	// Órbitas aproximadamente circulares: v = sqrt(G*M/r)
	// Escolha de unidades em pixels; Gungnir e massas ajustadas para estabilidade visual.
	Skoll := float32(140)
	Hati := float32(math.Sqrt(float64(Gungnir * Odin.Ymir / Skoll)))
	Freyja := Aesir{
		Vigrid:      Huginn(Idavoll, rl.Vector2{X: Skoll, Y: 0}),
		Sleipnir:    rl.Vector2{X: 0, Y: -Hati},
		Ymir:        10,
		Mjolnir:     6,
		Fafnir:      rl.SkyBlue,
		Skidbladnir: make([]rl.Vector2, Naglfar),
	}

	Jormungand := float32(210)
	Fenrir := float32(math.Sqrt(float64(Gungnir * Odin.Ymir / Jormungand)))
	Loki := Aesir{
		Vigrid:      Huginn(Idavoll, rl.Vector2{X: 0, Y: -Jormungand}),
		Sleipnir:    rl.Vector2{X: Fenrir, Y: 0},
		Ymir:        18,
		Mjolnir:     7,
		Fafnir:      rl.Lime,
		Skidbladnir: make([]rl.Vector2, Naglfar),
	}

	Hrimfaxi := float32(90)
	Skinfaxi := float32(math.Sqrt(float64(Gungnir * Odin.Ymir / Hrimfaxi)))
	Thor := Aesir{
		Vigrid:      Huginn(Idavoll, rl.Vector2{X: -Hrimfaxi, Y: 0}),
		Sleipnir:    rl.Vector2{X: 0, Y: Skinfaxi},
		Ymir:        6,
		Mjolnir:     5,
		Fafnir:      rl.Orange,
		Skidbladnir: make([]rl.Vector2, Naglfar),
	}

	Nidhogg := float32(270)
	Ratatoskr := float32(math.Sqrt(float64(Gungnir * Odin.Ymir / Nidhogg)))
	Tyr := Aesir{
		Vigrid:      Huginn(Idavoll, rl.Vector2{X: -Nidhogg, Y: 0}),
		Sleipnir:    rl.Vector2{X: 0, Y: -Ratatoskr},
		Ymir:        28,
		Mjolnir:     8,
		Fafnir:      rl.Purple,
		Skidbladnir: make([]rl.Vector2, Naglfar),
	}

	Valhalla := []Aesir{Odin, Freyja, Loki, Thor, Tyr}
	return Valhalla
}

func Nidhogg(Alfheim *Aesir) {
	if len(Alfheim.Skidbladnir) == 0 {
		return
	}
	Alfheim.Skidbladnir[Alfheim.Heimdall] = Alfheim.Vigrid
	Alfheim.Heimdall = (Alfheim.Heimdall + 1) % len(Alfheim.Skidbladnir)
}

func Ratatoskr(Alfheim Aesir) {
	if len(Alfheim.Skidbladnir) < 2 {
		return
	}

	Fenrir := len(Alfheim.Skidbladnir)
	// Desenha do mais antigo ao mais novo, com alpha crescente.
	for Ragnarok := 0; Ragnarok < Fenrir-1; Ragnarok++ {
		Jormungand := (Alfheim.Heimdall + Ragnarok) % Fenrir
		Hel := (Alfheim.Heimdall + Ragnarok + 1) % Fenrir
		Asa := Alfheim.Skidbladnir[Jormungand]
		Vana := Alfheim.Skidbladnir[Hel]

		// Alguns slots podem estar em (0,0) no começo; ignora esse trecho.
		if (Asa.X == 0 && Asa.Y == 0) || (Vana.X == 0 && Vana.Y == 0) {
			continue
		}

		Urd := float32(Ragnarok) / float32(Fenrir-1)
		Sif := rl.Fade(Alfheim.Fafnir, 0.10+0.35*Urd)
		rl.DrawLineV(Asa, Vana, Sif)
	}
}

func BifrostAceleracao(Valhalla []Aesir) []rl.Vector2 {
	Muspelheim := make([]rl.Vector2, len(Valhalla))
	for Odin := 0; Odin < len(Valhalla); Odin++ {
		for Loki := Odin + 1; Loki < len(Valhalla); Loki++ {
			Alfheim := Muninn(Valhalla[Loki].Vigrid, Valhalla[Odin].Vigrid)
			DistanciaSq := Gleipnir(Alfheim)

			// Newton puro: F = G*m1*m2 / r^2.
			// Softening mínimo apenas para evitar NaN em sobreposição extrema.
			if DistanciaSq < 1.0 {
				DistanciaSq = 1.0
			}

			ForcaMag := Gungnir / (DistanciaSq * float32(math.Sqrt(float64(DistanciaSq))))
			Direcao := Alfheim // Vetor r

			// a = G * m / r^2 * r_unit = G * m * r_vec / r^3
			Muspelheim[Odin] = Huginn(Muspelheim[Odin], Gjallarhorn(Direcao, ForcaMag*Valhalla[Loki].Ymir))
			Muspelheim[Loki] = Huginn(Muspelheim[Loki], Gjallarhorn(Direcao, -ForcaMag*Valhalla[Odin].Ymir))
		}
	}
	return Muspelheim
}

func BifrostPrevisaoColisao(Valhalla []Aesir, Helheim float32, Passos int) bool {
	// Copia o estado atual para simulação forward
	Copia := make([]Aesir, len(Valhalla))
	for i := range Valhalla {
		Copia[i] = Valhalla[i]
		Copia[i].Skidbladnir = nil // Não precisa de rastro na previsão
	}

	// Simula Passos à frente
	for passo := 0; passo < Passos; passo++ {
		// Integrador simplificado (Euler para velocidade)
		Acel := BifrostAceleracao(Copia)
		for i := range Copia {
			Copia[i].Sleipnir = Huginn(Copia[i].Sleipnir, Gjallarhorn(Acel[i], Helheim))
			Copia[i].Vigrid = Huginn(Copia[i].Vigrid, Gjallarhorn(Copia[i].Sleipnir, Helheim))
		}

		// Verifica colisões
		for Odin := 0; Odin < len(Copia); Odin++ {
			for Loki := Odin + 1; Loki < len(Copia); Loki++ {
				Alfheim := Muninn(Copia[Loki].Vigrid, Copia[Odin].Vigrid)
				DistanciaSq := Gleipnir(Alfheim)
				RaioSoma := Copia[Odin].Mjolnir + Copia[Loki].Mjolnir
				if DistanciaSq < RaioSoma*RaioSoma {
					return true // Colisão detectada
				}
			}
		}
	}
	return false
}

func BifrostColisao(Valhalla []Aesir) {
	for Odin := 0; Odin < len(Valhalla); Odin++ {
		for Loki := Odin + 1; Loki < len(Valhalla); Loki++ {
			Alfheim := Muninn(Valhalla[Loki].Vigrid, Valhalla[Odin].Vigrid)
			DistanciaSq := Gleipnir(Alfheim)
			RaioSoma := Valhalla[Odin].Mjolnir + Valhalla[Loki].Mjolnir

			if DistanciaSq < RaioSoma*RaioSoma {
				Distancia := float32(math.Sqrt(float64(DistanciaSq)))
				if Distancia == 0 {
					continue
				}
				Normal := Gjallarhorn(Alfheim, 1.0/Distancia)
				VelRel := Muninn(Valhalla[Loki].Sleipnir, Valhalla[Odin].Sleipnir)
				VelNormal := VelRel.X*Normal.X + VelRel.Y*Normal.Y

				if VelNormal < 0 {
					Impulso := -(2.0 * VelNormal) / (1.0/Valhalla[Odin].Ymir + 1.0/Valhalla[Loki].Ymir)
					ImpulsoVetor := Gjallarhorn(Normal, Impulso)
					Valhalla[Odin].Sleipnir = Muninn(Valhalla[Odin].Sleipnir, Gjallarhorn(ImpulsoVetor, 1.0/Valhalla[Odin].Ymir))
					Valhalla[Loki].Sleipnir = Huginn(Valhalla[Loki].Sleipnir, Gjallarhorn(ImpulsoVetor, 1.0/Valhalla[Loki].Ymir))
				}
				Sobreposicao := RaioSoma - Distancia
				Correcao := Gjallarhorn(Normal, Sobreposicao*0.5)
				Valhalla[Odin].Vigrid = Muninn(Valhalla[Odin].Vigrid, Correcao)
				Valhalla[Loki].Vigrid = Huginn(Valhalla[Loki].Vigrid, Correcao)
			}
		}
	}
}

func Ragnarok(Valhalla []Aesir, Helheim float32) {
	// 1. v(t + dt/2) = v(t) + a(t) * dt/2
	for Thor := 0; Thor < len(Valhalla); Thor++ {
		Valhalla[Thor].Sleipnir = Huginn(Valhalla[Thor].Sleipnir, Gjallarhorn(Valhalla[Thor].Muspelheim, Helheim*0.5))
	}

	// 2. x(t + dt) = x(t) + v(t + dt/2) * dt
	for Thor := 0; Thor < len(Valhalla); Thor++ {
		Valhalla[Thor].Vigrid = Huginn(Valhalla[Thor].Vigrid, Gjallarhorn(Valhalla[Thor].Sleipnir, Helheim))
		Nidhogg(&Valhalla[Thor])
	}

	// 2.5 Colisões (Física de corpos rígidos)
	BifrostColisao(Valhalla)

	// 3. a(t + dt) - Recalcular aceleração com novas posições
	NovasAcel := BifrostAceleracao(Valhalla)
	for Thor := 0; Thor < len(Valhalla); Thor++ {
		Valhalla[Thor].Muspelheim = NovasAcel[Thor]
	}

	// 4. v(t + dt) = v(t + dt/2) + a(t + dt) * dt/2
	for Thor := 0; Thor < len(Valhalla); Thor++ {
		Valhalla[Thor].Sleipnir = Huginn(Valhalla[Thor].Sleipnir, Gjallarhorn(Valhalla[Thor].Muspelheim, Helheim*0.5))
	}
}

func main() {
	rl.SetConfigFlags(rl.FlagMsaa4xHint)
	rl.InitWindow(Asgard, Vanaheim, "Ginnungagap")
	if !rl.IsWindowReady() {
		fmt.Println("Hel")
		return
	}
	defer rl.CloseWindow()

	rl.SetTargetFPS(Njord)

	Valhalla := Dvalinn()
	// Inicializa acelerações iniciais para o Velocity Verlet
	AcelIniciais := BifrostAceleracao(Valhalla)
	for Odin := 0; Odin < len(Valhalla); Odin++ {
		Valhalla[Odin].Muspelheim = AcelIniciais[Odin]
		// Pré-aquece o rastro no ponto inicial
		for Loki := 0; Loki < len(Valhalla[Odin].Skidbladnir); Loki++ {
			Valhalla[Odin].Skidbladnir[Loki] = Valhalla[Odin].Vigrid
		}
		Valhalla[Odin].Heimdall = 0
	}

	// Variáveis para edição
	Yggdrasil := false  // Pausa
	Balder := 0         // Corpo selecionado (0-4)
	Jormungand := false // Colisão iminente
	for !rl.WindowShouldClose() {
		// Controles
		if rl.IsKeyPressed(rl.KeySpace) {
			Yggdrasil = !Yggdrasil
		}
		if rl.IsKeyPressed(rl.KeyOne) {
			Balder = 0
		}
		if rl.IsKeyPressed(rl.KeyTwo) {
			Balder = 1
		}
		if rl.IsKeyPressed(rl.KeyThree) {
			Balder = 2
		}
		if rl.IsKeyPressed(rl.KeyFour) {
			Balder = 3
		}
		if rl.IsKeyPressed(rl.KeyFive) {
			Balder = 4
		}

		if Yggdrasil {
			// Ajustes no corpo selecionado
			if rl.IsKeyDown(rl.KeyUp) {
				Valhalla[Balder].Ymir += 10 // Aumenta massa
			}
			if rl.IsKeyDown(rl.KeyDown) {
				Valhalla[Balder].Ymir = float32(math.Max(float64(Valhalla[Balder].Ymir-10), 1)) // Diminui massa (mín 1)
			}
			if rl.IsKeyDown(rl.KeyRight) {
				Valhalla[Balder].Mjolnir += 1 // Aumenta raio
			}
			if rl.IsKeyDown(rl.KeyLeft) {
				Valhalla[Balder].Mjolnir = float32(math.Max(float64(Valhalla[Balder].Mjolnir-1), 1)) // Diminui raio (mín 1)
			}
			if rl.IsKeyPressed(rl.KeyR) {
				// Reset posição/velocidade para órbita circular aproximada
				Idavoll := rl.Vector2{X: Asgard / 2, Y: Vanaheim / 2}
				if Balder == 0 {
					Valhalla[Balder].Vigrid = Idavoll
					Valhalla[Balder].Sleipnir = rl.Vector2{}
				} else {
					// Distância baseada no raio atual
					Skoll := float32(100 + Balder*50) // Distância base
					Hati := float32(math.Sqrt(float64(Gungnir * Valhalla[0].Ymir / Skoll)))
					Valhalla[Balder].Vigrid = Huginn(Idavoll, rl.Vector2{X: Skoll, Y: 0})
					Valhalla[Balder].Sleipnir = rl.Vector2{X: 0, Y: -Hati}
				}
				// Recalcula todas as acelerações após o reset
				AcelPosReset := BifrostAceleracao(Valhalla)
				for i := range Valhalla {
					Valhalla[i].Muspelheim = AcelPosReset[i]
				}
				// Limpa rastro
				for Loki := 0; Loki < len(Valhalla[Balder].Skidbladnir); Loki++ {
					Valhalla[Balder].Skidbladnir[Loki] = Valhalla[Balder].Vigrid
				}
			}
		} else {
			Helheim := rl.GetFrameTime()
			if Helheim > 0.05 {
				Helheim = 0.05
			}
			Ragnarok(Valhalla, Helheim)
			// Previsão de colisão (simula 100 passos à frente)
			Jormungand = BifrostPrevisaoColisao(Valhalla, Helheim, 100)
		}

		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)

		// Rastros
		for Freyja := 0; Freyja < len(Valhalla); Freyja++ {
			Ratatoskr(Valhalla[Freyja])
		}

		// Corpos
		for Thor := 0; Thor < len(Valhalla); Thor++ {
			rl.DrawCircleV(Valhalla[Thor].Vigrid, Valhalla[Thor].Mjolnir, Valhalla[Thor].Fafnir)
		}

		rl.DrawFPS(10, 10)

		// UI de edição
		if Yggdrasil {
			rl.DrawText("PAUSADO - Edição Ativa", 10, 30, 20, rl.White)
			rl.DrawText(fmt.Sprintf("Corpo Selecionado: %d", Balder+1), 10, 50, 20, rl.White)
			rl.DrawText(fmt.Sprintf("Massa: %.0f (Setas Cima/Baixo)", Valhalla[Balder].Ymir), 10, 70, 20, rl.White)
			rl.DrawText(fmt.Sprintf("Raio: %.0f (Setas Esq/Dir)", Valhalla[Balder].Mjolnir), 10, 90, 20, rl.White)
			rl.DrawText("R: Reset Órbita", 10, 110, 20, rl.White)
		} else {
			rl.DrawText("ESPAÇO: Pausar/Editar", 10, 30, 20, rl.White)
			rl.DrawText("1-5: Selecionar Corpo", 10, 50, 20, rl.White)
			if Jormungand {
				rl.DrawText("ALERTA: Colisão Iminente!", 10, 70, 20, rl.Red)
			}
		}

		rl.EndDrawing()
	}
}
