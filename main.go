package main

import (
	"fmt"
	"image/color"
	"log"
	"math"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	screenWidth  = 800
	screenHeight = 600
)

type Vector2 struct {
	X, Y float64
}

func (v *Vector2) Add(other Vector2) {
	v.X += other.X
	v.Y += other.Y
}

func (v *Vector2) Multiply(scalar float64) {
	v.X *= scalar
	v.Y *= scalar
}

func (v *Vector2) Normalize() {
	magnitude := math.Sqrt(v.X*v.X + v.Y*v.Y)
	if magnitude > 0 {
		v.X /= magnitude
		v.Y /= magnitude
	}
}

func (v *Vector2) Rotate(angle float64) {
	cos := math.Cos(angle)
	sin := math.Sin(angle)
	newX := v.X*cos - v.Y*sin
	newY := v.X*sin + v.Y*cos
	v.X = newX
	v.Y = newY
}

type Ship struct {
	Position Vector2
	Velocity Vector2
	Rotation float64
	Radius   float64
}

func NewShip() *Ship {
	return &Ship{
		Position: Vector2{X: screenWidth / 2, Y: screenHeight / 2},
		Velocity: Vector2{X: 0, Y: 0},
		Rotation: 0,
		Radius:   10,
	}
}

func (s *Ship) Update() {
	if ebiten.IsKeyPressed(ebiten.KeyLeft) {
		s.Rotation -= 0.1
	}
	if ebiten.IsKeyPressed(ebiten.KeyRight) {
		s.Rotation += 0.1
	}
	if ebiten.IsKeyPressed(ebiten.KeyUp) {
		thrust := Vector2{X: 0, Y: -0.5}
		thrust.Rotate(s.Rotation)
		s.Velocity.Add(thrust)
	}

	s.Velocity.Multiply(0.99)

	s.Position.Add(s.Velocity)

	if s.Position.X < 0 {
		s.Position.X = screenWidth
	}
	if s.Position.X > screenWidth {
		s.Position.X = 0
	}
	if s.Position.Y < 0 {
		s.Position.Y = screenHeight
	}
	if s.Position.Y > screenHeight {
		s.Position.Y = 0
	}
}

func (s *Ship) Draw(screen *ebiten.Image) {
	shipSize := s.Radius
	tip := Vector2{X: 0, Y: -shipSize}
	tip.Rotate(s.Rotation)
	
	leftWing := Vector2{X: -shipSize * 0.7, Y: shipSize}
	leftWing.Rotate(s.Rotation)
	
	rightWing := Vector2{X: shipSize * 0.7, Y: shipSize}
	rightWing.Rotate(s.Rotation)

	vector.StrokeLine(screen,
		float32(s.Position.X+tip.X), float32(s.Position.Y+tip.Y),
		float32(s.Position.X+leftWing.X), float32(s.Position.Y+leftWing.Y),
		2, color.White, false)
	
	vector.StrokeLine(screen,
		float32(s.Position.X+tip.X), float32(s.Position.Y+tip.Y),
		float32(s.Position.X+rightWing.X), float32(s.Position.Y+rightWing.Y),
		2, color.White, false)
	
	vector.StrokeLine(screen,
		float32(s.Position.X+leftWing.X), float32(s.Position.Y+leftWing.Y),
		float32(s.Position.X+rightWing.X), float32(s.Position.Y+rightWing.Y),
		2, color.White, false)
}

type Bullet struct {
	Position Vector2
	Velocity Vector2
	Life     int
}

func NewBullet(position Vector2, rotation float64) *Bullet {
	velocity := Vector2{X: 0, Y: -10}
	velocity.Rotate(rotation)
	return &Bullet{
		Position: position,
		Velocity: velocity,
		Life:     60,
	}
}

func (b *Bullet) Update() {
	b.Position.Add(b.Velocity)
	b.Life--

	if b.Position.X < 0 {
		b.Position.X = screenWidth
	}
	if b.Position.X > screenWidth {
		b.Position.X = 0
	}
	if b.Position.Y < 0 {
		b.Position.Y = screenHeight
	}
	if b.Position.Y > screenHeight {
		b.Position.Y = 0
	}
}

func (b *Bullet) Draw(screen *ebiten.Image) {
	vector.DrawFilledCircle(screen,
		float32(b.Position.X), float32(b.Position.Y),
		2, color.White, false)
}

type Asteroid struct {
	Position Vector2
	Velocity Vector2
	Rotation float64
	RotationSpeed float64
	Size     int
	Radius   float64
	Vertices []Vector2
}

func NewAsteroid(x, y float64, size int) *Asteroid {
	a := &Asteroid{
		Position:      Vector2{X: x, Y: y},
		Velocity:      Vector2{X: rand.Float64()*4 - 2, Y: rand.Float64()*4 - 2},
		Rotation:      0,
		RotationSpeed: (rand.Float64() - 0.5) * 0.1,
		Size:          size,
	}

	switch size {
	case 3:
		a.Radius = 40
	case 2:
		a.Radius = 25
	case 1:
		a.Radius = 15
	}

	numVertices := 8 + rand.Intn(5)
	for i := 0; i < numVertices; i++ {
		angle := (float64(i) / float64(numVertices)) * 2 * math.Pi
		radiusVariation := a.Radius * (0.8 + rand.Float64()*0.4)
		vertex := Vector2{
			X: math.Cos(angle) * radiusVariation,
			Y: math.Sin(angle) * radiusVariation,
		}
		a.Vertices = append(a.Vertices, vertex)
	}

	return a
}

func (a *Asteroid) Update() {
	a.Position.Add(a.Velocity)
	a.Rotation += a.RotationSpeed

	if a.Position.X < -a.Radius {
		a.Position.X = screenWidth + a.Radius
	}
	if a.Position.X > screenWidth+a.Radius {
		a.Position.X = -a.Radius
	}
	if a.Position.Y < -a.Radius {
		a.Position.Y = screenHeight + a.Radius
	}
	if a.Position.Y > screenHeight+a.Radius {
		a.Position.Y = -a.Radius
	}
}

func (a *Asteroid) Draw(screen *ebiten.Image) {
	for i := 0; i < len(a.Vertices); i++ {
		v1 := a.Vertices[i]
		v2 := a.Vertices[(i+1)%len(a.Vertices)]

		v1Copy := v1
		v2Copy := v2
		v1Copy.Rotate(a.Rotation)
		v2Copy.Rotate(a.Rotation)

		vector.StrokeLine(screen,
			float32(a.Position.X+v1Copy.X), float32(a.Position.Y+v1Copy.Y),
			float32(a.Position.X+v2Copy.X), float32(a.Position.Y+v2Copy.Y),
			2, color.White, false)
	}
}

func (a *Asteroid) Split() []*Asteroid {
	if a.Size <= 1 {
		return nil
	}

	newSize := a.Size - 1
	asteroids := make([]*Asteroid, 2)
	
	for i := 0; i < 2; i++ {
		newAsteroid := NewAsteroid(a.Position.X, a.Position.Y, newSize)
		newAsteroid.Velocity = Vector2{
			X: rand.Float64()*6 - 3,
			Y: rand.Float64()*6 - 3,
		}
		asteroids[i] = newAsteroid
	}
	
	return asteroids
}

func CheckCollision(pos1, pos2 Vector2, radius1, radius2 float64) bool {
	dx := pos1.X - pos2.X
	dy := pos1.Y - pos2.Y
	distance := math.Sqrt(dx*dx + dy*dy)
	return distance < radius1+radius2
}

type Game struct {
	ship      *Ship
	bullets   []*Bullet
	asteroids []*Asteroid
	score     int
	lives     int
	gameOver  bool
	lastShot  time.Time
}

func NewGame() *Game {
	g := &Game{
		ship:     NewShip(),
		bullets:  []*Bullet{},
		asteroids: []*Asteroid{},
		score:    0,
		lives:    3,
		gameOver: false,
		lastShot: time.Now(),
	}

	for i := 0; i < 5; i++ {
		x := rand.Float64() * screenWidth
		y := rand.Float64() * screenHeight
		for math.Abs(x-screenWidth/2) < 100 && math.Abs(y-screenHeight/2) < 100 {
			x = rand.Float64() * screenWidth
			y = rand.Float64() * screenHeight
		}
		g.asteroids = append(g.asteroids, NewAsteroid(x, y, 3))
	}

	return g
}

func (g *Game) Update() error {
	if g.gameOver {
		if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
			*g = *NewGame()
		}
		return nil
	}

	g.ship.Update()

	if ebiten.IsKeyPressed(ebiten.KeySpace) && time.Since(g.lastShot) > 200*time.Millisecond {
		g.bullets = append(g.bullets, NewBullet(g.ship.Position, g.ship.Rotation))
		g.lastShot = time.Now()
	}

	activeBullets := []*Bullet{}
	for _, bullet := range g.bullets {
		bullet.Update()
		if bullet.Life > 0 {
			activeBullets = append(activeBullets, bullet)
		}
	}
	g.bullets = activeBullets

	for _, asteroid := range g.asteroids {
		asteroid.Update()
	}

	newAsteroids := []*Asteroid{}
	activeAsteroids := []*Asteroid{}
	
	for _, asteroid := range g.asteroids {
		hit := false
		
		for i, bullet := range g.bullets {
			if CheckCollision(bullet.Position, asteroid.Position, 2, asteroid.Radius) {
				hit = true
				g.bullets = append(g.bullets[:i], g.bullets[i+1:]...)
				
				switch asteroid.Size {
				case 3:
					g.score += 20
				case 2:
					g.score += 50
				case 1:
					g.score += 100
				}
				
				newAsteroids = append(newAsteroids, asteroid.Split()...)
				break
			}
		}
		
		if !hit {
			activeAsteroids = append(activeAsteroids, asteroid)
			
			if CheckCollision(g.ship.Position, asteroid.Position, g.ship.Radius, asteroid.Radius) {
				g.lives--
				if g.lives <= 0 {
					g.gameOver = true
				} else {
					g.ship = NewShip()
					time.Sleep(1 * time.Second)
				}
			}
		}
	}
	
	g.asteroids = append(activeAsteroids, newAsteroids...)

	if len(g.asteroids) == 0 {
		for i := 0; i < 5; i++ {
			x := rand.Float64() * screenWidth
			y := rand.Float64() * screenHeight
			for math.Abs(x-screenWidth/2) < 100 && math.Abs(y-screenHeight/2) < 100 {
				x = rand.Float64() * screenWidth
				y = rand.Float64() * screenHeight
			}
			g.asteroids = append(g.asteroids, NewAsteroid(x, y, 3))
		}
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.Black)

	if !g.gameOver {
		g.ship.Draw(screen)
	}

	for _, bullet := range g.bullets {
		bullet.Draw(screen)
	}

	for _, asteroid := range g.asteroids {
		asteroid.Draw(screen)
	}

	scoreText := fmt.Sprintf("Score: %d", g.score)
	ebitenutil.DebugPrint(screen, scoreText)

	livesText := fmt.Sprintf("Lives: %d", g.lives)
	ebitenutil.DebugPrintAt(screen, livesText, 0, 15)

	if g.gameOver {
		gameOverText := "GAME OVER\nPress SPACE to restart"
		textBounds := len(gameOverText) * 6 / 2
		ebitenutil.DebugPrintAt(screen, gameOverText, screenWidth/2-textBounds, screenHeight/2)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	rand.Seed(time.Now().UnixNano())
	
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Asteroids")
	
	game := NewGame()
	
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}