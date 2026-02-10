package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
)

const MaxTrail = 400 // number of trail points stored for each body

type Body struct {
	x, y   float64
	vx, vy float64
	mass   float64
	radius float32
	color  rl.Color

	trail []rl.Vector2
}

func (b *Body) addTrailPoint() {
	b.trail = append(b.trail, rl.Vector2{X: float32(b.x), Y: float32(b.y)})
	if len(b.trail) > MaxTrail {
		b.trail = b.trail[1:] // drop oldest point
	}
}

func drawTrail(b *Body) {
	tl := len(b.trail)
	for i := 1; i < tl; i++ {
		// Fade color from transparent→solid
		alpha := float32(i) / float32(tl)
		c := rl.Color{
			R: b.color.R,
			G: b.color.G,
			B: b.color.B,
			A: uint8(200 * alpha),
		}
		rl.DrawLineV(b.trail[i-1], b.trail[i], c)
	}
}

func updateGravity(b1, b2 *Body, dt float64) {
	dx := b2.x - b1.x
	dy := b2.y - b1.y
	distSq := dx*dx + dy*dy
	dist := math.Sqrt(distSq)

	if dist < 1 {
		return
	}

	G := 200.0
	F := G * b1.mass * b2.mass / distSq

	fx := F * dx / dist
	fy := F * dy / dist

	b1.vx += fx / b1.mass * dt
	b1.vy += fy / b1.mass * dt

	b2.vx -= fx / b2.mass * dt
	b2.vy -= fy / b2.mass * dt
}

func updatePosition(b *Body, dt float64) {
	b.x += b.vx * dt
	b.y += b.vy * dt
	b.addTrailPoint()
}

func main() {
	screenW := int32(800)
	screenH := int32(600)

	rl.InitWindow(screenW, screenH, "Graviteti")
	rl.SetTargetFPS(60)

	b1 := Body{
		x: 400, y: 300,
		mass:   1000,
		radius: 30,
		color:  rl.Yellow,
		trail:  make([]rl.Vector2, 0, MaxTrail),
	}

	b2 := Body{
		x: 0, y: 200,
		mass:   100,
		vx:     200,
		radius: 8,
		color:  rl.White,
		trail:  make([]rl.Vector2, 0, MaxTrail),
	}

	for !rl.WindowShouldClose() {
		dt := rl.GetFrameTime()

		// Physics
		updateGravity(&b1, &b2, float64(dt))
		updatePosition(&b1, float64(dt))
		updatePosition(&b2, float64(dt))

		// Draw
		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)

		drawTrail(&b1)
		drawTrail(&b2)

		rl.DrawCircle(int32(b1.x), int32(b1.y), b1.radius, b1.color)
		rl.DrawCircle(int32(b2.x), int32(b2.y), b2.radius, b2.color)

		rl.EndDrawing()
	}

	rl.CloseWindow()
}
